package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

const Series = "tahfizh.syahadah"

func (s session) LockExam(ctx context.Context, id value.ID) (d.Exam, error) {
	return one(db.List(ctx, s.tx, "lock exam", exams+` AND id=$1 FOR UPDATE`, []any{id}, pgx.RowToStructByPos[d.Exam]))
}

const facts = `number,pupil,school,principal,staff_number,subject,mark,held_on,issued_on`
const papers = `SELECT id,exam_id,student_id,edition,` + facts + `,coalesce(reason,''),review FROM tahfizh.syahadah WHERE unit_id=tenancy.current_unit()`

func (s session) paper(ctx context.Context, clause string, arg any) (a.Paper, error) {
	return one(db.List(ctx, s.tx, "read certificate", papers+clause, []any{arg}, func(row pgx.CollectableRow) (a.Paper, error) {
		var p a.Paper
		err := row.Scan(&p.ID, &p.Exam, &p.Student, &p.Edition, &p.Number, &p.Pupil, &p.School, &p.Principal, &p.StaffNumber, &p.Subject, &p.Mark, &p.HeldOn, &p.IssuedOn, &p.Reason, &p.Review)
		return p, db.Doing("scan certificate", err)
	}))
}

func optionalPaper(p a.Paper, err error) (a.Paper, error) {
	if errors.Is(err, d.ErrNotFound) {
		return a.Paper{}, nil
	}
	return p, err
}

func (s session) Latest(ctx context.Context, id value.ID) (a.Paper, error) {
	return optionalPaper(s.paper(ctx, ` AND exam_id=$1 ORDER BY edition DESC LIMIT 1`, id))
}

func (s session) ByNumber(ctx context.Context, number string) (a.Paper, error) {
	return s.paper(ctx, ` AND number=$1`, number)
}

func (s session) ByKey(ctx context.Context, key string) (a.Paper, error) {
	return optionalPaper(s.paper(ctx, ` AND submission_key=$1`, key))
}

func (s session) Issue(ctx context.Context, p a.Paper, by a.Caller, key string) (a.Paper, error) {
	if s.Numbers == nil {
		return p, d.ErrUnavailable
	}
	number, err := s.Numbers.NextNumber(ctx, s.tx.Tx, Series, p.IssuedOn)
	if err != nil {
		return p, db.Doing("number certificate", err)
	}
	p.Number, p.ID = number, value.NewID()
	_, err = s.tx.Run(ctx, "issue certificate", `INSERT INTO tahfizh.syahadah(id,exam_id,student_id,edition,`+facts+`,issued_by,issued_at,submission_key,review)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
		p.ID, p.Exam, p.Student, p.Edition, p.Number, p.Pupil, p.School, p.Principal, p.StaffNumber, p.Subject, p.Mark, p.HeldOn, p.IssuedOn, by.Account, by.At, key, p.Review)
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) && conflict.Code == "23505" {
		if conflict.ConstraintName == "syahadah_unit_id_submission_key_key" {
			return p, d.ErrKeyReused
		}
		return p, a.ErrNumber
	}
	return p, err
}

func (s session) Cancel(ctx context.Context, id value.ID, by a.Caller, reason string) error {
	n, err := s.tx.Run(ctx, "cancel certificate", `UPDATE tahfizh.syahadah SET cancelled_at=$2,cancelled_by=$3,reason=$4
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND cancelled_at IS NULL`, id, by.At, by.Account, reason)
	if err != nil || n > 0 {
		return err
	}
	if _, err = s.paper(ctx, ` AND id=$1`, id); err != nil {
		return err
	}
	return d.ErrVoided
}

func (s Store) ChildPaper(ctx context.Context, id value.ID) (a.Paper, error) {
	var p a.Paper
	err := db.InTenantTx(ctx, s.Pool, "read child's certificate", func(tx db.TenantTx) error {
		err := tx.QueryRow(ctx, `SELECT `+facts+` FROM tahfizh.family_syahadah() WHERE exam_id=$1`, id).Scan(&p.Number, &p.Pupil, &p.School, &p.Principal, &p.StaffNumber, &p.Subject, &p.Mark, &p.HeldOn, &p.IssuedOn)
		if errors.Is(err, pgx.ErrNoRows) {
			return d.ErrNotFound
		}
		return db.Doing("scan child's certificate", err)
	})
	return p, err
}
