// Package postgres keeps keys, calls, webhooks and their deliveries.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "integration transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit integration", err)
	}
	return db.Doing("audit integration", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

// only returns the one row of a query, or ErrNotFound.
func only[T any](rows []T, err error) (T, error) {
	var none T
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, d.ErrNotFound
	}
	return rows[0], nil
}

// earlier returns the row a submission made before when an insert touched none.
func earlier[T any](inserted int64, err error, find func() (T, error)) (*T, error) {
	if err != nil || inserted == 1 {
		return nil, err
	}
	before, err := find()
	if errors.Is(err, d.ErrNotFound) {
		return nil, d.ErrKeyReused
	}
	return &before, err
}
