// Package postgres keeps dormitories, leaves and health records under the scope of the request.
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
	a "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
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

// Within runs fn as staff of the unit.
func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "boarding transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

// WithinFamily runs fn as the guardian of the request; the database shows it only the child's leaves.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	return db.InTenantTx(ctx, s.Pool, "family boarding transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

// AsKeeper tells the database who keeps the health post in this transaction. The policies of the health tables look the
// person up again, so a wrong name opens nothing.
func (s Store) AsKeeper(ctx context.Context, staff value.ID, fn func(a.HealthSession) error) error {
	return db.InTenantTx(ctx, s.Pool, "health post transaction", func(tx db.TenantTx) error {
		n, err := tx.Run(ctx, "open health post", `SELECT set_config('boarding.keeper',staff_id::text,true) FROM boarding.health_keeper
 WHERE unit_id=tenancy.current_unit() AND staff_id=$1 AND until IS NULL`, staff)
		if err == nil && n == 0 {
			err = d.ErrKeepersOnly
		}
		if err != nil {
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
		return db.Doing("audit boarding", err)
	}
	return db.Doing("audit boarding", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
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

// broke reports whether err is a violation of one of these constraints.
func broke(err error, constraints ...string) bool {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return false
	}
	for _, c := range constraints {
		if pg.ConstraintName == c {
			return true
		}
	}
	return false
}

// scopedUnit is the unit of a staff request or of a guardian's.
const scopedUnit = "coalesce(tenancy.current_unit(),tenancy.family_unit())"
