package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// Child asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) Child(ctx context.Context) (r a.Records, goal *d.Goal, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's memorisation", func(tx db.TenantTx) error {
		if r.Books, err = db.List(ctx, tx, "read books", `SELECT id,name,pages,archived FROM tahfizh.family_books()`, nil, pgx.RowToStructByPos[d.Book]); err != nil {
			return err
		}
		if r.Deposits, err = db.List(ctx, tx, "read deposits", `SELECT id,heard_on,kind,fluency,first_verse,last_verse,book_id,first_page,last_page,note,recorded_at FROM tahfizh.family_deposits()`, nil,
			func(row pgx.CollectableRow) (d.Deposit, error) {
				var r d.Deposit
				var t text
				err := row.Scan(&r.ID, &r.On, &r.Kind, &r.Fluency, &t.First, &t.Last, &t.Book, &t.FirstPage, &t.LastPage, &r.Note, &r.RecordedAt)
				return t.of(r), db.Doing("scan deposit", err)
			}); err != nil {
			return err
		}
		if r.Exams, err = db.List(ctx, tx, "read exams", `SELECT id,held_on,book_id,coalesce(first_juz,0),coalesce(last_juz,0),mark,passed,note,recorded_at FROM tahfizh.family_exams()`, nil,
			func(row pgx.CollectableRow) (d.Exam, error) {
				var e d.Exam
				return e, db.Doing("scan exam", row.Scan(&e.ID, &e.On, &e.Book, &e.FirstJuz, &e.LastJuz, &e.Mark, &e.Passed, &e.Note, &e.RecordedAt))
			}); err != nil {
			return err
		}
		ids, err := db.List(ctx, tx, "read valid papers", `SELECT exam_id FROM tahfizh.family_syahadah()`, nil, pgx.RowTo[value.ID])
		if err != nil {
			return err
		}
		r.Certified = make(map[value.ID]bool, len(ids))
		for _, id := range ids {
			r.Certified[id] = true
		}
		goals, err := db.List(ctx, tx, "read goal", `SELECT `+goalColumns+` FROM tahfizh.family_goal()`, nil, pgx.RowToStructByPos[goalRow])
		if len(goals) > 0 {
			goal = new(goals[0].goal())
		}
		return err
	})
	return r, goal, err
}
