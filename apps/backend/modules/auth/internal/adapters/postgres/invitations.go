package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
	Pool    *pgxpool.Pool
	Effects InvitationEffects
	Clock   value.Clock
}

const invitationFields = `SELECT id,unit_id,staff_id,invited_by,account_id,purpose,status,email,
 coalesce(clerk_invitation_id,''),roles,token_hash,created_at,expires_at,accepted_at,version,coalesce(accept_key,'') FROM invitation `

func readInvitation(row pgx.Row) (domain.Invitation, string, error) {
	var i domain.Invitation
	var digest []byte
	var key string
	err := row.Scan(&i.ID, &i.UnitID, &i.StaffID, &i.InvitedBy, &i.AccountID, &i.Purpose, &i.Status, &i.Email, &i.ProviderID, &i.Roles, &digest, &i.CreatedAt, &i.ExpiresAt, &i.AcceptedAt, &i.Version, &key)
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
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO invitation(id,purpose,staff_id,email,roles,token_hash,expires_at,invited_by,created_at,create_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT DO NOTHING`, i.ID, i.Purpose, i.StaffID, i.Email, i.Roles, i.TokenHash[:], i.ExpiresAt, i.InvitedBy, i.CreatedAt, key)
		if err != nil {
			return fmt.Errorf("reserve invitation: %w", err)
		}
		if tag.RowsAffected() == 0 {
			old, _, err := readInvitation(tx.QueryRow(ctx, invitationFields+"WHERE invited_by=$1 AND create_key=$2", i.InvitedBy, key))
			if errors.Is(err, domain.ErrInvitationNotFound) {
				return domain.ErrInvitationPending
			}
			if err != nil {
				return err
			}
			if !old.SameRequest(i) {
				return domain.ErrKeyReused
			}
			i, replay = old, true
			return nil
		}
		exists, err := r.Effects.HasAccount(ctx, i.StaffID)
		if err != nil {
			return err
		}
		if exists {
			return domain.ErrAccountExists
		}
		ticket, err := issue()
		if err != nil {
			return err
		}
		if ticket.ID != "" {
			if _, err := tx.Exec(ctx, "UPDATE invitation SET clerk_invitation_id=$1 WHERE id=$2", ticket.ID, i.ID); err != nil {
				return fmt.Errorf("save provider reference: %w", err)
			}
			i.ProviderID = ticket.ID
		}
		if err := r.Effects.Enqueue(ctx, tx, i, ticket.URL); err != nil {
			return err
		}
		e, err := event.New(domain.InvitationSent, i.UnitID, i.CreatedAt, domain.InvitationSentV1{Kind: "staff", InvitationID: i.ID, StaffID: &i.StaffID, UnitID: i.UnitID, ExpiresAt: i.ExpiresAt})
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, "auth", e)
	})
	if err != nil {
		return domain.Invitation{}, false, fmt.Errorf("store invitation: %w", err)
	}
	return i, replay, nil
}

// Accept serializes by token. The row lock protects both the account insert
// and the membership grant, including retries with different keys.
func (r Invitations) Accept(ctx context.Context, key string, digest [32]byte, user, email string) (application.Account, value.ID, bool, error) {
	var a application.Account
	var unit value.ID
	var replay bool
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		i, previous, err := byToken(ctx, tx, digest, true)
		if err != nil {
			return err
		}
		unit = i.UnitID
		if _, err := tx.Exec(ctx, "SELECT set_config('auth.clerk_user',$1,true)", user); err != nil {
			return fmt.Errorf("scope accepting user: %w", err)
		}
		err = tx.QueryRow(ctx, `SELECT id,kind,status,staff_id,foundation_id,created_at,version FROM account WHERE clerk_user_id=auth.current_clerk_user()`).Scan(&a.ID, &a.Kind, &a.Status, &a.StaffID, &a.FoundationID, &a.CreatedAt, &a.Version)
		var current *value.ID
		if err == nil {
			current = &a.ID
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read accepting account: %w", err)
		}
		now := r.Clock.Now()
		used, err := i.CheckAcceptance(now, current, email)
		if err != nil {
			return err
		}
		if used {
			replay = key == previous
			return nil
		}
		if current != nil || i.Purpose != "new_account" {
			return domain.ErrAccountExists
		}
		foundation, err := r.Effects.Foundation(ctx, unit)
		if err != nil {
			return err
		}
		a = application.Account{ID: value.NewID(), Kind: "staff", Status: "active", StaffID: &i.StaffID, FoundationID: &foundation, CreatedAt: now, Version: 1}
		return r.grant(ctx, tx, i, a, key)

	})
	if err != nil {
		return application.Account{}, value.ID{}, false, fmt.Errorf("accept staff invitation: %w", err)
	}
	return a, unit, replay, nil
}

func (r Invitations) grant(ctx context.Context, tx pgx.Tx, i domain.Invitation, a application.Account, key string) error {
	unit, foundation, now := i.UnitID, *a.FoundationID, a.CreatedAt
	ctx = tenancy.WithSubject(ctx, a.ID.String())
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: a.ID.String(), Unit: unit, Foundation: foundation, Write: true})
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO account(id,clerk_user_id,kind,staff_id,foundation_id,created_at)
 VALUES($1,auth.current_clerk_user(),'staff',$2,$3,$4) ON CONFLICT DO NOTHING`, a.ID, i.StaffID, foundation, now)
	if err != nil {
		return fmt.Errorf("insert account: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.ErrAccountExists
	}
	if err := r.Effects.GrantFromInvitation(ctx, tx, unit, a.ID, i.InvitedBy, i.Roles); err != nil {
		return err
	}
	updated, err := tx.Exec(ctx, `UPDATE invitation SET status='accepted',account_id=$1,accepted_at=$2,version=version+1,accept_key=$3 WHERE id=$4`, a.ID, now, key, i.ID)
	if err != nil {
		return fmt.Errorf("accept invitation: %w", err)
	}
	if updated.RowsAffected() != 1 {
		return domain.ErrInvitationUsed
	}
	e, err := event.New(domain.InvitationAccepted, unit, now, domain.InvitationAcceptedV1{InvitationID: i.ID, AccountID: a.ID, UnitID: unit, StaffID: &i.StaffID, Purpose: i.Purpose, AcceptedAt: now})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "auth", e)
}

var _ application.InvitationStore = Invitations{}
