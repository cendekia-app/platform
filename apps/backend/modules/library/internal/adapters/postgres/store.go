// Package postgres keeps the library under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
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
	return db.InTenantTx(ctx, s.Pool, "library transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s Store) Catalogue(ctx context.Context, write bool, fn func(a.Catalogue) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Lending(ctx context.Context, write bool, fn func(a.Lending) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

// one reads a row that may be absent.
func one(doing string, err, absent error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return absent
	}
	return db.Doing(doing, err)
}

// saved turns a write that found no row at the version before into a conflict.
func saved(n int64, err error, version int32) error {
	if err == nil && n == 0 {
		return &d.VersionError{Current: version}
	}
	return err
}

// unless names the reason when a write broke one unique rule.
func unless(err error, constraint string, reason error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint {
		return reason
	}
	return err
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit library", err)
	}
	return db.Doing("audit library", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}
