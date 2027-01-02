package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

const (
	deposits = `SELECT id,student_id,halaqah_id,staff_id,heard_on,kind,fluency,note,first_verse,last_verse,book_id,first_page,last_page,recorded_at,voided_at IS NOT NULL,coalesce(void_reason,'')
 FROM tahfizh.deposit WHERE unit_id=tenancy.current_unit()`
	exams = `SELECT id,student_id,halaqah_id,staff_id,held_on,book_id,coalesce(first_juz,0),coalesce(last_juz,0),mark,passed,note,recorded_at,voided_at IS NOT NULL,coalesce(void_reason,'')
 FROM tahfizh.exam WHERE unit_id=tenancy.current_unit()`
)

func scanDeposit(row pgx.CollectableRow) (d.Deposit, error) {
	var r d.Deposit
	var t text
	err := row.Scan(&r.ID, &r.Student, &r.Halaqah, &r.Staff, &r.On, &r.Kind, &r.Fluency, &r.Note, &t.First, &t.Last, &t.Book, &t.FirstPage, &t.LastPage, &r.RecordedAt, &r.Voided, &r.VoidReason)
	return t.of(r), db.Doing("scan deposit", err)
}

// text is what a deposit is about: the columns of its verses or those of its pages are empty.
type text struct {
	First, Last         *int32
	Book                *value.ID
	FirstPage, LastPage *int32
}

func textOf(r d.Deposit) text {
	if p := r.Pages; p != nil {
		return text{Book: &p.Book, FirstPage: &p.First, LastPage: &p.Last}
	}
	return text{First: &r.First, Last: &r.Last}
}

func (t text) of(r d.Deposit) d.Deposit {
	switch {
	case t.Book != nil && t.FirstPage != nil && t.LastPage != nil:
		r.Pages = &d.Pages{Book: *t.Book, First: *t.FirstPage, Last: *t.LastPage}
	case t.First != nil && t.Last != nil:
		r.Range = d.Range{First: *t.First, Last: *t.Last}
	}
	return r
}

func (s session) Deposits(ctx context.Context, students []value.ID) ([]d.Deposit, error) {
	return db.List(ctx, s.tx, "read deposits", deposits+` AND student_id=ANY($1::uuid[]) ORDER BY heard_on DESC,recorded_at DESC,id DESC`, []any{students}, scanDeposit)
}

func (s session) Deposit(ctx context.Context, id value.ID) (d.Deposit, error) {
	return one(db.List(ctx, s.tx, "read deposit", deposits+` AND id=$1`, []any{id}, scanDeposit))
}

func (s session) DepositByKey(ctx context.Context, student value.ID, key string) (d.Deposit, error) {
	return one(db.List(ctx, s.tx, "read deposit of a key", deposits+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, scanDeposit))
}

func (s session) AddDeposit(ctx context.Context, r d.Deposit, by value.ID, key string) (bool, error) {
	t := textOf(r)
	n, err := s.tx.Run(ctx, "add deposit", `INSERT INTO tahfizh.deposit(id,student_id,halaqah_id,staff_id,heard_on,kind,fluency,first_verse,last_verse,book_id,first_page,last_page,note,submission_key,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) ON CONFLICT (unit_id,student_id,submission_key) DO NOTHING`,
		r.ID, r.Student, r.Halaqah, r.Staff, r.On, r.Kind, r.Fluency, t.First, t.Last, t.Book, t.FirstPage, t.LastPage, r.Note, key, by, r.RecordedAt)
	return n > 0, err
}

func (s session) VoidDeposit(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "void deposit", `UPDATE tahfizh.deposit SET voided_at=$2,voided_by=$3,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, at, by, reason)
	return voided(n, err)
}

func voided(n int64, err error) error {
	if err == nil && n == 0 {
		return d.ErrVoided
	}
	return err
}

func (s session) Exams(ctx context.Context, students []value.ID) ([]d.Exam, error) {
	return db.List(ctx, s.tx, "read exams", exams+` AND student_id=ANY($1::uuid[]) ORDER BY held_on DESC,recorded_at DESC,id DESC`, []any{students}, pgx.RowToStructByPos[d.Exam])
}

func (s session) Exam(ctx context.Context, id value.ID) (d.Exam, error) {
	return one(db.List(ctx, s.tx, "read exam", exams+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Exam]))
}

func (s session) ExamByKey(ctx context.Context, student value.ID, key string) (d.Exam, error) {
	return one(db.List(ctx, s.tx, "read exam of a key", exams+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, pgx.RowToStructByPos[d.Exam]))
}

func (s session) AddExam(ctx context.Context, e d.Exam, by value.ID, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add exam", `INSERT INTO tahfizh.exam(id,student_id,halaqah_id,staff_id,held_on,book_id,first_juz,last_juz,mark,passed,note,submission_key,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,nullif($7::int,0),nullif($8::int,0),$9,$10,$11,$12,$13,$14) ON CONFLICT (unit_id,student_id,submission_key) DO NOTHING`,
		e.ID, e.Student, e.Halaqah, e.Staff, e.On, e.Book, e.FirstJuz, e.LastJuz, e.Mark, e.Passed, e.Note, key, by, e.RecordedAt)
	return n > 0, err
}

func (s session) VoidExam(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	if _, err := s.LockExam(ctx, id); err != nil {
		return err
	}
	last, err := s.Latest(ctx, id)
	if err != nil {
		return err
	}
	if last.Number != "" && last.Reason == "" {
		return a.ErrActive
	}
	n, err := s.tx.Run(ctx, "void exam", `UPDATE tahfizh.exam SET voided_at=$2,voided_by=$3,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, at, by, reason)
	return voided(n, err)
}

const goalColumns = `first_verse,last_verse,book_id,page,due_on`

// goalRow is a goal as the table and the family's function return it.
type goalRow struct {
	First, Last *int32
	Book        *value.ID
	Page        *int32
	By          value.Date
}

func (r goalRow) goal() d.Goal {
	g := d.Goal{By: r.By}
	if r.First != nil && r.Last != nil {
		g.Learn = &d.Range{First: *r.First, Last: *r.Last}
	}
	if r.Book != nil && r.Page != nil {
		g.Read = &d.Bookmark{Book: *r.Book, Page: *r.Page}
	}
	return g
}

func (s session) Goals(ctx context.Context, students []value.ID) (map[value.ID]d.Goal, error) {
	type row struct {
		Student value.ID
		goalRow
	}
	rows, err := db.List(ctx, s.tx, "read goals", `SELECT student_id,`+goalColumns+` FROM tahfizh.goal WHERE unit_id=tenancy.current_unit() AND student_id=ANY($1::uuid[])`, []any{students}, pgx.RowToStructByPos[row])
	out := make(map[value.ID]d.Goal, len(rows))
	for _, r := range rows {
		out[r.Student] = r.goal()
	}
	return out, err
}

func (s session) SaveGoals(ctx context.Context, students []value.ID, g *d.Goal, by value.ID, at time.Time) error {
	if g == nil {
		_, err := s.tx.Run(ctx, "remove goals", `DELETE FROM tahfizh.goal WHERE unit_id=tenancy.current_unit() AND student_id=ANY($1::uuid[])`, students)
		return err
	}
	r := goalRow{By: g.By}
	if g.Learn != nil {
		r.First, r.Last = &g.Learn.First, &g.Learn.Last
	}
	if g.Read != nil {
		r.Book, r.Page = &g.Read.Book, &g.Read.Page
	}
	_, err := s.tx.Run(ctx, "save goals", `INSERT INTO tahfizh.goal(student_id,`+goalColumns+`,set_by,set_at) SELECT x,$2,$3,$4,$5,$6,$7,$8 FROM unnest($1::uuid[]) x
 ON CONFLICT (unit_id,student_id) DO UPDATE SET first_verse=excluded.first_verse,last_verse=excluded.last_verse,book_id=excluded.book_id,page=excluded.page,
 due_on=excluded.due_on,set_by=excluded.set_by,set_at=excluded.set_at`, students, r.First, r.Last, r.Book, r.Page, r.By, by, at)
	return err
}

func (s session) Books(ctx context.Context) ([]d.Book, error) {
	return db.List(ctx, s.tx, "read books", `SELECT id,name,pages,archived FROM tahfizh.book WHERE unit_id=tenancy.current_unit() ORDER BY place,id`, nil, pgx.RowToStructByPos[d.Book])
}

func (s session) SaveBooks(ctx context.Context, books []d.Book) error {
	ids, names, pages := make([]value.ID, len(books)), make([]string, len(books)), make([]int32, len(books))
	for i, b := range books {
		ids[i], names[i], pages[i] = b.ID, b.Name, b.Pages
	}
	if _, err := s.tx.Run(ctx, "archive books", `UPDATE tahfizh.book SET archived=true WHERE unit_id=tenancy.current_unit() AND NOT archived AND NOT id=ANY($1::uuid[])`, ids); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "save books", `INSERT INTO tahfizh.book(id,name,pages,place) SELECT * FROM unnest($1::uuid[],$2::text[],$3::int[]) WITH ORDINALITY
 ON CONFLICT (id) DO UPDATE SET name=excluded.name,pages=excluded.pages,place=excluded.place`, ids, names, pages)
	return err
}
