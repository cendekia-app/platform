// Package postgres keeps circles, deposits, exams and goals under the scope of the request.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
}

type Store struct {
	Numbers interface {
		NextNumber(context.Context, pgx.Tx, string, value.Date) (string, error)
	}
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx db.TenantTx
}

// Within runs fn as the unit's staff or as a guardian; the scope of ctx decides which rows exist for it.
func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "tahfizh transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit tahfizh", err)
	}
	for _, field := range c.Redacted {
		changes = append(changes, audit.Change{Field: field, Secret: true})
	}
	return db.Doing("audit tahfizh", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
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
