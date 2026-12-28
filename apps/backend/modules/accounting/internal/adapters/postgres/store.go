// Package postgres keeps the books under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

// Numbers gives the next number of a school's series in the caller's transaction.
type Numbers interface {
	NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
}

type Store struct {
	Pool    *pgxpool.Pool
	Audit   Trail
	Numbers Numbers
	// Series numbers the entries.
	Series string
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) within(ctx context.Context, write bool, fn func(session) error) error {
	if write && (s.Audit == nil || s.Numbers == nil) {
		return d.ErrUnavailable
	}
	return refused(db.InTenantTx(ctx, s.Pool, "accounting transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) }))
}

func (s Store) Setup(ctx context.Context, write bool, fn func(a.Setup) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Journal(ctx context.Context, write bool, fn func(a.Journal) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Budgets(ctx context.Context, write bool, fn func(a.Budgets) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Transfers(ctx context.Context, write bool, fn func(a.Transfers) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Contributions(ctx context.Context, write bool, fn func(a.Contributions) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

// refused names the rule behind a constraint that two people met at the same moment.
func refused(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.ConstraintName {
		case "account_code":
			return d.ErrCodeTaken
		case "fund_name":
			return d.ErrNameTaken
		case "entry_reverses":
			return d.ErrReversed
		}
	}
	return err
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit accounting", err)
	}
	return db.Doing("audit accounting", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

func (s session) Number(ctx context.Context, on value.Date) (string, error) {
	number, err := s.Numbers.NextNumber(ctx, s.tx.Tx, s.Series, on)
	if err != nil {
		return "", fmt.Errorf("number %s: %w", s.Series, err)
	}
	return number, nil
}

// hold makes other transactions that ask for the same name wait until this one ends.
func (s session) hold(ctx context.Context, name string) error {
	_, err := s.tx.Run(ctx, "wait for another request", `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, name)
	return err
}

// first returns the one row of a query, or missing.
func first[T any](rows []T, err, missing error) (T, error) {
	var none T
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, missing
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
