package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

const cohortColumns = `SELECT c.id,c.programme_id,c.name,c.starts_on,c.ends_on,c.places,c.version`

// taught is true for every group without $1, and else for the groups in which $1 has a session.
const taught = `($1::uuid IS NULL OR EXISTS (SELECT 1 FROM course.session t WHERE (t.unit_id,t.cohort_id)=(c.unit_id,c.id) AND t.tutor_id=$1 AND t.cancelled_at IS NULL))`

func (s session) Cohorts(ctx context.Context, staff *value.ID, today value.Date) ([]a.CohortRow, error) {
	return db.List(ctx, s.tx, "read groups", cohortColumns+`,
 (SELECT count(*)::integer FROM course.learner l WHERE (l.unit_id,l.cohort_id)=(c.unit_id,c.id) AND l.left_on IS NULL),
 (SELECT min(x.day) FROM course.session x WHERE (x.unit_id,x.cohort_id)=(c.unit_id,c.id) AND x.cancelled_at IS NULL AND x.day>=$2)
 FROM course.cohort c WHERE c.unit_id=tenancy.current_unit() AND `+taught+`
 ORDER BY (c.ends_on IS NOT NULL AND c.ends_on<$2),lower(c.name),c.id`, []any{staff, today}, func(row pgx.CollectableRow) (a.CohortRow, error) {
		var r a.CohortRow
		return r, db.Doing("scan group", row.Scan(&r.ID, &r.Programme, &r.Name, &r.Starts, &r.Ends, &r.Places, &r.Version, &r.Learners, &r.Next))
	})
}

func (s session) Cohort(ctx context.Context, id value.ID) (d.Cohort, error) {
	return one(db.List(ctx, s.tx, "read group", cohortColumns+` FROM course.cohort c WHERE c.unit_id=tenancy.current_unit() AND c.id=$1`, []any{id}, pgx.RowToStructByPos[d.Cohort]))
}

func (s session) SaveCohort(ctx context.Context, c d.Cohort) error {
	sql, args := `UPDATE course.cohort SET name=$2,starts_on=$3,ends_on=$4,places=$5,version=$6 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$6-1`, []any{c.ID, c.Name, c.Starts, c.Ends, c.Places, c.Version}
	if c.Version == 1 {
		sql, args = `INSERT INTO course.cohort(id,name,starts_on,ends_on,places,version,programme_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, append(args, c.Programme)
	}
	n, err := s.tx.Run(ctx, "save group", sql, args...)
	if err != nil || n > 0 {
		return refused(err, "cohort_name", d.ErrNameTaken)
	}
	now, err := s.Cohort(ctx, c.ID)
	if err != nil {
		return err
	}
	return &d.VersionError{Current: now.Version}
}

func (s session) Teaches(ctx context.Context, staff, cohort value.ID) (bool, error) {
	rows, err := db.List(ctx, s.tx, "check tutor", `SELECT 1 FROM course.cohort c WHERE c.unit_id=tenancy.current_unit() AND c.id=$2 AND `+taught, []any{staff, cohort}, pgx.RowTo[int])
	return len(rows) > 0, err
}

const learners = `SELECT id,cohort_id,student_id,joined_on,left_on,coalesce(reason,''),version FROM course.learner WHERE unit_id=tenancy.current_unit()`

func (s session) Learners(ctx context.Context, cohort value.ID) ([]d.Learner, error) {
	return db.List(ctx, s.tx, "read learners", learners+` AND cohort_id=$1 ORDER BY joined_on,id`, []any{cohort}, pgx.RowToStructByPos[d.Learner])
}

func (s session) Learner(ctx context.Context, id value.ID) (d.Learner, error) {
	return one(db.List(ctx, s.tx, "read learner", learners+` AND id=$1 FOR UPDATE`, []any{id}, pgx.RowToStructByPos[d.Learner]))
}

func (s session) Elsewhere(ctx context.Context, programme, student value.ID, on value.Date) (bool, error) {
	rows, err := db.List(ctx, s.tx, "look for another group", `SELECT 1 FROM course.learner l JOIN course.cohort c ON (c.unit_id,c.id)=(l.unit_id,l.cohort_id)
 WHERE l.unit_id=tenancy.current_unit() AND c.programme_id=$1 AND l.student_id=$2 AND (l.left_on IS NULL OR l.left_on>$3) AND (c.ends_on IS NULL OR c.ends_on>=$3) LIMIT 1`, []any{programme, student, on}, pgx.RowTo[int])
	return len(rows) > 0, err
}

func (s session) AddLearner(ctx context.Context, l d.Learner, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "add learner", `INSERT INTO course.learner(id,cohort_id,student_id,joined_on,added_by,added_at) VALUES($1,$2,$3,$4,$5,$6)`, l.ID, l.Cohort, l.Student, l.Joined, by, at)
	return refused(err, "learner_now", d.ErrLearning)
}

func (s session) EndLearner(ctx context.Context, l d.Learner, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "end learner", `UPDATE course.learner SET left_on=$2,reason=$3,ended_by=$4,ended_at=$5,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, l.ID, l.Left, l.Reason, by, at)
	return err
}
