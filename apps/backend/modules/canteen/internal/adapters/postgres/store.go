// Package postgres keeps pocket money, its ledger and the stalls under the scope of the request.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Book  *ledger.Book
	Audit Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "canteen transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

// Moving lets one request at a time move money in a unit.
// shortcut: a school sells a few times a second at most; lock by pupil when one unit needs more than that.
func (s Store) Moving(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "move pocket money", func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "limit the wait", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
			return err
		}
		if _, err := tx.Run(ctx, "wait for other writers", `SELECT pg_advisory_xact_lock(hashtextextended('canteen.money:'||tenancy.current_unit()::text,0))`); err != nil {
			if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "55P03" {
				return d.ErrBusy
			}
			return err
		}
		return fn(session{s, tx})
	})
}

func (s session) Record(ctx context.Context, c a.Change) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit canteen", err)
	}
	return db.Doing("audit canteen", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

// one returns the only row, or ErrNotFound.
func one[T any](rows []T, err error) (T, error) {
	var none T
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, d.ErrNotFound
	}
	return rows[0], nil
}

// broke reports whether err is a violation of a constraint.
func broke(err error, constraint string) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pg.ConstraintName == constraint
}
