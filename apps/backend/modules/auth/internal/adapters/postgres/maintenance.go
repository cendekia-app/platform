package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

func queue(ctx context.Context, tx pgx.Tx, id value.ID, op, user string) error {
	query := `INSERT INTO provider_retry(id,operation,provider_id) VALUES($1,$2,$3)
 ON CONFLICT(unit_id,id) DO UPDATE SET provider_id=excluded.provider_id, operation=excluded.operation,account_version=NULL`
	if op == "revoke" {
		query = "INSERT INTO provider_retry(id,operation,provider_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING"
	}
	_, err := tx.Exec(ctx, query, id, op, user)
	if err != nil {
		return fmt.Errorf("queue identity operation: %w", err)
	}
	return nil
}

// A short lease serializes delivery without keeping a transaction open
// across the network. A crashed worker leaves the job available after expiry.
type delivery struct {
	id       value.ID
	op, user string
	version  *int32
	until    time.Time
}

func (r Invitations) retry(ctx context.Context, id value.ID) error {
	return r.deliver(ctx, id, "", event.Event{})
}

func (r Invitations) deliver(ctx context.Context, id value.ID, handler string, e event.Event) error {
	d := delivery{id: id}
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		if handler != "" {
			var done bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM inbox WHERE event_id=$1 AND handler=$2)", e.ID, handler).Scan(&done); err != nil {
				return fmt.Errorf("check identity delivery: %w", err)
			}
			if done {
				return nil
			}
		}
		return d.claim(ctx, tx)
	})
	if err != nil {
		return err
	}
	if d.op != "" {
		callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := r.applyProvider(callCtx, d.op, d.user); err != nil {
			return errors.Join(err, r.scoped(ctx, func(tx pgx.Tx) error {
				_, releaseErr := tx.Exec(ctx, "UPDATE provider_retry SET leased_until=NULL WHERE id=$1 AND leased_until=$2", id, d.until)
				if releaseErr != nil {
					return fmt.Errorf("release identity lease: %w", releaseErr)
				}
				return nil
			}))
		}
	}
	finish := func(ctx context.Context, tx pgx.Tx) error {
		if d.op == "" {
			return nil
		}
		tag, err := tx.Exec(ctx, "DELETE FROM provider_retry WHERE id=$1 AND operation=$2 AND provider_id=$3 AND leased_until=$4 AND account_version IS NOT DISTINCT FROM $5", id, d.op, d.user, d.until, d.version)
		if err != nil {
			return fmt.Errorf("complete identity operation: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return application.ErrIdentityUnavailable
		}
		if d.op == "unban" {
			return r.unban(ctx, tx, id, d.user, d.version)
		}
		return nil
	}
	if handler != "" {
		return event.Once(ctx, r.Pool, handler, e, finish)
	}
	return r.scoped(ctx, func(tx pgx.Tx) error { return finish(ctx, tx) })
}

func (d *delivery) claim(ctx context.Context, tx pgx.Tx) error {
	var busy bool
	err := tx.QueryRow(ctx, `SELECT operation,provider_id,account_version,coalesce(leased_until>clock_timestamp(),false)
 FROM provider_retry WHERE id=$1 FOR UPDATE`, d.id).Scan(&d.op, &d.user, &d.version, &busy)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read identity operation: %w", err)
	}
	if busy {
		return application.ErrIdentityUnavailable
	}
	if d.op == "ban" || d.op == "unban" {
		if err := accountScope(ctx, tx, []value.ID{d.id}); err != nil {
			return err
		}
		var valid bool
		query := "SELECT status='deactivated' AND clerk_user_id=$2 FROM account WHERE id=$1"
		args := []any{d.id, d.user}
		if d.op == "unban" {
			query = "SELECT status='deactivated' AND clerk_user_id=$2 AND version IS NOT DISTINCT FROM $3 FROM account WHERE id=$1"
			args = append(args, d.version)
		}
		if err := tx.QueryRow(ctx, query, args...).Scan(&valid); err != nil {
			return fmt.Errorf("check pending identity: %w", err)
		}
		if !valid {
			d.op = ""
			_, err := tx.Exec(ctx, "DELETE FROM provider_retry WHERE id=$1", d.id)
			if err != nil {
				return fmt.Errorf("discard stale identity operation: %w", err)
			}
			return nil
		}
	}
	if err := tx.QueryRow(ctx, "UPDATE provider_retry SET leased_until=clock_timestamp()+interval '1 minute' WHERE id=$1 RETURNING leased_until", d.id).Scan(&d.until); err != nil {
		return fmt.Errorf("lease identity operation: %w", err)
	}
	return nil
}

// Local access stays disabled until the provider confirms the committed
// request. The request handler or app worker then activates the account.
const unbanRequested = "auth.unban_requested"

type retryPayload struct {
	AccountID value.ID `json:"accountId"`
	UnitID    value.ID `json:"unitId"`
}

func (r Invitations) requestUnban(ctx context.Context, tx pgx.Tx, a linked) error {
	if err := queue(ctx, tx, a.ID, "unban", a.user); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE provider_retry SET account_version=$2 WHERE id=$1", a.ID, a.Version); err != nil {
		return fmt.Errorf("bind activation: %w", err)
	}
	s, _ := tenancy.From(ctx)
	e, err := event.New(unbanRequested, s.Unit, r.Clock.Now(), retryPayload{a.ID, s.Unit})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "auth", e)
}

func (r Invitations) applyProvider(ctx context.Context, op, user string) error {
	var err error
	switch op {
	case "unban":
		err = r.Identity.UnbanUser(ctx, user)
	case "ban", "retire":
		err = r.Identity.BanUser(ctx, user)
	case "reset":
		if err = r.Identity.RevokeSessions(ctx, user); err == nil {
			err = r.Identity.DisableMFA(ctx, user)
		}
	case "revoke":
		err = r.Identity.RevokeInvitation(ctx, user)
	default:
		return errors.New("unknown identity operation")
	}
	if err != nil {
		return application.ErrIdentityUnavailable
	}
	return nil
}

// Subscribe retries only committed work. A delivered event whose queue entry
// was already handled by the request is a no-op.
func (r Invitations) Subscribe(bus event.Bus) error {
	if err := r.subscribeRetry(bus, domain.AccountDeactivated, "auth.apply_ban"); err != nil {
		return err
	}
	return r.subscribeRetry(bus, unbanRequested, "auth.apply_unban")
}
func (r Invitations) subscribeRetry(bus event.Bus, name, handler string) error {
	return bus.Subscribe(name, handler, func(ctx context.Context, e event.Event) error {
		var payload retryPayload
		s, ok := tenancy.From(ctx)
		if !ok || s.Subject != event.RelaySubject || !s.Write || s.Unit != e.UnitID || json.Unmarshal(e.Payload, &payload) != nil || payload.UnitID != e.UnitID || payload.AccountID == (value.ID{}) {
			return event.Poison(errors.New("invalid identity retry event"))
		}
		ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
		return r.deliver(ctx, payload.AccountID, handler, e)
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
		rows, err = tx.Query(ctx, "SELECT id FROM provider_retry WHERE operation<>'unban' ORDER BY id")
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

func (r Invitations) unban(ctx context.Context, tx pgx.Tx, id value.ID, user string, version *int32) error {
	a, err := readAccount(ctx, tx, id, true)
	if err != nil {
		return err
	}
	if a.user != user || a.Status != "deactivated" || version == nil || a.Version != *version {
		return nil
	}
	return r.transition(ctx, tx, &a.Account, true)
}
