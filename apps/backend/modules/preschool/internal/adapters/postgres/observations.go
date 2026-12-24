package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

const (
	observations = `SELECT id,student_id,author_id,observed_on,aspects,body,created_at,version FROM preschool.observation WHERE unit_id=tenancy.current_unit() AND discarded_at IS NULL`
	// inTerm limits observations to some children in a semester.
	inTerm = ` FROM preschool.observation WHERE unit_id=tenancy.current_unit() AND discarded_at IS NULL AND student_id=ANY($1::uuid[]) AND observed_on BETWEEN $2 AND $3`
)

func (s session) Counts(ctx context.Context, students []value.ID, t a.Term) ([]a.AspectCount, error) {
	return db.List(ctx, s.tx, "count observations", `SELECT o.student_id,x.aspect,count(*)::integer FROM (SELECT student_id,aspects`+inTerm+`) o CROSS JOIN LATERAL unnest(o.aspects) AS x(aspect)
 GROUP BY o.student_id,x.aspect`, []any{students, t.First, t.Last}, pgx.RowToStructByPos[a.AspectCount])
}

func (s session) LastObserved(ctx context.Context, students []value.ID, t a.Term) (map[value.ID]value.Date, error) {
	type last struct {
		Student value.ID
		On      value.Date
	}
	rows, err := db.List(ctx, s.tx, "read last observations", `SELECT student_id,max(observed_on)`+inTerm+` GROUP BY student_id`, []any{students, t.First, t.Last}, pgx.RowToStructByPos[last])
	out := make(map[value.ID]value.Date, len(rows))
	for _, r := range rows {
		out[r.Student] = r.On
	}
	return out, err
}

func (s session) Observations(ctx context.Context, student value.ID, t a.Term) ([]d.Observation, error) {
	return db.List(ctx, s.tx, "read observations", observations+` AND student_id=$1 AND observed_on BETWEEN $2 AND $3 ORDER BY observed_on DESC,created_at DESC,id LIMIT 200`,
		[]any{student, t.First, t.Last}, pgx.RowToStructByPos[d.Observation])
}

func (s session) Observation(ctx context.Context, id value.ID) (d.Observation, error) {
	return one(db.List(ctx, s.tx, "read observation", observations+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Observation]))
}

func (s session) ObservationByKey(ctx context.Context, author value.ID, key string) (d.Observation, error) {
	return one(db.List(ctx, s.tx, "read observation of a key", observations+` AND author_id=$1 AND submission_key=$2`, []any{author, key}, pgx.RowToStructByPos[d.Observation]))
}

func (s session) AddObservation(ctx context.Context, o d.Observation, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add observation", `INSERT INTO preschool.observation(id,student_id,author_id,observed_on,aspects,body,submission_key,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`, o.ID, o.Student, o.Author, o.On, o.Aspects, o.Text, key, o.CreatedAt)
	return n > 0, err
}

func (s session) SaveObservation(ctx context.Context, o d.Observation) error {
	n, err := s.tx.Run(ctx, "save observation", `UPDATE preschool.observation SET observed_on=$2,aspects=$3,body=$4,version=$5
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$5-1 AND discarded_at IS NULL`, o.ID, o.On, o.Aspects, o.Text, o.Version)
	return stale(n, err, o.Version)
}

func (s session) DiscardObservation(ctx context.Context, id value.ID, version int32, at time.Time) error {
	n, err := s.tx.Run(ctx, "discard observation", `UPDATE preschool.observation SET discarded_at=$3,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$2 AND discarded_at IS NULL`, id, version, at)
	return stale(n, err, version+1)
}

func stale(n int64, err error, current int32) error {
	if err == nil && n == 0 {
		return &d.VersionError{Current: current}
	}
	return err
}
