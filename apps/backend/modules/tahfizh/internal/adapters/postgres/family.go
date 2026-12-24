package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// Child asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) Child(ctx context.Context) (rows []d.Deposit, tests []d.Exam, goal *a.Goal, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's memorisation", func(tx db.TenantTx) error {
		if rows, err = db.List(ctx, tx, "read deposits", `SELECT id,heard_on,kind,fluency,first_verse,last_verse,note,recorded_at FROM tahfizh.family_deposits()`, nil,
			func(row pgx.CollectableRow) (d.Deposit, error) {
				var r d.Deposit
				return r, db.Doing("scan deposit", row.Scan(&r.ID, &r.On, &r.Kind, &r.Fluency, &r.First, &r.Range.Last, &r.Note, &r.RecordedAt))
			}); err != nil {
			return err
		}
		if tests, err = db.List(ctx, tx, "read exams", `SELECT id,held_on,first_juz,last_juz,mark,passed,note FROM tahfizh.family_exams()`, nil,
			func(row pgx.CollectableRow) (d.Exam, error) {
				var e d.Exam
				return e, db.Doing("scan exam", row.Scan(&e.ID, &e.On, &e.FirstJuz, &e.LastJuz, &e.Mark, &e.Passed, &e.Note))
			}); err != nil {
			return err
		}
		goals, err := db.List(ctx, tx, "read goal", `SELECT juz,due_on FROM tahfizh.family_goal()`, nil, pgx.RowToStructByPos[a.Goal])
		if len(goals) > 0 {
			goal = &goals[0]
		}
		return err
	})
	return rows, tests, goal, err
}
