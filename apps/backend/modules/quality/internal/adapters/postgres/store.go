// Package postgres keeps evaluations and grants under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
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
	return refused(db.InTenantTx(ctx, s.Pool, "quality transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) }))
}

func (s Store) Evaluations(ctx context.Context, write bool, fn func(a.Evaluations) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Grants(ctx context.Context, write bool, fn func(a.Grants) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

// refused names the rule behind a constraint.
func refused(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.ConstraintName {
		case "grant_plan_once":
			return d.ErrGrantExists
		case "grant_record_key":
			return d.ErrKeyReused
		case "grant_record_reverses":
			return d.ErrReversed
		case "grant_item_improvement":
			return &d.FieldError{Field: "body.items", Message: "Perbaikan yang dipilih tidak ditemukan"}
		}
	}
	return err
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit quality", err)
	}
	return db.Doing("audit quality", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

// once inserts a row unless its key was used, and returns the row the key belongs to.
func (s session) once(ctx context.Context, what, insert, find, key string, id value.ID, args ...any) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, what, insert, append([]any{id, key}, args...)...)
	if err != nil || n == 1 {
		return id, n == 1, err
	}
	err = s.tx.QueryRow(ctx, find, key).Scan(&id)
	return id, false, db.Doing(what, err)
}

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
