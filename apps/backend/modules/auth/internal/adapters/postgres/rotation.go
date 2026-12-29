package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

func (r Invitations) boardScope(ctx context.Context, f value.ID) (context.Context, error) {
	actor, ok := tenancy.SubjectFrom(ctx)
	if !ok || !tenancy.IsConsole(ctx) || tenancy.HasTenantOrigin(ctx) || r.Boards == nil {
		return ctx, tenancy.ErrForbidden
	}
	units, err := r.Boards.BoardUnits(ctx, f)
	if err != nil {
		return ctx, err
	}
	if len(units) == 0 {
		return ctx, application.ErrMissing
	}
	return tenancy.With(ctx, tenancy.Scope{Subject: actor, Unit: units[0], Foundation: f, Write: true}), nil
}

func boardSetting(ctx context.Context, tx pgx.Tx, f *value.ID) error {
	if f == nil {
		return nil
	}
	return access.ScopeBoardInvitations(ctx, tx, *f)
}

func (r Invitations) List(ctx context.Context, p application.Page) ([]domain.Invitation, *string, error) {
	after, err := cursor(p)
	if err != nil {
		return nil, nil, err
	}
	if p.Board != nil {
		ctx, err = r.boardScope(ctx, *p.Board)
		if err != nil {
			return nil, nil, err
		}
	}
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) {
		return nil, nil, tenancy.ErrForbidden
	}
	var items []domain.Invitation
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		if err := boardSetting(ctx, tx, p.Board); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, invitationFields+`WHERE unit_id=$1 AND board_foundation IS NOT DISTINCT FROM $2::uuid
 AND ($3='' OR status=$3) AND ($4='' OR staff_id::text=$4)
 AND ($5::uuid IS NULL OR (created_at,id)<(SELECT created_at,id FROM invitation WHERE id=$5))
 ORDER BY created_at DESC,id DESC LIMIT $6`, s.Unit, p.Board, p.Status, p.Staff, after, p.Limit+1)
		if err != nil {
			return fmt.Errorf("list invitations: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			i, _, err := readInvitation(rows)
			if err != nil {
				return err
			}
			items = append(items, i)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read invitations: %w", err)
		}
		return nil
	})
	var next *string
	if len(items) > int(p.Limit) {
		items = items[:p.Limit]
		last := items[len(items)-1].ID.String()
		next = &last
	}
	return items, next, err
}

func (r Invitations) Board(ctx context.Context, f value.ID, email, key string) (domain.Invitation, bool, error) {
	ctx, err := r.boardScope(ctx, f)
	if err != nil {
		return domain.Invitation{}, false, err
	}
	s, _ := tenancy.From(ctx)
	actor, err := value.ParseID(s.Subject)
	if err != nil {
		return domain.Invitation{}, false, tenancy.ErrForbidden
	}
	i, token := domain.NewInvitation(r.Clock.Now(), s.Unit, value.ID{}, actor, strings.TrimSpace(email), []string{"foundation_board"})
	i.Board = &f
	var replay bool
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		if err := boardSetting(ctx, tx, &f); err != nil {
			return err
		}
		replay, err = r.issue(ctx, tx, key, &i, token)
		return err
	})
	if !replay {
		err = r.compensate(ctx, i, err)
	}
	return i, replay, err
}

func (r Invitations) issue(ctx context.Context, tx pgx.Tx, key string, i *domain.Invitation, token string) (bool, error) {
	return r.insert(ctx, tx, key, i, func() (application.ClerkInvitation, error) {
		return r.ticket(ctx, i.Email, token)
	})
}

func (r Invitations) ticket(ctx context.Context, email, token string) (application.ClerkInvitation, error) {
	link := application.InvitationLink(r.WebOrigin, token)
	ticket, err := r.Identity.CreateInvitation(ctx, email, link, 7)
	if errors.Is(err, application.ErrEmailExists) {
		return application.ClerkInvitation{URL: link}, nil
	}
	if err != nil {
		return application.ClerkInvitation{}, application.ErrIdentityUnavailable
	}
	return ticket, nil
}

func (r Invitations) compensate(ctx context.Context, i domain.Invitation, err error) error {
	if err != nil && i.ProviderID != "" {
		if e := r.Identity.RevokeInvitation(context.WithoutCancel(ctx), i.ProviderID); e != nil {
			return errors.Join(err, application.ErrIdentityUnavailable)
		}
	}
	return err
}

func locked(ctx context.Context, tx pgx.Tx, id value.ID, board bool) (domain.Invitation, error) {
	i, _, err := readInvitation(tx.QueryRow(ctx, invitationFields+"WHERE id=$1 AND (board_foundation IS NOT NULL)=$2 FOR UPDATE", id, board))
	if errors.Is(err, domain.ErrInvitationNotFound) {
		return i, application.ErrMissing
	}
	return i, err
}

func (r Invitations) cancel(ctx context.Context, tx pgx.Tx, i *domain.Invitation) error {
	if _, err := tx.Exec(ctx, "UPDATE invitation SET status='revoked',version=version+1 WHERE id=$1", i.ID); err != nil {
		return fmt.Errorf("revoke: %w", err)
	}
	if i.ProviderID != "" {
		if err := queue(ctx, tx, i.ID, "revoke", i.ProviderID); err != nil {
			return err
		}
	}
	old := i.Status
	i.Status = "revoked"
	i.Version++
	return r.record(ctx, tx, resource(*i), "revoke", i.ID, old, i.Status)
}

func (r Invitations) Revoke(ctx context.Context, id value.ID, board bool) (domain.Invitation, error) {
	var i domain.Invitation
	var f *value.ID
	if board {
		if r.Console.Pool == nil || !tenancy.IsConsole(ctx) || tenancy.HasTenantOrigin(ctx) {
			return i, tenancy.ErrForbidden
		}
		err := db.InConsoleTx(ctx, r.Console.Pool, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, "SELECT board_foundation FROM auth.invitation WHERE id=$1 AND board_foundation IS NOT NULL", id).Scan(&f); err != nil {
				return application.ErrMissing
			}
			return nil
		})
		if err != nil {
			return i, err
		}
		ctx, err = r.boardScope(ctx, *f)
		if err != nil {
			return i, err
		}
	}
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		if err := boardSetting(ctx, tx, f); err != nil {
			return err
		}
		var err error
		i, err = locked(ctx, tx, id, board)
		if err != nil {
			return err
		}
		if i.Status != "pending" || !r.Clock.Now().Before(i.ExpiresAt) {
			return application.ErrNotPending
		}
		return r.cancel(ctx, tx, &i)
	})
	if err == nil && i.ProviderID != "" {
		err = r.retry(ctx, id)
	}
	return i, err
}

func (r Invitations) Resend(ctx context.Context, id value.ID, key string) (domain.Invitation, bool, error) {
	var next domain.Invitation
	var replay, revoke bool
	s, ok := tenancy.From(ctx)
	actor, err := value.ParseID(s.Subject)
	if !ok || !s.Write || err != nil {
		return next, false, tenancy.ErrForbidden
	}
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		old, err := locked(ctx, tx, id, false)
		if err != nil {
			return err
		}
		existing, _, err := readInvitation(tx.QueryRow(ctx, invitationFields+"WHERE invited_by=$1 AND create_key=$2", actor, key))
		if err == nil {
			if existing.Replaces == nil || *existing.Replaces != id {
				return domain.ErrKeyReused
			}
			next, replay = existing, true
			return nil
		}
		if !errors.Is(err, domain.ErrInvitationNotFound) {
			return err
		}
		if err := r.allowResend(ctx, actor, old); err != nil {
			return err
		}
		if err := r.cancel(ctx, tx, &old); err != nil {
			return err
		}
		revoke = old.ProviderID != ""
		var token string
		next, token = domain.NewInvitation(r.Clock.Now(), s.Unit, old.StaffID, actor, old.Email, old.Roles)
		next.AccountID, next.Purpose, next.Replaces = old.AccountID, old.Purpose, &old.ID
		if next.PreviousEmail, err = r.leaves(ctx, next); err != nil {
			return err
		}
		replay, err = r.issue(ctx, tx, key, &next, token)
		return err
	})
	if err != nil {
		if !replay {
			err = r.compensate(ctx, next, err)
		}
		return next, false, err
	}
	if revoke {
		err = r.retry(ctx, id)
	}
	return next, replay, err
}

// leaves returns the address a relink takes the account away from, as it is now: another move may have been accepted
// since the first link. It is empty for a new account.
func (r Invitations) leaves(ctx context.Context, i domain.Invitation) (string, error) {
	if i.Purpose != "relink" {
		return "", nil
	}
	user, err := Accounts{Pool: r.Pool}.Identity(ctx, *i.AccountID)
	if err != nil {
		return "", err
	}
	email, err := r.Identity.PrimaryVerifiedEmail(ctx, user)
	if err != nil {
		return "", application.ErrIdentityUnavailable
	}
	if strings.EqualFold(email, i.Email) {
		return "", application.ErrNotResendable // the account already signs in with the new address
	}
	return email, nil
}

func (r Invitations) allowResend(ctx context.Context, actor value.ID, old domain.Invitation) error {
	if old.Status != "pending" && old.Status != "expired" {
		return application.ErrNotResendable
	}
	if old.Purpose == "relink" {
		if err := r.target(ctx, *old.AccountID, true); err != nil {
			return err
		}
		return r.mayMove(ctx, actor, *old.AccountID)
	}
	return r.Roles.CanGrant(ctx, old.Roles)
}
