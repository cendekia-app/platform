// Package postgres keeps learning plans under the scope of the request.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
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
	return db.InTenantTx(ctx, s.Pool, "inclusive transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

// AsTeacher tells the database which support teacher acts in this transaction. The policies of the plan tables look the
// person up again, so a wrong name opens nothing.
func (s Store) AsTeacher(ctx context.Context, staff value.ID, fn func(a.PlanSession) error) error {
	return db.InTenantTx(ctx, s.Pool, "learning plan transaction", func(tx db.TenantTx) error {
		n, err := tx.Run(ctx, "open learning plans", `SELECT set_config('inclusive.teacher',staff_id::text,true) FROM inclusive.support_teacher
 WHERE unit_id=tenancy.current_unit() AND staff_id=$1 AND until IS NULL`, staff)
		if err == nil && n == 0 {
			err = d.ErrTeachersOnly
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
		return db.Doing("audit inclusive", err)
	}
	return db.Doing("audit inclusive", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

func (s session) Teachers(ctx context.Context) ([]value.ID, error) {
	return db.List(ctx, s.tx, "read support teachers", `SELECT staff_id FROM inclusive.support_teacher WHERE unit_id=tenancy.current_unit() AND until IS NULL ORDER BY since,staff_id`, nil, pgx.RowTo[value.ID])
}

func (s session) SetTeachers(ctx context.Context, staff []value.ID, by value.ID, at time.Time) error {
	if _, err := s.tx.Run(ctx, "end support teachers", `UPDATE inclusive.support_teacher SET until=$2,until_by=$3 WHERE unit_id=tenancy.current_unit() AND until IS NULL AND NOT staff_id=ANY($1::uuid[])`, staff, at, by); err != nil {
		return err
	}
	for _, id := range staff {
		if _, err := s.tx.Run(ctx, "name support teacher", `INSERT INTO inclusive.support_teacher(id,staff_id,since,since_by) VALUES($1,$2,$3,$4)
 ON CONFLICT (unit_id,staff_id) WHERE until IS NULL DO NOTHING`, value.NewID(), id, at, by); err != nil {
			return err
		}
	}
	return nil
}

func (s session) Accommodations(ctx context.Context, students []value.ID, on value.Date) ([]a.Help, error) {
	return db.List(ctx, s.tx, "read accommodations", `SELECT student_id,accommodations,review_on FROM inclusive.accommodations($1,$2)`, []any{students, on}, pgx.RowToStructByPos[a.Help])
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
