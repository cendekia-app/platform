package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

const testColumns = `SELECT t.id,t.scheme,t.pattern,t.body,t.examiner,t.place,t.held_on,t.cancelled_at IS NOT NULL,coalesce(t.reason,''),t.version`

func (s session) Tests(ctx context.Context) ([]a.TestRow, error) {
	return db.List(ctx, s.tx, "read tests", testColumns+`,count(p.*)::integer,(count(*) FILTER (WHERE p.outcome='competent'))::integer,coalesce(bool_or(p.outcome IS NOT NULL),false)
 FROM vocational.test t LEFT JOIN vocational.participant p ON (p.unit_id,p.test_id)=(t.unit_id,t.id)
 WHERE t.unit_id=tenancy.current_unit() GROUP BY t.id ORDER BY t.held_on DESC,t.id LIMIT 1000`, nil, func(row pgx.CollectableRow) (a.TestRow, error) {
		var r a.TestRow
		return r, db.Doing("scan test", row.Scan(&r.ID, &r.Scheme, &r.Pattern, &r.Body, &r.Examiner, &r.Place, &r.On, &r.Cancelled, &r.Reason, &r.Version, &r.Students, &r.Competent, &r.Judged))
	})
}

func (s session) Test(ctx context.Context, id value.ID) (d.Test, error) {
	return one(db.List(ctx, s.tx, "read test", testColumns+` FROM vocational.test t WHERE t.unit_id=tenancy.current_unit() AND t.id=$1 FOR UPDATE`, []any{id}, func(row pgx.CollectableRow) (d.Test, error) {
		var t d.Test
		return t, db.Doing("scan test", row.Scan(&t.ID, &t.Scheme, &t.Pattern, &t.Body, &t.Examiner, &t.Place, &t.On, &t.Cancelled, &t.Reason, &t.Version))
	}))
}

func (s session) SaveTest(ctx context.Context, t d.Test) error {
	sql := `UPDATE vocational.test SET scheme=$2,pattern=$3,body=$4,examiner=$5,place=$6,held_on=$7,version=$8 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$8-1`
	if t.Version == 1 {
		sql = `INSERT INTO vocational.test(id,scheme,pattern,body,examiner,place,held_on,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`
	}
	n, err := s.tx.Run(ctx, "save test", sql, t.ID, t.Scheme, t.Pattern, t.Body, t.Examiner, t.Place, t.On, t.Version)
	if err != nil || n > 0 {
		return refused(err, "test_once", d.ErrTestExists)
	}
	now, err := s.Test(ctx, t.ID)
	return stale(now.Version, err)
}

func (s session) CancelTest(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "cancel test", `UPDATE vocational.test SET reason=$2,cancelled_by=$3,cancelled_at=$4,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, reason, by, at)
	return err
}

func (s session) Results(ctx context.Context, test value.ID) ([]d.Result, error) {
	return db.List(ctx, s.tx, "read results", `SELECT student_id,coalesce(outcome,''),score,certificate FROM vocational.participant WHERE unit_id=tenancy.current_unit() AND test_id=$1 ORDER BY student_id`,
		[]any{test}, pgx.RowToStructByPos[d.Result])
}

func (s session) Sit(ctx context.Context, test value.ID, students []value.ID) error {
	if _, err := s.tx.Run(ctx, "clear participants", `DELETE FROM vocational.participant WHERE unit_id=tenancy.current_unit() AND test_id=$1 AND NOT student_id=ANY($2)`, test, students); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "add participants", `INSERT INTO vocational.participant(test_id,student_id) SELECT $1,unnest($2::uuid[]) ON CONFLICT DO NOTHING`, test, students)
	return err
}

func (s session) SaveResults(ctx context.Context, test value.ID, results []d.Result, by value.ID, at time.Time) error {
	for _, r := range results {
		if _, err := s.tx.Run(ctx, "save result", `UPDATE vocational.participant SET outcome=$3,score=$4,certificate=$5,recorded_by=$6,recorded_at=$7 WHERE unit_id=tenancy.current_unit() AND test_id=$1 AND student_id=$2`,
			test, r.Student, r.Outcome, r.Score, r.Certificate, by, at); err != nil {
			return err
		}
	}
	return nil
}
