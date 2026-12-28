// Package postgres keeps letters and graduations under the caller's tenant scope.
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
	a "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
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
	Series  map[a.Series]string
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) within(ctx context.Context, write bool, fn func(session) error) error {
	if write && (s.Audit == nil || s.Numbers == nil) {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "administration transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s Store) Letters(ctx context.Context, write bool, fn func(a.Letters) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Incoming(ctx context.Context, write bool, fn func(a.IncomingLetters) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Graduations(ctx context.Context, write bool, fn func(a.Graduations) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit administration", err)
	}
	return db.Doing("audit administration", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

func (s session) Number(ctx context.Context, series a.Series, on value.Date) (string, error) {
	number, err := s.Numbers.NextNumber(ctx, s.tx.Tx, s.Series[series], on)
	if err != nil {
		return "", fmt.Errorf("number %s: %w", series, err)
	}
	return number, nil
}

const (
	nobody = "'00000000-0000-0000-0000-000000000000'"
	page   = ` AND ($1::uuid=` + nobody + ` OR id<$1)`
	// matches finds $2 as typed in any of the texts that follow.
	matches = ` AND ($2='' OR position(lower($2) IN lower(concat_ws(' ',`
)

// first returns the one row of a query, or ErrNotFound.
func first[T any](rows []T, err error) (T, error) {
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

// yearTaken tells whether a write met another graduation of the same school year.
func yearTaken(err error) error {
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.ConstraintName == "graduation_year" {
		return d.ErrYearTaken
	}
	return err
}

// The first request must finish before a retry looks for its response or takes a number.
func (s session) holdCreation(ctx context.Context, by value.ID, operation, key string) error {
	_, err := s.tx.Run(ctx, "hold school office request", `SELECT pg_advisory_xact_lock(hashtextextended(
  tenancy.current_unit()::text || ':office:' || $1::uuid::text || ':' || $2 || ':' || $3,0))`, by, operation, key)
	return err
}
