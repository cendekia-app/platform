package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

func (r Invitations) scoped(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("auth transaction: %w", err)
	}
	return nil
}

func (r Invitations) record(ctx context.Context, tx pgx.Tx, kind, action string, id value.ID, old, next string) error {
	if r.Audit == nil {
		return application.ErrUnavailable
	}
	before, _ := json.Marshal(old)
	after, _ := json.Marshal(next)
	target := "auth." + kind
	return r.Audit.Record(ctx, tx, audit.Entry{Action: target + "." + action, TargetType: target, TargetID: id, Changes: []audit.Change{{Field: "status", Old: before, New: after}}})
}

func (r Invitations) allowed(ctx context.Context) ([]value.ID, error) {
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) || r.Roles == nil {
		return nil, tenancy.ErrForbidden
	}
	return r.Roles.AccountsInUnits(ctx, []value.ID{s.Unit})
}

func (r Invitations) target(ctx context.Context, id value.ID, write bool) error {
	s, ok := tenancy.From(ctx)
	if !ok || write && !s.Write {
		return tenancy.ErrForbidden
	}
	if write && s.Subject == id.String() {
		return application.ErrSelf
	}
	ids, err := r.allowed(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(ids, id) {
		return application.ErrMissing
	}
	return nil
}

func accountScope(ctx context.Context, tx pgx.Tx, ids []value.ID) error {
	raw := make([]string, len(ids))
	for n, id := range ids {
		raw[n] = id.String()
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.account_ids',$1,true)", strings.Join(raw, ",")); err != nil {
		return fmt.Errorf("account scope: %w", err)
	}
	return nil
}

const fields = `SELECT id,kind,status,staff_id,foundation_id,created_at,version,deactivated_at,clerk_user_id FROM account `

type linked struct {
	application.Account
	user string
}

func scanAccount(row pgx.Row) (linked, error) {
	var a linked
	err := row.Scan(&a.ID, &a.Kind, &a.Status, &a.StaffID, &a.FoundationID, &a.CreatedAt, &a.Version, &a.DeactivatedAt, &a.user)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, application.ErrMissing
	}
	if err != nil {
		return a, fmt.Errorf("read account: %w", err)
	}
	return a, nil
}

func readAccount(ctx context.Context, tx pgx.Tx, id value.ID, lock bool) (linked, error) {
	if err := accountScope(ctx, tx, []value.ID{id}); err != nil {
		return linked{}, err
	}
	q := fields + "WHERE id=$1 AND kind='staff'"
	if lock {
		q += " FOR UPDATE"
	}
	return scanAccount(tx.QueryRow(ctx, q, id))
}

func (r Invitations) withMFA(ctx context.Context, a linked) (application.Account, error) {
	enrolled, err := r.Identity.HasSecondFactor(ctx, a.user)
	if err != nil {
		return application.Account{}, application.ErrIdentityUnavailable
	}
	a.MFAEnrolled = &enrolled
	return a.Account, nil
}

func (r Invitations) Get(ctx context.Context, id value.ID) (application.Account, error) {
	if err := r.target(ctx, id, false); err != nil {
		return application.Account{}, err
	}
	var a linked
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = readAccount(ctx, tx, id, false)
		return err
	})
	if err != nil {
		return application.Account{}, err
	}
	return r.withMFA(ctx, a)
}

func cursor(p application.Page) (*value.ID, error) {
	if p.Limit < 1 || p.Limit > 200 {
		return nil, application.ErrCursor
	}
	if p.Cursor == "" {
		return nil, nil
	}
	id, err := value.ParseID(p.Cursor)
	if err != nil {
		return nil, application.ErrCursor
	}
	return &id, nil
}

func (r Invitations) Accounts(ctx context.Context, p application.Page) ([]application.Account, *string, error) {
	after, err := cursor(p)
	if err != nil {
		return nil, nil, err
	}
	ids, err := r.allowed(ctx)
	if err != nil {
		return nil, nil, err
	}
	var list []linked
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		if err := accountScope(ctx, tx, ids); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, fields+`WHERE kind='staff' AND ($1='' OR status=$1)
 AND ($2::uuid IS NULL OR (created_at,id)>(SELECT created_at,id FROM account WHERE id=$2))
 ORDER BY created_at,id LIMIT $3`, p.Status, after, p.Limit+1)
		if err != nil {
			return fmt.Errorf("list accounts: %w", err)
		}
		list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (linked, error) { return scanAccount(row) })
		if err != nil {
			return fmt.Errorf("collect accounts: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	var next *string
	if len(list) > int(p.Limit) {
		list = list[:p.Limit]
		s := list[len(list)-1].ID.String()
		next = &s
	}
	out := make([]application.Account, len(list))
	for j, a := range list {
		out[j], err = r.withMFA(ctx, a)
		if err != nil {
			return nil, nil, err
		}
	}
	return out, next, nil
}

func (r Invitations) Change(ctx context.Context, id value.ID, active bool) (application.Account, error) {
	var a linked
	if err := r.target(ctx, id, true); err != nil {
		return a.Account, err
	}
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		if !active {
			if err := protectOperator(ctx, tx, id, value.Today(r.Clock)); err != nil {
				return err
			}
		}
		// A retry takes the queue lock before the account lock.
		var busy bool
		err := tx.QueryRow(ctx, "SELECT coalesce(leased_until>clock_timestamp(),false) FROM provider_retry WHERE id=$1 FOR UPDATE", id).Scan(&busy)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("lock pending identity change: %w", err)
		}
		if busy {
			return application.ErrIdentityUnavailable
		}
		a, err = readAccount(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if active {
			if a.Status == "active" {
				return application.ErrAlreadyActive
			}
			return r.requestUnban(ctx, tx, a)
		}
		if a.Status == "deactivated" {
			return application.ErrAlreadyInactive
		}
		if err := queue(ctx, tx, id, "ban", a.user); err != nil {
			return err
		}
		return r.transition(ctx, tx, &a.Account, false)
	})
	if err == nil {
		err = r.retry(ctx, id)
		if err == nil && active {
			err = r.scoped(ctx, func(tx pgx.Tx) error {
				var e error
				a, e = readAccount(ctx, tx, id, false)
				return e
			})
		}
	}
	return a.Account, err
}

func protectOperator(ctx context.Context, tx pgx.Tx, id value.ID, on value.Date) error {
	ids, err := access.LockOperators(ctx, tx, on)
	if err != nil || !slices.Contains(ids, id) {
		return err
	}
	if err := accountScope(ctx, tx, ids); err != nil {
		return err
	}
	var peer bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM account WHERE id=ANY(auth.scoped_accounts()) AND id<>$1 AND status='active')`, id).Scan(&peer); err != nil {
		return fmt.Errorf("check active operators: %w", err)
	}
	if !peer {
		return application.ErrLast
	}
	return nil
}

func (r Invitations) transition(ctx context.Context, tx pgx.Tx, a *application.Account, active bool) error {
	s, _ := tenancy.From(ctx)
	now := r.Clock.Now()
	previous, action := a.Status, "deactivate"
	a.Status, a.DeactivatedAt = "deactivated", &now
	if active {
		action, a.Status, a.DeactivatedAt = "reactivate", "active", nil
	}
	err := tx.QueryRow(ctx, `UPDATE account SET status=$2,deactivated_at=$3,updated_at=$4,version=version+1 WHERE id=$1 RETURNING version`, a.ID, a.Status, a.DeactivatedAt, now).Scan(&a.Version)
	if err != nil {
		return fmt.Errorf("change account: %w", err)
	}
	if err := r.record(ctx, tx, "account", action, a.ID, previous, a.Status); err != nil {
		return err
	}
	return publishStatus(ctx, tx, s.Unit, a.ID, now, active)
}

func publishStatus(ctx context.Context, tx pgx.Tx, unit, id value.ID, now time.Time, active bool) error {
	if active {
		e, err := event.New(domain.AccountReactivated, unit, now, domain.AccountReactivatedV1{AccountID: id, UnitID: unit, ReactivatedAt: now})
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, "auth", e)
	}
	e, err := event.New(domain.AccountDeactivated, unit, now, domain.AccountDeactivatedV1{AccountID: id, UnitID: unit, DeactivatedAt: now})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "auth", e)
}
