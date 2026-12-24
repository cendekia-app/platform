package postgres

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// Guardians and Students are the two kinds of people a school links to a sign-in.
var (
	Guardians = PersonKind{role: "guardian", linked: domain.ErrGuardianLinked, taken: domain.ErrAccountTaken,
		joins: func(kind string) error {
			if kind == "student" {
				return domain.ErrStudentAccount
			}
			return nil // a member of staff may also be a parent
		}}
	Students = PersonKind{role: "student", linked: domain.ErrStudentLinked, taken: domain.ErrStudentAccountTaken,
		joins: func(kind string) error {
			if kind != "student" {
				return domain.ErrAccountNotStudent
			}
			return nil
		}}
)

// PersonKind is what differs between linking a guardian and linking a student.
type PersonKind struct {
	role          string // prefix of the tables, kind of a new account and role in the audit log; it is no unit role
	linked, taken error
	// joins refuses an existing account of a kind that cannot take the link.
	joins func(kind string) error
}

// sql names the tables and the column of the kind in q. Only the two roles above reach it, never a request.
func (k PersonKind) sql(q string) string {
	return strings.NewReplacer("{invitation}", "auth."+k.role+"_invitation", "{link}", "auth."+k.role+"_account", "{person}", k.role+"_id").Replace(q)
}

// People stores the invitations of one kind and the links between accounts and those people.
type People struct {
	Kind  PersonKind
	Pool  *pgxpool.Pool
	Audit audit.Service
	Clock value.Clock
	// Enqueue queues the invitation email in the transaction that creates the invitation.
	Enqueue func(ctx context.Context, tx pgx.Tx, i domain.PersonInvitation, email, link string) error
}

var _ application.PersonStore = People{}

func (g People) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("%s access: %w", g.Kind.role, err)
	}
	return nil
}

func (g People) record(ctx context.Context, tx pgx.Tx, action, target string, id value.ID, old, next string) error {
	if g.Audit == nil {
		return application.ErrUnavailable
	}
	before, _ := json.Marshal(old)
	after, _ := json.Marshal(next)
	return g.Audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: target, TargetID: id,
		Changes: []audit.Change{{Field: "status", Old: before, New: after}}})
}

const invitationColumns = `SELECT id,unit_id,{person},invited_by,email_digest,token_hash,email_hint,status,
 coalesce(clerk_invitation_id,''),account_id,created_at,expires_at,version FROM {invitation} `

func readPersonInvitation(row pgx.Row) (domain.PersonInvitation, error) {
	var i domain.PersonInvitation
	var email, token []byte
	err := row.Scan(&i.ID, &i.UnitID, &i.PersonID, &i.InvitedBy, &email, &token, &i.EmailHint, &i.Status, &i.ProviderID, &i.AccountID, &i.CreatedAt, &i.ExpiresAt, &i.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return i, domain.ErrInvitationNotFound
	}
	if err != nil {
		return i, fmt.Errorf("read invitation: %w", err)
	}
	copy(i.EmailDigest[:], email)
	copy(i.TokenHash[:], token)
	return i, nil
}

// Invite implements application.PersonStore. A new invitation replaces the person's open one, so resending is
// inviting again.
func (g People) Invite(ctx context.Context, key string, i domain.PersonInvitation, email string, issue func() (application.ClerkInvitation, error)) (domain.PersonInvitation, bool, error) {
	var replay bool
	err := g.tx(ctx, func(tx pgx.Tx) error {
		// One person at a time: two operators inviting the same person queue here.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,36))`, i.PersonID.String()); err != nil {
			return fmt.Errorf("lock person: %w", err)
		}
		old, err := readPersonInvitation(tx.QueryRow(ctx, g.Kind.sql(invitationColumns+`WHERE unit_id=tenancy.current_unit() AND invited_by=$1 AND create_key=$2`), i.InvitedBy, key))
		if err == nil {
			if old.PersonID != i.PersonID || !old.SentTo(email) {
				return domain.ErrKeyReused
			}
			i, replay = old, true
			return nil
		}
		if !errors.Is(err, domain.ErrInvitationNotFound) {
			return err
		}
		var linked bool
		if err := tx.QueryRow(ctx, g.Kind.sql(`SELECT EXISTS(SELECT 1 FROM {link} WHERE unit_id=tenancy.current_unit() AND {person}=$1 AND status='active')`), i.PersonID).Scan(&linked); err != nil {
			return fmt.Errorf("check link: %w", err)
		}
		if linked {
			return g.Kind.linked
		}
		if _, err := tx.Exec(ctx, g.Kind.sql(`UPDATE {invitation} SET status='revoked',version=version+1 WHERE unit_id=tenancy.current_unit() AND {person}=$1 AND status='pending'`), i.PersonID); err != nil {
			return fmt.Errorf("replace invitation: %w", err)
		}
		ticket, err := issue()
		if err != nil {
			return err
		}
		i.ProviderID = ticket.ID
		if _, err := tx.Exec(ctx, g.Kind.sql(`INSERT INTO {invitation}(id,{person},email_digest,email_hint,token_hash,clerk_invitation_id,expires_at,invited_by,create_key,created_at)
 VALUES($1,$2,$3,$4,$5,nullif($6,''),$7,$8,$9,$10)`), i.ID, i.PersonID, i.EmailDigest[:], i.EmailHint, i.TokenHash[:], i.ProviderID, i.ExpiresAt, i.InvitedBy, key, i.CreatedAt); err != nil {
			return fmt.Errorf("create invitation: %w", err)
		}
		if g.Enqueue == nil {
			return application.ErrUnavailable
		}
		if err := g.Enqueue(ctx, tx, i, email, ticket.URL); err != nil {
			return err
		}
		return g.record(ctx, tx, "auth."+g.Kind.role+"_invitation.create", "auth."+g.Kind.role+"_invitation", i.ID, "", "pending")
	})
	return i, replay, err
}

func (g People) invitationByToken(ctx context.Context, tx pgx.Tx, digest [32]byte) (domain.PersonInvitation, error) {
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.token_hash',$1,true)", hex.EncodeToString(digest[:])); err != nil {
		return domain.PersonInvitation{}, fmt.Errorf("scope token: %w", err)
	}
	return readPersonInvitation(tx.QueryRow(ctx, g.Kind.sql(invitationColumns+"WHERE token_hash=auth.current_token_hash()")))
}

// ByToken implements application.PersonStore, before any unit is known.
func (g People) ByToken(ctx context.Context, digest [32]byte) (i domain.PersonInvitation, err error) {
	err = pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		i, err = g.invitationByToken(ctx, tx, digest)
		return err
	})
	if err != nil {
		return i, fmt.Errorf("invitation: %w", err)
	}
	return i, nil
}

// Accept implements application.PersonStore. It creates the account when the identity has none and leaves every
// role of an existing one alone.
func (g People) Accept(ctx context.Context, digest [32]byte, foundation value.ID, user string) (a application.Account, replay bool, err error) {
	err = pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		i, err := g.invitationByToken(ctx, tx, digest)
		if err != nil {
			return err
		}
		existing, err := acceptingAccount(ctx, tx, user)
		if err != nil {
			return err
		}
		if a, err = g.holder(existing, foundation); err != nil {
			return err
		}
		scoped := g.asPerson(ctx, a.ID, i.UnitID, foundation)
		if err := db.ScopeTx(scoped, tx); err != nil {
			return err
		}
		// Decide again on the locked row: another request may have used or replaced the invitation meanwhile.
		if i, err = readPersonInvitation(tx.QueryRow(ctx, g.Kind.sql(invitationColumns+"WHERE id=$1 FOR UPDATE"), i.ID)); err != nil {
			return err
		}
		if i.Status == "accepted" && i.AccountID != nil && *i.AccountID == a.ID {
			replay = true
			return nil
		}
		if err := i.Open(g.Clock.Now()); err != nil {
			return err
		}
		if existing == nil {
			if _, err := tx.Exec(ctx, `INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id,created_at) VALUES($1,auth.current_clerk_user(),$4,$2,$3)`, a.ID, foundation, a.CreatedAt, a.Kind); err != nil {
				return g.linkError("create account", err)
			}
		}
		return g.link(scoped, tx, i, a.ID)
	})
	if err != nil {
		return application.Account{}, false, fmt.Errorf("accept invitation: %w", err)
	}
	return a, replay, nil
}

// holder is the account that takes the link: the identity's own, or a new one when it has none.
func (g People) holder(existing *application.Account, foundation value.ID) (application.Account, error) {
	switch {
	case existing == nil:
		return application.Account{ID: value.NewID(), Kind: g.Kind.role, Status: "active", FoundationID: &foundation, CreatedAt: g.Clock.Now(), Version: 1}, nil
	case existing.Status != "active":
		return application.Account{}, domain.ErrAccountInactive
	case existing.FoundationID == nil || *existing.FoundationID != foundation:
		return application.Account{}, domain.ErrOtherFoundation
	}
	if err := g.Kind.joins(existing.Kind); err != nil {
		return application.Account{}, err
	}
	return *existing, nil
}

// asPerson scopes ctx to the unit that invited account, acting and audited as the guardian or the student.
func (g People) asPerson(ctx context.Context, account, unit, foundation value.ID) context.Context {
	actor, _ := tenancy.ActorFrom(ctx)
	actor.Kind, actor.Subject, actor.Role = tenancy.ActorUser, account.String(), g.Kind.role
	ctx = tenancy.WithActor(tenancy.WithSubject(ctx, account.String()), actor)
	return tenancy.With(ctx, tenancy.Scope{Subject: account.String(), Unit: unit, Foundation: foundation, Write: true})
}

func (g People) link(ctx context.Context, tx pgx.Tx, i domain.PersonInvitation, account value.ID) error {
	now, id := g.Clock.Now(), value.NewID()
	if _, err := tx.Exec(ctx, g.Kind.sql(`INSERT INTO {link}(id,account_id,{person},linked_at) VALUES($1,$2,$3,$4)`), id, account, i.PersonID, now); err != nil {
		return g.linkError("link person", err)
	}
	if _, err := tx.Exec(ctx, g.Kind.sql(`UPDATE {invitation} SET status='accepted',account_id=$2,accepted_at=$3,version=version+1 WHERE id=$1`), i.ID, account, now); err != nil {
		return fmt.Errorf("accept invitation: %w", err)
	}
	return g.record(ctx, tx, "auth."+g.Kind.role+"_account_link.create", "auth."+g.Kind.role+"_account", id, "", "active")
}

func (g People) linkError(op string, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		if pg.ConstraintName == "guardian_account_guardian" || pg.ConstraintName == "student_account_person" {
			return g.Kind.linked
		}
		return g.Kind.taken
	}
	return fmt.Errorf("%s: %w", op, err)
}

const linkColumns = `SELECT id,unit_id,foundation_id,{person},account_id,linked_at,version FROM {link} `

// CountAttempt implements application.BirthDateAttempts in a transaction of its own, so a refused acceptance keeps it.
func (g People) CountAttempt(ctx context.Context, id value.ID) (left int, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `UPDATE auth.student_invitation SET attempts=attempts+1 WHERE id=$1 AND status='pending' AND attempts<$2 RETURNING $2-attempts`, id, domain.BirthDateAttempts).Scan(&left)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvitationRevoked
		}
		if err != nil {
			return fmt.Errorf("count attempt: %w", err)
		}
		return nil
	})
	return left, err
}

// EndAttempts implements application.BirthDateAttempts.
func (g People) EndAttempts(ctx context.Context, id value.ID) error {
	actor, _ := tenancy.ActorFrom(ctx)
	actor.Kind, actor.Subject = tenancy.ActorSystem, "auth" // nobody proved who is trying
	_, err := g.RevokeInvitation(tenancy.WithActor(ctx, actor), id)
	if errors.Is(err, application.ErrNotPending) {
		return nil
	}
	return err
}

// Status implements application.PersonStore with the active link and the latest invitation.
func (g People) Status(ctx context.Context, person value.ID) (link *domain.PersonLink, invitation *domain.PersonInvitation, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, g.Kind.sql(linkColumns+`WHERE {person}=$1 AND status='active'`), person)
		if err != nil {
			return fmt.Errorf("read link: %w", err)
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.PersonLink])
		if err != nil {
			return fmt.Errorf("read link: %w", err)
		}
		if len(found) == 1 {
			link = &found[0]
		}
		i, err := readPersonInvitation(tx.QueryRow(ctx, g.Kind.sql(invitationColumns+`WHERE {person}=$1 ORDER BY created_at DESC,id DESC LIMIT 1`), person))
		if errors.Is(err, domain.ErrInvitationNotFound) {
			return nil
		}
		invitation = &i
		return err
	})
	return link, invitation, err
}

// RevokeInvitation implements application.PersonStore.
func (g People) RevokeInvitation(ctx context.Context, id value.ID) (i domain.PersonInvitation, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		if i, err = readPersonInvitation(tx.QueryRow(ctx, g.Kind.sql(invitationColumns+"WHERE id=$1 FOR UPDATE"), id)); err != nil {
			return err
		}
		if i.Status != "pending" {
			return application.ErrNotPending
		}
		if _, err := tx.Exec(ctx, g.Kind.sql(`UPDATE {invitation} SET status='revoked',version=version+1 WHERE id=$1`), id); err != nil {
			return fmt.Errorf("revoke invitation: %w", err)
		}
		i.Status, i.Version = "revoked", i.Version+1
		return g.record(ctx, tx, "auth."+g.Kind.role+"_invitation.revoke", "auth."+g.Kind.role+"_invitation", id, "pending", "revoked")
	})
	return i, err
}

// RevokeLink implements application.PersonStore. The account keeps its links in other units and its staff roles.
func (g People) RevokeLink(ctx context.Context, id value.ID) (l domain.PersonLink, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, g.Kind.sql(`UPDATE {link} SET status='revoked',revoked_at=$2,version=version+1 WHERE id=$1 AND unit_id=tenancy.current_unit() AND status='active'
 RETURNING id,unit_id,foundation_id,{person},account_id,linked_at,version`), id, g.Clock.Now()).
			Scan(&l.ID, &l.UnitID, &l.FoundationID, &l.PersonID, &l.AccountID, &l.LinkedAt, &l.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.ErrMissing
		}
		if err != nil {
			return fmt.Errorf("revoke link: %w", err)
		}
		return g.record(ctx, tx, "auth."+g.Kind.role+"_account_link.revoke", "auth."+g.Kind.role+"_account", id, "active", "revoked")
	})
	return l, err
}

// FamilyLinks lists the units where account is linked to a guardian or a student while the account may sign in.
func (r Accounts) FamilyLinks(ctx context.Context, account value.ID) (out []access.FamilyLink, err error) {
	b := &pgx.Batch{}
	b.Queue("SELECT set_config('app.subject',$1,true)", account.String())
	b.Queue(`SELECT l.unit_id,l.foundation_id,coalesce(l.guardian_id,uuid_nil),coalesce(l.student_id,uuid_nil) FROM (SELECT '00000000-0000-0000-0000-000000000000'::uuid AS uuid_nil) zero, (
 SELECT unit_id,foundation_id,account_id,guardian_id,NULL::uuid AS student_id,linked_at,id FROM auth.guardian_account WHERE status='active'
 UNION ALL SELECT unit_id,foundation_id,account_id,NULL,student_id,linked_at,id FROM auth.student_account WHERE status='active') l
 JOIN auth.account a ON a.id=l.account_id WHERE l.account_id=$1 AND a.status='active' ORDER BY l.linked_at,l.id`, account).Query(func(rows pgx.Rows) error {
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[access.FamilyLink])
		if err != nil {
			return fmt.Errorf("collect family links: %w", err)
		}
		return nil
	})
	if err := r.Pool.SendBatch(ctx, b).Close(); err != nil {
		return nil, fmt.Errorf("read family links: %w", err)
	}
	return out, nil
}

// GuardiansLinked returns which of guardians are linked to an account in the scoped unit. A unit reads its links and not
// the accounts behind them, so one whose account was deactivated counts until the office ends the link.
func (r Accounts) GuardiansLinked(ctx context.Context, guardians []value.ID) (out []value.ID, err error) {
	err = db.InTenantBatch(ctx, r.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT guardian_id FROM auth.guardian_account WHERE unit_id=tenancy.current_unit() AND guardian_id=ANY($1::uuid[]) AND status='active'`, guardians).Query(func(rows pgx.Rows) error {
			if out, err = pgx.CollectRows(rows, pgx.RowTo[value.ID]); err != nil {
				return fmt.Errorf("collect linked guardians: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("read linked guardians: %w", err)
	}
	return out, nil
}
