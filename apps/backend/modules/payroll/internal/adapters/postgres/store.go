// Package postgres keeps pay setup, runs and slips under the caller's tenant scope.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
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
	Store
	tx db.TenantTx
}

func (s Store) within(ctx context.Context, write bool, fn func(session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "payroll transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s Store) Terms(ctx context.Context, write bool, fn func(a.Terms) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Runs(ctx context.Context, write bool, fn func(a.Runs) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

// Hold makes other writes about the unit's runs wait until the transaction ends.
func (s session) Hold(ctx context.Context) error {
	_, err := s.tx.Run(ctx, "lock runs", `SELECT pg_advisory_xact_lock(hashtextextended('payroll.run:'||tenancy.current_unit()::text,0))`)
	return err
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

func optionalDay(day value.Date) *value.Date {
	if day.IsZero() {
		return nil
	}
	return &day
}

// only expects one row.
func only[T any](rows []T, err error) (T, error) {
	if err == nil && len(rows) == 0 {
		err = d.ErrNotFound
	}
	if err != nil {
		return *new(T), err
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

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit payroll", err)
	}
	return db.Doing("audit payroll", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}
