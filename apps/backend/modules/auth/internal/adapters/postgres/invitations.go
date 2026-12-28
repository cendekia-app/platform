package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// InvitationEffects joins the caller's transaction for mail and membership.
type InvitationEffects interface {
	Enqueue(context.Context, pgx.Tx, domain.Invitation, string) error
	GrantFromInvitation(context.Context, pgx.Tx, value.ID, value.ID, value.ID, []string) error
	Foundation(context.Context, value.ID) (value.ID, error)
	HasAccount(context.Context, value.ID) (bool, error)
}

// Invitations stores the invitation, account and outbox changes together.
type Invitations struct {
	Identity  application.IdentityProvider
	WebOrigin string
	Roles     access.Service
	Audit     audit.Service
	Console   db.ConsolePool
	Boards    access.BoardDirectory
	Pool      *pgxpool.Pool
	Effects   InvitationEffects
	Clock     value.Clock
}

const invitationFields = `SELECT id,unit_id,coalesce(staff_id,'00000000-0000-0000-0000-000000000000'),invited_by,account_id,purpose,status,email,
 coalesce(clerk_invitation_id,''),roles,token_hash,created_at,expires_at,accepted_at,version,coalesce(accept_key,''),board_foundation,replaces_id FROM invitation `

func readInvitation(row pgx.Row) (domain.Invitation, string, error) {
	var i domain.Invitation
	var digest []byte
	var key string
	err := row.Scan(&i.ID, &i.UnitID, &i.StaffID, &i.InvitedBy, &i.AccountID, &i.Purpose, &i.Status, &i.Email, &i.ProviderID, &i.Roles, &digest, &i.CreatedAt, &i.ExpiresAt, &i.AcceptedAt, &i.Version, &key, &i.Board, &i.Replaces)
	if errors.Is(err, pgx.ErrNoRows) {
		return i, "", domain.ErrInvitationNotFound
	}
	if err != nil {
		return i, "", fmt.Errorf("read invitation: %w", err)
	}
	copy(i.TokenHash[:], digest)
	return i, key, nil
}

func byToken(ctx context.Context, tx pgx.Tx, digest [32]byte, lock bool) (domain.Invitation, string, error) {
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.token_hash',$1,true)", hex.EncodeToString(digest[:])); err != nil {
		return domain.Invitation{}, "", fmt.Errorf("scope token: %w", err)
	}
	q := invitationFields + "WHERE token_hash = auth.current_token_hash()"
	if lock {
		// The update policy deliberately hides terminal rows from FOR UPDATE.
		// A racing acceptance may finish while we wait for the lock.
		i, key, err := readInvitation(tx.QueryRow(ctx, q+" FOR UPDATE"))
		if !errors.Is(err, domain.ErrInvitationNotFound) {
			return i, key, err
		}
		i, key, err = readInvitation(tx.QueryRow(ctx, q))
		if err == nil && i.Status == "pending" {
			return i, "", domain.ErrInvitationNotFound
		}
		return i, key, err
	}
	return readInvitation(tx.QueryRow(ctx, q))
}

// ByToken reads only the invitation matching the digest, before unit selection.
func (r Invitations) ByToken(ctx context.Context, digest [32]byte) (domain.Invitation, error) {
	var i domain.Invitation
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		var err error
		i, _, err = byToken(ctx, tx, digest, false)
		return err
	})
	if err != nil {
		return domain.Invitation{}, fmt.Errorf("preview invitation: %w", err)
	}
	return i, nil
}

// Create reserves the pending slot before making any external call.
func (r Invitations) Create(ctx context.Context, key string, i domain.Invitation, issue func() (application.ClerkInvitation, error)) (domain.Invitation, bool, error) {
	var replay bool
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		var err error
		replay, err = r.insert(ctx, tx, key, &i, issue)
		return err
	})
	return i, replay, err
}

func (r Invitations) insert(ctx context.Context, tx pgx.Tx, key string, i *domain.Invitation, issue func() (application.ClerkInvitation, error)) (bool, error) {
	staff := &i.StaffID
	kind := "staff"
	if i.Board != nil {
		staff = nil
		kind = "board"
	}
	tag, err := tx.Exec(ctx, `INSERT INTO invitation(id,purpose,staff_id,email,roles,token_hash,expires_at,invited_by,created_at,create_key,account_id,board_foundation,replaces_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT DO NOTHING`, i.ID, i.Purpose, staff, i.Email, i.Roles, i.TokenHash[:], i.ExpiresAt, i.InvitedBy, i.CreatedAt, key, i.AccountID, i.Board, i.Replaces)
	if err != nil {
		return false, fmt.Errorf("reserve invitation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return replayCreate(ctx, tx, key, i)
	}
	if staff != nil && i.Purpose == "new_account" {
		exists, err := r.Effects.HasAccount(ctx, i.StaffID)
		if err != nil {
			return false, err
		}
		if exists {
			return false, domain.ErrAccountExists
		}
	}
	ticket, err := issue()
	if err != nil {
		return false, err
	}
	if ticket.ID != "" {
		if _, err := tx.Exec(ctx, "UPDATE invitation SET clerk_invitation_id=$1 WHERE id=$2", ticket.ID, i.ID); err != nil {
			return false, fmt.Errorf("save provider reference: %w", err)
		}
		i.ProviderID = ticket.ID
	}
	if err := r.Effects.Enqueue(ctx, tx, *i, ticket.URL); err != nil {
		return false, err
	}
	action := "create"
	if i.Replaces != nil {
		action = "resend"
	}
	if err := r.record(ctx, tx, resource(*i), action, i.ID, "", i.Status); err != nil {
		return false, err
	}
	e, err := event.New(domain.InvitationSent, i.UnitID, i.CreatedAt, domain.InvitationSentV1{Kind: kind, InvitationID: i.ID, StaffID: staff, FoundationID: i.Board, ReplacesInvitationID: i.Replaces, UnitID: i.UnitID, ExpiresAt: i.ExpiresAt})
	if err != nil {
		return false, err
	}
	return false, event.Publish(ctx, tx, "auth", e)
}

func resource(i domain.Invitation) string {
	if i.Board != nil {
		return "board_invitation"
	}
	return "invitation"
}

// Accept serializes by token. The row lock protects both the account insert
// and the membership grant, including retries with different keys.
func (r Invitations) Accept(ctx context.Context, key string, digest [32]byte, user, email string) (application.Account, value.ID, bool, error) {
	var a application.Account
	var unit, retire value.ID
	var replay bool
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		i, previous, err := byToken(ctx, tx, digest, true)
		if err != nil {
			return err
		}
		unit = i.UnitID
		existing, err := acceptingAccount(ctx, tx, user)
		if err != nil {
			return err
		}
		var current *value.ID
		if existing != nil {
			a, current = *existing, &existing.ID
		}
		now := r.Clock.Now()
		used, err := i.CheckAcceptance(now, current, email)
		if err != nil {
			return err
		}
		if i.Purpose == "relink" {
			retire = i.ID
		}
		if used {
			replay = key == previous
			return nil
		}
		if existing != nil && !joinsStaff(*existing, i) {
			return domain.ErrAccountExists
		}
		foundation, err := r.Effects.Foundation(ctx, unit)
		if err != nil {
			return err
		}
		if i.Purpose == "relink" {
			var err error
			a, err = r.relink(ctx, tx, i, key, user, foundation)
			return err
		}
		if existing != nil {
			if a, err = promoted(*existing, i, foundation); err != nil {
				return err
			}
			return r.grant(ctx, tx, i, a, key, r.promoteAccount)
		}
		if a, err = invitedAccount(i, foundation, now); err != nil {
			return err
		}
		return r.grant(ctx, tx, i, a, key, insertAccount)
	})
	if err != nil {
		return application.Account{}, value.ID{}, false, fmt.Errorf("accept staff invitation: %w", err)
	}
	return a, unit, replay, r.retireIdentity(ctx, a.ID, unit, retire)
}

// acceptingAccount reads the account of the signed-in identity, nil when it has none yet.
func acceptingAccount(ctx context.Context, tx pgx.Tx, user string) (*application.Account, error) {
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.clerk_user',$1,true)", user); err != nil {
		return nil, fmt.Errorf("scope accepting user: %w", err)
	}
	var a application.Account
	err := tx.QueryRow(ctx, `SELECT id,kind,status,staff_id,foundation_id,created_at,version FROM auth.account WHERE clerk_user_id=auth.current_clerk_user()`).
		Scan(&a.ID, &a.Kind, &a.Status, &a.StaffID, &a.FoundationID, &a.CreatedAt, &a.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read accepting account: %w", err)
	}
	return &a, nil
}

// joinsStaff reports whether a guardian's account may take the staff invitation i. A parent who joins the staff keeps
// the account and the link to their children (0036 FR-003).
func joinsStaff(a application.Account, i domain.Invitation) bool {
	return a.Kind == "guardian" && a.Status == "active" && i.Board == nil && i.Purpose == "new_account"
}

// invitedAccount is the new account that i creates.
func invitedAccount(i domain.Invitation, foundation value.ID, now time.Time) (application.Account, error) {
	a := application.Account{ID: value.NewID(), Kind: "staff", Status: "active", StaffID: &i.StaffID, FoundationID: &foundation, CreatedAt: now, Version: 1}
	if i.Board != nil {
		if *i.Board != foundation {
			return a, tenancy.ErrForbidden
		}
		a.Kind, a.StaffID = "board", nil
	}
	return a, nil
}

// promoted is a guardian's account once it is the account of the invited staff member.
func promoted(a application.Account, i domain.Invitation, foundation value.ID) (application.Account, error) {
	if a.FoundationID == nil || *a.FoundationID != foundation {
		return application.Account{}, domain.ErrAccountExists
	}
	a.Kind, a.StaffID, a.Version = "staff", &i.StaffID, a.Version+1
	return a, nil
}

func insertAccount(ctx context.Context, tx pgx.Tx, a application.Account) error {
	return savedAccount(tx.Exec(ctx, `INSERT INTO account(id,clerk_user_id,kind,staff_id,foundation_id,created_at)
 VALUES($1,auth.current_clerk_user(),$2,$3,$4,$5) ON CONFLICT DO NOTHING`, a.ID, a.Kind, a.StaffID, a.FoundationID, a.CreatedAt))
}

func (r Invitations) promoteAccount(ctx context.Context, tx pgx.Tx, a application.Account) error {
	if err := accountScope(ctx, tx, []value.ID{a.ID}); err != nil {
		return err
	}
	return savedAccount(tx.Exec(ctx, `UPDATE account SET kind='staff',staff_id=$2,version=$3,updated_at=$4 WHERE id=$1 AND kind='guardian' AND status='active'`, a.ID, a.StaffID, a.Version, r.Clock.Now()))
}

func savedAccount(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return fmt.Errorf("save account: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrAccountExists
	}
	return nil
}

func (r Invitations) retireIdentity(ctx context.Context, account, unit, retire value.ID) error {
	if retire != (value.ID{}) {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: account.String(), Unit: unit, Write: true})
		return r.retry(scoped, retire)
	}
	return nil
}

func (r Invitations) grant(ctx context.Context, tx pgx.Tx, i domain.Invitation, a application.Account, key string, save func(context.Context, pgx.Tx, application.Account) error) error {
	unit, foundation := i.UnitID, *a.FoundationID
	ctx = tenancy.WithSubject(ctx, a.ID.String())
	subject := ctx
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: a.ID.String(), Unit: unit, Foundation: foundation, Write: true})
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if err := save(ctx, tx, a); err != nil {
		return err
	}
	if i.Board != nil {
		if err := r.Roles.GrantBoard(subject, tx, foundation, a.ID); err != nil {
			return err
		}
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
	} else if err := r.Effects.GrantFromInvitation(ctx, tx, unit, a.ID, i.InvitedBy, i.Roles); err != nil {
		return err
	}
	return r.finish(ctx, tx, i, a, key)
}

func (r Invitations) finish(ctx context.Context, tx pgx.Tx, i domain.Invitation, a application.Account, key string) error {
	unit, now := i.UnitID, r.Clock.Now()
	if err := r.record(ctx, tx, resource(i), "accept", i.ID, i.Status, "accepted"); err != nil {
		return err
	}
	updated, err := tx.Exec(ctx, `UPDATE invitation SET status='accepted',account_id=$1,accepted_at=$2,version=version+1,accept_key=$3 WHERE id=$4`, a.ID, now, key, i.ID)
	if err != nil {
		return fmt.Errorf("accept invitation: %w", err)
	}
	if updated.RowsAffected() != 1 {
		return domain.ErrInvitationUsed
	}
	e, err := event.New(domain.InvitationAccepted, unit, now, domain.InvitationAcceptedV1{InvitationID: i.ID, AccountID: a.ID, UnitID: unit, StaffID: a.StaffID, Purpose: i.Purpose, AcceptedAt: now})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "auth", e)
}

var _ application.InvitationStore = Invitations{}

func replayCreate(ctx context.Context, tx pgx.Tx, key string, i *domain.Invitation) (bool, error) {
	old, _, err := readInvitation(tx.QueryRow(ctx, invitationFields+"WHERE invited_by=$1 AND create_key=$2", i.InvitedBy, key))
	if errors.Is(err, domain.ErrInvitationNotFound) {
		return false, domain.ErrInvitationPending
	}
	if err != nil {
		return false, err
	}
	if !old.SameRequest(*i) {
		return false, domain.ErrKeyReused
	}
	*i = old
	return true, nil
}
