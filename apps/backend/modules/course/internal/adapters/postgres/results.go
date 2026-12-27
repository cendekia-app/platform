package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

func (s session) Scores(ctx context.Context, cohort value.ID) (map[value.ID]map[value.ID]int32, error) {
	out := map[value.ID]map[value.ID]int32{}
	_, err := db.List(ctx, s.tx, "read scores", `SELECT x.learner_id,x.material_id,x.score FROM course.score x JOIN course.learner l ON (l.unit_id,l.id)=(x.unit_id,x.learner_id)
 WHERE x.unit_id=tenancy.current_unit() AND l.cohort_id=$1`, []any{cohort}, scoreInto(out))
	return out, err
}

func scoreInto(out map[value.ID]map[value.ID]int32) pgx.RowToFunc[struct{}] {
	return func(row pgx.CollectableRow) (struct{}, error) {
		var learner, material value.ID
		var score int32
		err := row.Scan(&learner, &material, &score)
		if out[learner] == nil {
			out[learner] = map[value.ID]int32{}
		}
		out[learner][material] = score
		return struct{}{}, db.Doing("scan score", err)
	}
}

func (s session) SaveScores(ctx context.Context, l d.Learner, scores map[value.ID]*int32, by value.ID, at time.Time) error {
	for material, score := range scores {
		var err error
		if score == nil {
			_, err = s.tx.Run(ctx, "remove score", `DELETE FROM course.score WHERE unit_id=tenancy.current_unit() AND learner_id=$1 AND material_id=$2`, l.ID, material)
		} else {
			_, err = s.tx.Run(ctx, "save score", `INSERT INTO course.score(learner_id,material_id,score,scored_by,scored_at) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,learner_id,material_id) DO UPDATE SET score=$3,scored_by=$4,scored_at=$5`, l.ID, material, *score, by, at)
		}
		if err != nil {
			return err
		}
	}
	_, err := s.tx.Run(ctx, "count scores", `UPDATE course.learner SET version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, l.ID)
	return err
}

const certificates = `SELECT x.id,x.learner_id,x.number,x.kind,x.issued_on,x.content,x.cancelled_at IS NOT NULL,coalesce(x.reason,'') FROM course.certificate x WHERE x.unit_id=tenancy.current_unit()`

func (s session) Certificates(ctx context.Context, cohort value.ID) ([]d.Certificate, error) {
	return db.List(ctx, s.tx, "read certificates", certificates+` AND x.learner_id IN (SELECT id FROM course.learner WHERE unit_id=tenancy.current_unit() AND cohort_id=$1)
 ORDER BY x.issued_at DESC,x.id DESC`, []any{cohort}, pgx.RowToStructByPos[d.Certificate])
}

func (s session) Certificate(ctx context.Context, id value.ID) (d.Certificate, error) {
	return one(db.List(ctx, s.tx, "read certificate", certificates+` AND x.id=$1 FOR UPDATE`, []any{id}, pgx.RowToStructByPos[d.Certificate]))
}

func (s session) Number(ctx context.Context, on value.Date) (string, error) {
	if s.Numbers == nil {
		return "", d.ErrUnavailable
	}
	number, err := s.Numbers.NextNumber(ctx, s.tx.Tx, s.Series, on)
	return number, db.Doing("number certificate", err)
}

func (s session) AddCertificate(ctx context.Context, c d.Certificate, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "add certificate", `INSERT INTO course.certificate(id,learner_id,number,kind,issued_on,content,issued_by,issued_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		c.ID, c.Learner, c.Number, c.Kind, c.On, c.Content, by, at)
	return refused(err, "certificate_now", d.ErrIssued)
}

func (s session) CancelCertificate(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "cancel certificate", `UPDATE course.certificate SET cancelled_at=$2,cancelled_by=$3,reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, at, by, reason)
	return err
}
