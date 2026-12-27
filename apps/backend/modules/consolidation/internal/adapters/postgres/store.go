// Package postgres keeps what the office of a foundation and its schools write to each other. Row-level security decides which side
// the caller is on.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	trail Trail
	tx    db.TenantTx
}

func (s Store) within(ctx context.Context, write bool, fn func(session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "governance transaction", func(tx db.TenantTx) error { return fn(session{s.Audit, tx}) }) //nolint:wrapcheck // InTenantTx names the transaction.
}

func (s Store) Profiles(ctx context.Context, write bool, fn func(a.Profiles) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Policies(ctx context.Context, write bool, fn func(a.Policies) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Audits(ctx context.Context, write bool, fn func(a.Audits) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit governance", err)
	}
	return db.Doing("audit governance", s.trail.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

// one returns the only row of a query.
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

// saved turns a write that found no row at the version before into a conflict.
func saved(n int64, err error, version int32) error {
	if err == nil && n == 0 {
		return &d.VersionError{Current: version}
	}
	return err
}

// added returns the ID that holds the key: the new one, or the one of an earlier request.
func (s session) added(ctx context.Context, n int64, err error, id value.ID, earlier, key string) (value.ID, bool, error) {
	if err != nil || n > 0 {
		return id, err == nil, err
	}
	err = s.tx.QueryRow(ctx, earlier, key).Scan(&id)
	return id, false, db.Doing("find what the key added", err)
}
