package postgres

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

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

// guardianRole names a guardian in the audit log. It is no unit role.
const guardianRole = "guardian"

// Guardians stores guardian invitations and the links between accounts and guardians.
type Guardians struct {
	Pool  *pgxpool.Pool
	Audit audit.Service
	Clock value.Clock
	// Enqueue queues the invitation email in the transaction that creates the invitation.
	Enqueue func(ctx context.Context, tx pgx.Tx, i domain.GuardianInvitation, email, link string) error
}

var _ application.GuardianStore = Guardians{}

func (g Guardians) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("guardian access: %w", err)
	}
	return nil
}

func (g Guardians) record(ctx context.Context, tx pgx.Tx, action, target string, id value.ID, old, next string) error {
	if g.Audit == nil {
		return application.ErrUnavailable
	}
	before, _ := json.Marshal(old)
	after, _ := json.Marshal(next)
	return g.Audit.Record(ctx, tx, audit.Entry{Action: action, TargetType: target, TargetID: id,
		Changes: []audit.Change{{Field: "status", Old: before, New: after}}})
}

const guardianInvitationFields = `SELECT id,unit_id,guardian_id,invited_by,email_digest,token_hash,email_hint,status,
 coalesce(clerk_invitation_id,''),account_id,created_at,expires_at,version FROM auth.guardian_invitation `

func readGuardianInvitation(row pgx.Row) (domain.GuardianInvitation, error) {
	var i domain.GuardianInvitation
	var email, token []byte
	err := row.Scan(&i.ID, &i.UnitID, &i.GuardianID, &i.InvitedBy, &email, &token, &i.EmailHint, &i.Status, &i.ProviderID, &i.AccountID, &i.CreatedAt, &i.ExpiresAt, &i.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return i, domain.ErrInvitationNotFound
	}
	if err != nil {
		return i, fmt.Errorf("read guardian invitation: %w", err)
	}
	copy(i.EmailDigest[:], email)
	copy(i.TokenHash[:], token)
	return i, nil
}

// Invite implements application.GuardianStore. A new invitation replaces the guardian's open one, so resending is
// inviting again.
func (g Guardians) Invite(ctx context.Context, key string, i domain.GuardianInvitation, email string, issue func() (application.ClerkInvitation, error)) (domain.GuardianInvitation, bool, error) {
	var replay bool
	err := g.tx(ctx, func(tx pgx.Tx) error {
		// One guardian at a time: two operators inviting the same person queue here.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,36))`, i.GuardianID.String()); err != nil {
			return fmt.Errorf("lock guardian: %w", err)
		}
		old, err := readGuardianInvitation(tx.QueryRow(ctx, guardianInvitationFields+`WHERE unit_id=tenancy.current_unit() AND invited_by=$1 AND create_key=$2`, i.InvitedBy, key))
		if err == nil {
			if old.GuardianID != i.GuardianID || !old.SentTo(email) {
				return domain.ErrKeyReused
			}
			i, replay = old, true
			return nil
		}
		if !errors.Is(err, domain.ErrInvitationNotFound) {
			return err
		}
		var linked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM auth.guardian_account WHERE unit_id=tenancy.current_unit() AND guardian_id=$1 AND status='active')`, i.GuardianID).Scan(&linked); err != nil {
			return fmt.Errorf("check guardian link: %w", err)
		}
		if linked {
			return domain.ErrGuardianLinked
		}
		if _, err := tx.Exec(ctx, `UPDATE auth.guardian_invitation SET status='revoked',version=version+1 WHERE unit_id=tenancy.current_unit() AND guardian_id=$1 AND status='pending'`, i.GuardianID); err != nil {
			return fmt.Errorf("replace guardian invitation: %w", err)
		}
		ticket, err := issue()
		if err != nil {
			return err
		}
		i.ProviderID = ticket.ID
		if _, err := tx.Exec(ctx, `INSERT INTO auth.guardian_invitation(id,guardian_id,email_digest,email_hint,token_hash,clerk_invitation_id,expires_at,invited_by,create_key,created_at)
 VALUES($1,$2,$3,$4,$5,nullif($6,''),$7,$8,$9,$10)`, i.ID, i.GuardianID, i.EmailDigest[:], i.EmailHint, i.TokenHash[:], i.ProviderID, i.ExpiresAt, i.InvitedBy, key, i.CreatedAt); err != nil {
			return fmt.Errorf("create guardian invitation: %w", err)
		}
		if g.Enqueue == nil {
			return application.ErrUnavailable
		}
		if err := g.Enqueue(ctx, tx, i, email, ticket.URL); err != nil {
			return err
		}
		return g.record(ctx, tx, "auth.guardian_invitation.create", "auth.guardian_invitation", i.ID, "", "pending")
	})
	return i, replay, err
}

func guardianInvitationByToken(ctx context.Context, tx pgx.Tx, digest [32]byte) (domain.GuardianInvitation, error) {
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.token_hash',$1,true)", hex.EncodeToString(digest[:])); err != nil {
		return domain.GuardianInvitation{}, fmt.Errorf("scope token: %w", err)
	}
	return readGuardianInvitation(tx.QueryRow(ctx, guardianInvitationFields+"WHERE token_hash=auth.current_token_hash()"))
}

// ByToken implements application.GuardianStore, before any unit is known.
func (g Guardians) ByToken(ctx context.Context, digest [32]byte) (i domain.GuardianInvitation, err error) {
	err = pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		i, err = guardianInvitationByToken(ctx, tx, digest)
		return err
	})
	if err != nil {
		return i, fmt.Errorf("guardian invitation: %w", err)
	}
	return i, nil
}

// Accept implements application.GuardianStore. It creates the account when the identity has none and leaves every
// role of an existing one alone.
func (g Guardians) Accept(ctx context.Context, digest [32]byte, foundation value.ID, user string) (a application.Account, replay bool, err error) {
	err = pgx.BeginFunc(ctx, g.Pool, func(tx pgx.Tx) error {
		i, err := guardianInvitationByToken(ctx, tx, digest)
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
		scoped := asGuardian(ctx, a.ID, i.UnitID, foundation)
		if err := db.ScopeTx(scoped, tx); err != nil {
			return err
		}
		// Decide again on the locked row: another request may have used or replaced the invitation meanwhile.
		if i, err = readGuardianInvitation(tx.QueryRow(ctx, guardianInvitationFields+"WHERE id=$1 FOR UPDATE", i.ID)); err != nil {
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
			if _, err := tx.Exec(ctx, `INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id,created_at) VALUES($1,auth.current_clerk_user(),'guardian',$2,$3)`, a.ID, foundation, a.CreatedAt); err != nil {
				return linkError("create guardian account", err)
			}
		}
		return g.link(scoped, tx, i, a.ID)
	})
	if err != nil {
		return application.Account{}, false, fmt.Errorf("accept guardian invitation: %w", err)
	}
	return a, replay, nil
}

// holder is the account that takes the link: the identity's own, or a new guardian account when it has none.
func (g Guardians) holder(existing *application.Account, foundation value.ID) (application.Account, error) {
	switch {
	case existing == nil:
		return application.Account{ID: value.NewID(), Kind: "guardian", Status: "active", FoundationID: &foundation, CreatedAt: g.Clock.Now(), Version: 1}, nil
	case existing.Status != "active":
		return application.Account{}, domain.ErrAccountInactive
	case existing.FoundationID == nil || *existing.FoundationID != foundation:
		return application.Account{}, domain.ErrOtherFoundation
	default:
		return *existing, nil
	}
}

// asGuardian scopes ctx to the unit that invited account, acting and audited as the guardian.
func asGuardian(ctx context.Context, account, unit, foundation value.ID) context.Context {
	actor, _ := tenancy.ActorFrom(ctx)
	actor.Kind, actor.Subject, actor.Role = tenancy.ActorUser, account.String(), guardianRole
	ctx = tenancy.WithActor(tenancy.WithSubject(ctx, account.String()), actor)
	return tenancy.With(ctx, tenancy.Scope{Subject: account.String(), Unit: unit, Foundation: foundation, Write: true})
}

func (g Guardians) link(ctx context.Context, tx pgx.Tx, i domain.GuardianInvitation, account value.ID) error {
	now, id := g.Clock.Now(), value.NewID()
	if _, err := tx.Exec(ctx, `INSERT INTO auth.guardian_account(id,account_id,guardian_id,linked_at) VALUES($1,$2,$3,$4)`, id, account, i.GuardianID, now); err != nil {
		return linkError("link guardian", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.guardian_invitation SET status='accepted',account_id=$2,accepted_at=$3,version=version+1 WHERE id=$1`, i.ID, account, now); err != nil {
		return fmt.Errorf("accept guardian invitation: %w", err)
	}
	return g.record(ctx, tx, "auth.guardian_account_link.create", "auth.guardian_account", id, "", "active")
}

func linkError(op string, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		if pg.ConstraintName == "guardian_account_guardian" {
			return domain.ErrGuardianLinked
		}
		return domain.ErrAccountTaken
	}
	return fmt.Errorf("%s: %w", op, err)
}

const guardianLinkFields = `SELECT id,unit_id,foundation_id,guardian_id,account_id,linked_at,version FROM auth.guardian_account `

// Status implements application.GuardianStore with the active link and the latest invitation.
func (g Guardians) Status(ctx context.Context, guardian value.ID) (link *domain.GuardianLink, invitation *domain.GuardianInvitation, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, guardianLinkFields+`WHERE guardian_id=$1 AND status='active'`, guardian)
		if err != nil {
			return fmt.Errorf("read guardian link: %w", err)
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.GuardianLink])
		if err != nil {
			return fmt.Errorf("read guardian link: %w", err)
		}
		if len(found) == 1 {
			link = &found[0]
		}
		i, err := readGuardianInvitation(tx.QueryRow(ctx, guardianInvitationFields+`WHERE guardian_id=$1 ORDER BY created_at DESC,id DESC LIMIT 1`, guardian))
		if errors.Is(err, domain.ErrInvitationNotFound) {
			return nil
		}
		invitation = &i
		return err
	})
	return link, invitation, err
}

// RevokeInvitation implements application.GuardianStore.
func (g Guardians) RevokeInvitation(ctx context.Context, id value.ID) (i domain.GuardianInvitation, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		if i, err = readGuardianInvitation(tx.QueryRow(ctx, guardianInvitationFields+"WHERE id=$1 FOR UPDATE", id)); err != nil {
			return err
		}
		if i.Status != "pending" {
			return application.ErrNotPending
		}
		if _, err := tx.Exec(ctx, `UPDATE auth.guardian_invitation SET status='revoked',version=version+1 WHERE id=$1`, id); err != nil {
			return fmt.Errorf("revoke guardian invitation: %w", err)
		}
		i.Status, i.Version = "revoked", i.Version+1
		return g.record(ctx, tx, "auth.guardian_invitation.revoke", "auth.guardian_invitation", id, "pending", "revoked")
	})
	return i, err
}

// RevokeLink implements application.GuardianStore. The account keeps its links in other units and its staff roles.
func (g Guardians) RevokeLink(ctx context.Context, id value.ID) (l domain.GuardianLink, err error) {
	err = g.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `UPDATE auth.guardian_account SET status='revoked',revoked_at=$2,version=version+1 WHERE id=$1 AND unit_id=tenancy.current_unit() AND status='active'
 RETURNING id,unit_id,foundation_id,guardian_id,account_id,linked_at,version`, id, g.Clock.Now()).
			Scan(&l.ID, &l.UnitID, &l.FoundationID, &l.GuardianID, &l.AccountID, &l.LinkedAt, &l.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.ErrMissing
		}
		if err != nil {
			return fmt.Errorf("revoke guardian link: %w", err)
		}
		return g.record(ctx, tx, "auth.guardian_account_link.revoke", "auth.guardian_account", id, "active", "revoked")
	})
	return l, err
}

// FamilyLinks lists the units where account is linked to a guardian while the account may sign in.
func (r Accounts) FamilyLinks(ctx context.Context, account value.ID) (out []access.FamilyLink, err error) {
	b := &pgx.Batch{}
	b.Queue("SELECT set_config('app.subject',$1,true)", account.String())
	b.Queue(`SELECT g.unit_id,g.foundation_id,g.guardian_id FROM auth.guardian_account g JOIN auth.account a ON a.id=g.account_id
 WHERE g.account_id=$1 AND g.status='active' AND a.status='active' ORDER BY g.linked_at,g.id`, account).Query(func(rows pgx.Rows) error {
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
