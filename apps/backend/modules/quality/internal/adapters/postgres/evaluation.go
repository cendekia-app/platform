package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

func (s session) Years(ctx context.Context) ([]a.EvaluationSummary, error) {
	return db.List(ctx, s.tx, "read evaluations", `SELECT e.year,e.finished_on,
  (SELECT count(*) FROM quality.evaluation_item i WHERE (i.unit_id,i.year)=(e.unit_id,e.year) AND i.level>0)::int,
  (SELECT count(*) FROM quality.improvement i WHERE (i.unit_id,i.year)=(e.unit_id,e.year) AND i.done_on IS NULL AND NOT i.cancelled)::int,
  (SELECT count(*) FROM quality.improvement i WHERE (i.unit_id,i.year)=(e.unit_id,e.year) AND i.done_on IS NOT NULL AND NOT i.cancelled)::int
 FROM quality.evaluation e WHERE e.unit_id=`+db.ReadableUnit+` ORDER BY e.year DESC`, nil, func(row pgx.CollectableRow) (a.EvaluationSummary, error) {
		var y a.EvaluationSummary
		err := row.Scan(&y.Year, &y.FinishedOn, &y.Judged, &y.Open, &y.Done)
		return y, db.Doing("scan evaluation", err)
	})
}

func (s session) Evaluation(ctx context.Context, year int32, hold bool) (d.Evaluation, error) {
	e := d.NoEvaluation(year)
	if hold {
		// The first judgement of a year has no row to lock yet.
		if _, err := s.tx.Run(ctx, "hold the evaluation", `SELECT pg_advisory_xact_lock(hashtextextended('quality.evaluation:'||tenancy.current_unit()||$1::int,0))`, year); err != nil {
			return e, err
		}
	}
	rows, err := db.List(ctx, s.tx, "read evaluation", `SELECT finished_on,version FROM quality.evaluation WHERE unit_id=`+db.ReadableUnit+` AND year=$1`, []any{year},
		func(row pgx.CollectableRow) (d.Evaluation, error) {
			x := d.Evaluation{Year: year}
			err := row.Scan(&x.FinishedOn, &x.Version)
			return x, db.Doing("scan evaluation", err)
		})
	if err != nil || len(rows) == 0 {
		return e, err
	}
	e = rows[0]
	e.Judgements, err = db.List(ctx, s.tx, "read judgements", `SELECT number,level,evidence,version FROM quality.evaluation_item WHERE unit_id=`+db.ReadableUnit+` AND year=$1 ORDER BY number`, []any{year},
		func(row pgx.CollectableRow) (d.Judgement, error) {
			var j d.Judgement
			err := row.Scan(&j.Number, &j.Level, &j.Evidence, &j.Version)
			return j, db.Doing("scan judgement", err)
		})
	return e, err
}

func (s session) SaveEvaluation(ctx context.Context, e d.Evaluation) error {
	n, err := s.tx.Run(ctx, "save evaluation", `UPDATE quality.evaluation SET finished_on=$2,version=$3 WHERE unit_id=tenancy.current_unit() AND year=$1 AND version=$3-1`, e.Year, e.FinishedOn, e.Version)
	return saved(n, err, e.Version)
}

func (s session) begin(ctx context.Context, year int32) error {
	_, err := s.tx.Run(ctx, "begin evaluation", `INSERT INTO quality.evaluation(year) VALUES($1) ON CONFLICT DO NOTHING`, year)
	return err
}

func (s session) SaveJudgement(ctx context.Context, year int32, j d.Judgement) error {
	if err := s.begin(ctx, year); err != nil {
		return err
	}
	// The first save of an item is version 2: version 1 is the empty judgement everybody sees.
	n, err := s.tx.Run(ctx, "save judgement", `INSERT INTO quality.evaluation_item AS i(year,number,level,evidence,version) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,year,number) DO UPDATE SET level=$3,evidence=$4,version=$5 WHERE i.version=$5-1`, year, j.Number, j.Level, j.Evidence, j.Version)
	return saved(n, err, j.Version)
}

const improvementQuery = `SELECT id,year,item,plan,lead,due_on,done_on,done_note,cancelled,version FROM quality.improvement WHERE unit_id=` + db.ReadableUnit

func scanImprovement(row pgx.CollectableRow) (d.Improvement, error) {
	var i d.Improvement
	err := row.Scan(&i.ID, &i.Year, &i.Item, &i.Plan, &i.Lead, &i.DueOn, &i.DoneOn, &i.DoneNote, &i.Cancelled, &i.Version)
	return i, db.Doing("scan improvement", err)
}

func (s session) Improvements(ctx context.Context, year int32) ([]d.Improvement, error) {
	return db.List(ctx, s.tx, "read improvements", improvementQuery+` AND year=$1 ORDER BY item,due_on,id`, []any{year}, scanImprovement)
}

func (s session) Improvement(ctx context.Context, id value.ID) (d.Improvement, error) {
	return first(db.List(ctx, s.tx, "read improvement", improvementQuery+` AND id=$1`, []any{id}, scanImprovement))
}

func (s session) AddImprovement(ctx context.Context, i d.Improvement, key string) (value.ID, bool, error) {
	if err := s.begin(ctx, i.Year); err != nil {
		return i.ID, false, err
	}
	return s.once(ctx, "add improvement", `INSERT INTO quality.improvement(id,submission_key,year,item,plan,lead,due_on,done_on,done_note,cancelled) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
 ON CONFLICT ON CONSTRAINT improvement_key DO NOTHING`, `SELECT id FROM quality.improvement WHERE unit_id=tenancy.current_unit() AND submission_key=$1`,
		key, i.ID, i.Year, i.Item, i.Plan, i.Lead, i.DueOn, i.DoneOn, i.DoneNote, i.Cancelled)
}

func (s session) SaveImprovement(ctx context.Context, i d.Improvement) error {
	n, err := s.tx.Run(ctx, "save improvement", `UPDATE quality.improvement SET item=$2,plan=$3,lead=$4,due_on=$5,done_on=$6,done_note=$7,cancelled=$8,version=$9
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`, i.ID, i.Item, i.Plan, i.Lead, i.DueOn, i.DoneOn, i.DoneNote, i.Cancelled, i.Version)
	return saved(n, err, i.Version)
}
