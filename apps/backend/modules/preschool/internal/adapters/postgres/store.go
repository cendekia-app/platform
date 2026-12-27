// Package postgres keeps gate records, permits, class days and observations under the scope of the request.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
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

// Within runs fn as the unit's staff or as a guardian; the scope of ctx decides which rows exist for it.
func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "preschool transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit preschool", err)
	}
	return db.Doing("audit preschool", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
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

// scopedUnit is the unit of a staff request or of a guardian's.
const scopedUnit = "coalesce(tenancy.current_unit(),tenancy.family_unit())"

func (s session) HoldChild(ctx context.Context, student value.ID) error {
	_, err := s.tx.Run(ctx, "hold child", "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "preschool.child:"+student.String())
	return err
}
