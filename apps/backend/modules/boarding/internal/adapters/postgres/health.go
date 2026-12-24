package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

func (s session) Keepers(ctx context.Context) ([]value.ID, error) {
	return db.List(ctx, s.tx, "read keepers", `SELECT staff_id FROM boarding.health_keeper WHERE unit_id=tenancy.current_unit() AND until IS NULL ORDER BY since,staff_id`, nil, pgx.RowTo[value.ID])
}

func (s session) SetKeepers(ctx context.Context, staff []value.ID, by value.ID, at time.Time) error {
	if _, err := s.tx.Run(ctx, "end keepers", `UPDATE boarding.health_keeper SET until=$2,until_by=$3 WHERE unit_id=tenancy.current_unit() AND until IS NULL AND NOT staff_id=ANY($1::uuid[])`, staff, at, by); err != nil {
		return err
	}
	for _, id := range staff {
		if _, err := s.tx.Run(ctx, "name keeper", `INSERT INTO boarding.health_keeper(id,staff_id,since,since_by) VALUES($1,$2,$3,$4)
 ON CONFLICT (unit_id,staff_id) WHERE until IS NULL DO NOTHING`, value.NewID(), id, at, by); err != nil {
			return err
		}
	}
	return nil
}

const visits = `SELECT id,student_id,staff_id,visited_at,complaint,care,medicine,outcome,rest_until,facility,voided_at IS NOT NULL,coalesce(void_reason,'')
 FROM boarding.health_visit WHERE unit_id=tenancy.current_unit()`

func (s session) Visits(ctx context.Context, since time.Time) ([]d.Visit, error) {
	return db.List(ctx, s.tx, "read health visits", visits+` AND visited_at>=$1 ORDER BY visited_at DESC,recorded_at DESC,id`, []any{since}, pgx.RowToStructByPos[d.Visit])
}

func (s session) VisitsOf(ctx context.Context, student value.ID) ([]d.Visit, error) {
	return db.List(ctx, s.tx, "read health visits of a pupil", visits+` AND student_id=$1 ORDER BY visited_at DESC,recorded_at DESC,id`, []any{student}, pgx.RowToStructByPos[d.Visit])
}

func (s session) Visit(ctx context.Context, id value.ID) (d.Visit, error) {
	return one(db.List(ctx, s.tx, "read health visit", visits+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Visit]))
}

func (s session) VisitByKey(ctx context.Context, student value.ID, key string) (d.Visit, error) {
	return one(db.List(ctx, s.tx, "read health visit of a key", visits+` AND student_id=$1 AND submission_key=$2`, []any{student, key}, pgx.RowToStructByPos[d.Visit]))
}

func (s session) AddVisit(ctx context.Context, v d.Visit, by value.ID, at time.Time, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add health visit", `INSERT INTO boarding.health_visit(id,student_id,staff_id,visited_at,complaint,care,medicine,outcome,rest_until,facility,submission_key,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (unit_id,student_id,submission_key) DO NOTHING`,
		v.ID, v.Student, v.Staff, v.At, v.Complaint, v.Care, v.Medicine, v.Outcome, v.RestUntil, v.Facility, key, by, at)
	return n > 0, err
}

func (s session) VoidVisit(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "void health visit", `UPDATE boarding.health_visit SET voided_at=$3,voided_by=$2,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, by, at, reason)
	if err == nil && n == 0 {
		return d.ErrVoided
	}
	return err
}

func (s session) Note(ctx context.Context, student value.ID) (d.HealthNote, error) {
	n, err := one(db.List(ctx, s.tx, "read health note", `SELECT body,version FROM boarding.health_note WHERE unit_id=tenancy.current_unit() AND student_id=$1`, []any{student}, pgx.RowToStructByPos[d.HealthNote]))
	if errors.Is(err, d.ErrNotFound) {
		return d.HealthNote{}, nil
	}
	return n, err
}

func (s session) SaveNote(ctx context.Context, student value.ID, note d.HealthNote, by value.ID, at time.Time) error {
	sql := `UPDATE boarding.health_note SET body=$2,version=$3,updated_by=$4,updated_at=$5 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND version=$3-1`
	if note.Version == 1 {
		sql = `INSERT INTO boarding.health_note(student_id,body,version,updated_by,updated_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`
	}
	n, err := s.tx.Run(ctx, "save health note", sql, student, note.Text, note.Version, by, at)
	if err != nil || n > 0 {
		return err
	}
	current, err := s.Note(ctx, student)
	if err != nil {
		return err
	}
	return &d.VersionError{Current: current.Version}
}
