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
	deposits = `SELECT id,student_id,halaqah_id,staff_id,heard_on,kind,fluency,note,first_verse,last_verse,recorded_at,voided_at IS NOT NULL,coalesce(void_reason,'')
 FROM tahfizh.deposit WHERE unit_id=tenancy.current_unit()`
	exams = `SELECT id,student_id,halaqah_id,staff_id,held_on,first_juz,last_juz,mark,passed,note,recorded_at,voided_at IS NOT NULL,coalesce(void_reason,'')
 FROM tahfizh.juz_exam WHERE unit_id=tenancy.current_unit()`
)

func scanDeposit(row pgx.CollectableRow) (d.Deposit, error) {
	var r d.Deposit
	err := row.Scan(&r.ID, &r.Student, &r.Halaqah, &r.Staff, &r.On, &r.Kind, &r.Fluency, &r.Note, &r.First, &r.Range.Last, &r.RecordedAt, &r.Voided, &r.VoidReason)
	return r, db.Doing("scan deposit", err)
}

func (s session) Deposits(ctx context.Context, students []value.ID) ([]d.Deposit, error) {
	return db.List(ctx, s.tx, "read deposits", deposits+` AND student_id=ANY($1::uuid[]) ORDER BY heard_on DESC,recorded_at DESC,id`, []any{students}, scanDeposit)
}

func (s session) Deposit(ctx context.Context, id value.ID) (d.Deposit, error) {
	return one(db.List(ctx, s.tx, "read deposit", deposits+` AND id=$1`, []any{id}, scanDeposit))
}

func (s session) DepositByKey(ctx context.Context, student value.ID, key string) (d.Deposit, error) {
	return one(db.List(ctx, s.tx, "read deposit of a key", deposits+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, scanDeposit))
}

func (s session) AddDeposit(ctx context.Context, r d.Deposit, by value.ID, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add deposit", `INSERT INTO tahfizh.deposit(id,student_id,halaqah_id,staff_id,heard_on,kind,fluency,first_verse,last_verse,note,submission_key,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (unit_id,student_id,submission_key) DO NOTHING`,
		r.ID, r.Student, r.Halaqah, r.Staff, r.On, r.Kind, r.Fluency, r.First, r.Range.Last, r.Note, key, by, r.RecordedAt)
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

func (s session) Exams(ctx context.Context, student value.ID) ([]d.Exam, error) {
	return db.List(ctx, s.tx, "read exams", exams+` AND student_id=$1 ORDER BY held_on DESC,recorded_at DESC,id LIMIT 200`, []any{student}, pgx.RowToStructByPos[d.Exam])
}

func (s session) Exam(ctx context.Context, id value.ID) (d.Exam, error) {
	return one(db.List(ctx, s.tx, "read exam", exams+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Exam]))
}

func (s session) ExamByKey(ctx context.Context, student value.ID, key string) (d.Exam, error) {
	return one(db.List(ctx, s.tx, "read exam of a key", exams+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, pgx.RowToStructByPos[d.Exam]))
}

func (s session) AddExam(ctx context.Context, e d.Exam, by value.ID, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add exam", `INSERT INTO tahfizh.juz_exam(id,student_id,halaqah_id,staff_id,held_on,first_juz,last_juz,mark,passed,note,submission_key,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (unit_id,student_id,submission_key) DO NOTHING`,
		e.ID, e.Student, e.Halaqah, e.Staff, e.On, e.FirstJuz, e.LastJuz, e.Mark, e.Passed, e.Note, key, by, e.RecordedAt)
	return n > 0, err
}

func (s session) VoidExam(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "void exam", `UPDATE tahfizh.juz_exam SET voided_at=$2,voided_by=$3,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, at, by, reason)
	return voided(n, err)
}

func (s session) Goals(ctx context.Context, students []value.ID) (map[value.ID]a.Goal, error) {
	type row struct {
		Student value.ID
		a.Goal
	}
	rows, err := db.List(ctx, s.tx, "read goals", `SELECT student_id,juz,due_on FROM tahfizh.goal WHERE unit_id=tenancy.current_unit() AND student_id=ANY($1::uuid[])`, []any{students}, pgx.RowToStructByPos[row])
	out := make(map[value.ID]a.Goal, len(rows))
	for _, r := range rows {
		out[r.Student] = r.Goal
	}
	return out, err
}

func (s session) SaveGoal(ctx context.Context, student value.ID, g *a.Goal, by value.ID, at time.Time) error {
	if g == nil {
		_, err := s.tx.Run(ctx, "remove goal", `DELETE FROM tahfizh.goal WHERE unit_id=tenancy.current_unit() AND student_id=$1`, student)
		return err
	}
	_, err := s.tx.Run(ctx, "save goal", `INSERT INTO tahfizh.goal(student_id,juz,due_on,set_by,set_at) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,student_id) DO UPDATE SET juz=excluded.juz,due_on=excluded.due_on,set_by=excluded.set_by,set_at=excluded.set_at`, student, g.Juz, g.By, by, at)
	return err
}
