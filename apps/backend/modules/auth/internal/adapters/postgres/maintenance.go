package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

func queue(ctx context.Context, tx pgx.Tx, id value.ID, op, user string) error {
	_, err := tx.Exec(ctx, `INSERT INTO provider_retry(id,operation,provider_id) VALUES($1,$2,$3)
 ON CONFLICT(unit_id,id) DO UPDATE SET provider_id=excluded.provider_id`, id, op, user)
	if err != nil {
		return fmt.Errorf("queue identity operation: %w", err)
	}
	return nil
}

// Serialize provider calls against reactivation and check the current binding.
// An old job cannot ban a user who was reactivated or replaced.
func (r Invitations) retry(ctx context.Context, id value.ID) error {
	return r.scoped(ctx, func(tx pgx.Tx) error { return r.retryTx(ctx, tx, id) })
}

func (r Invitations) retryTx(ctx context.Context, tx pgx.Tx, id value.ID) error {
	var op, user string
	err := tx.QueryRow(ctx, "SELECT operation,provider_id FROM provider_retry WHERE id=$1 FOR UPDATE", id).Scan(&op, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read identity operation: %w", err)
	}
	if op == "ban" {
		if err := accountScope(ctx, tx, []value.ID{id}); err != nil {
			return err
		}
		var status, current string
		if err := tx.QueryRow(ctx, "SELECT status,clerk_user_id FROM account WHERE id=$1 FOR UPDATE", id).Scan(&status, &current); err != nil {
			return fmt.Errorf("lock identity: %w", err)
		}
		if current == user && status == "deactivated" {
			if err := r.Identity.BanUser(ctx, user); err != nil {
				return application.ErrIdentityUnavailable
			}
		}
	} else if err := r.Identity.RevokeInvitation(ctx, user); err != nil {
		return application.ErrIdentityUnavailable
	}
	if _, err := tx.Exec(ctx, "DELETE FROM provider_retry WHERE id=$1 AND provider_id=$2", id, user); err != nil {
		return fmt.Errorf("complete identity operation: %w", err)
	}
	return nil
}

// Subscribe retries only committed work. A delivered event whose queue entry
// was already handled by the request is a no-op.
func (r Invitations) Subscribe(bus event.Bus) error {
	const handler = "auth.apply_ban"
	return bus.Subscribe(domain.AccountDeactivated, handler, func(ctx context.Context, e event.Event) error {
		var payload domain.AccountDeactivatedV1
		s, ok := tenancy.From(ctx)
		if !ok || s.Subject != event.RelaySubject || !s.Write || s.Unit != e.UnitID || json.Unmarshal(e.Payload, &payload) != nil || payload.UnitID != e.UnitID || payload.AccountID == (value.ID{}) {
			return event.Poison(errors.New("invalid deactivation event"))
		}
		return event.Once(ctx, r.Pool, handler, e, func(ctx context.Context, tx pgx.Tx) error { return r.retryTx(ctx, tx, payload.AccountID) })
	})
}

func (r Invitations) Maintain(ctx context.Context) error {
	rows, err := r.Pool.Query(ctx, "SELECT * FROM maintenance_units() ORDER BY 1")
	if err != nil {
		return fmt.Errorf("find maintenance units: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("collect maintenance units: %w", err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "job:reconcile"})
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Subject: "job:reconcile"})
		if err := r.RetryUnit(scoped); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (r Invitations) RetryUnit(ctx context.Context) error {
	var ids []value.ID
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE invitation SET status='expired',version=version+1 WHERE status='pending' AND expires_at<=$1 RETURNING id,board_foundation IS NOT NULL,coalesce(clerk_invitation_id,'')`, r.Clock.Now())
		if err != nil {
			return fmt.Errorf("expire invitations: %w", err)
		}
		type expired struct {
			ID       value.ID
			Board    bool
			Provider string
		}
		expiredRows, err := pgx.CollectRows(rows, pgx.RowToStructByPos[expired])
		if err != nil {
			return fmt.Errorf("read expired invitations: %w", err)
		}
		for _, i := range expiredRows {
			if i.Provider != "" {
				if err := queue(ctx, tx, i.ID, "revoke", i.Provider); err != nil {
					return err
				}
			}
			kind := "invitation"
			if i.Board {
				kind = "board_invitation"
			}
			if err := r.record(ctx, tx, kind, "expire", i.ID, "pending", "expired"); err != nil {
				return err
			}
		}
		rows, err = tx.Query(ctx, "SELECT id FROM provider_retry ORDER BY id")
		if err != nil {
			return fmt.Errorf("list retries: %w", err)
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("read retries: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		if err := r.retry(ctx, id); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
