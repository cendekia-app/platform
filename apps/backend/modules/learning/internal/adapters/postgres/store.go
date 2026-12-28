// Package postgres keeps lesson plans, assignments and pupils' work under the caller's tenant scope.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	SendMarks func(context.Context, pgx.Tx, a.Marks) (int, error)
	Pool      *pgxpool.Pool
	Audit     Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s session) Send(ctx context.Context, m a.Marks) (int, error) {
	return s.SendMarks(ctx, s.tx, m)
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "learning transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

const nobody = "'00000000-0000-0000-0000-000000000000'"

const planColumns = "p.id,p.author_id,p.subject_id,p.grade,p.title,p.meetings,p.goals,p.steps,p.assessment,p.materials,p.shared,p.archived,p.created_at,p.version"

func scanPlan(row pgx.CollectableRow) (d.Plan, error) {
	var p d.Plan
	err := row.Scan(&p.ID, &p.Author, &p.Subject, &p.Grade, &p.Title, &p.Meetings, &p.Goals, &p.Steps, &p.Assessment, &p.Materials, &p.Shared, &p.Archived, &p.CreatedAt, &p.Version)
	return p, db.Doing("scan plan", err)
}

func (s session) Plans(ctx context.Context, f a.PlanFilter) ([]d.Plan, error) {
	// A plan asked for by ID also opens when it is archived: past meetings still follow it.
	return db.List(ctx, s.tx, "read plans", `SELECT `+planColumns+` FROM learning.plan p WHERE p.unit_id=`+db.ReadableUnit+`
 AND (p.author_id=$1 OR NOT $2 AND ($3 OR p.shared AND p.subject_id=ANY($4::uuid[])))
 AND (p.id=$5 OR $5::uuid=`+nobody+` AND p.archived=$6) AND ($7::uuid=`+nobody+` OR p.subject_id=$7)
 AND ($8='' OR p.title ILIKE $8) AND ($9::uuid=`+nobody+` OR p.id<$9) ORDER BY p.id DESC LIMIT $10`,
		[]any{f.Reader.Staff, f.Mine, f.Reader.All, f.Subjects, f.ID, f.Archived, f.Subject, db.Containing(f.Search), f.Before, f.Limit}, scanPlan)
}

func (s session) AddPlan(ctx context.Context, p d.Plan, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add plan", `INSERT INTO learning.plan(id,author_id,subject_id,grade,title,meetings,goals,steps,assessment,materials,shared,submission_key,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`,
		p.ID, p.Author, p.Subject, p.Grade, p.Title, p.Meetings, p.Goals, p.Steps, p.Assessment, p.Materials, p.Shared, key, p.CreatedAt)
	return n > 0, err
}

func (s session) PlanByKey(ctx context.Context, author value.ID, key string) (d.Plan, error) {
	rows, err := db.List(ctx, s.tx, "read plan of a key", `SELECT `+planColumns+` FROM learning.plan p WHERE p.unit_id=tenancy.current_unit() AND p.author_id=$1 AND p.submission_key=$2`,
		[]any{author, key}, scanPlan)
	if err == nil && len(rows) == 0 {
		err = d.ErrNotFound
	}
	if err != nil {
		return d.Plan{}, err
	}
	return rows[0], nil
}

func (s session) SavePlan(ctx context.Context, p d.Plan) error {
	n, err := s.tx.Run(ctx, "save plan", `UPDATE learning.plan SET subject_id=$2,grade=$3,title=$4,meetings=$5,goals=$6,steps=$7,assessment=$8,materials=$9,shared=$10,archived=$11,version=$12
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$12-1`, p.ID, p.Subject, p.Grade, p.Title, p.Meetings, p.Goals, p.Steps, p.Assessment, p.Materials, p.Shared, p.Archived, p.Version)
	if err == nil && n == 0 {
		return &d.VersionError{Current: p.Version}
	}
	return err
}

func (s session) Schedule(ctx context.Context, first, last value.Date, teaching []value.ID, all bool) ([]a.Planned, error) {
	return db.List(ctx, s.tx, "read planned meetings", `SELECT x.teaching_id,x.held_on,p.id,p.title,p.goals<>'' AND p.steps<>'' AND p.assessment<>''
 FROM learning.meeting x JOIN learning.plan p ON (p.unit_id,p.id)=(x.unit_id,x.plan_id)
 WHERE x.unit_id=`+db.ReadableUnit+` AND x.held_on BETWEEN $1 AND $2 AND ($3 OR x.teaching_id=ANY($4::uuid[])) ORDER BY x.held_on,x.teaching_id`,
		[]any{first, last, all, teaching}, func(row pgx.CollectableRow) (a.Planned, error) {
			var p a.Planned
			err := row.Scan(&p.Teaching, &p.On, &p.Plan, &p.Title, &p.Complete)
			return p, db.Doing("scan planned meeting", err)
		})
}

func (s session) SetPlan(ctx context.Context, plan value.ID, meetings []a.Meeting) error {
	teaching, days := make([]value.ID, len(meetings)), make([]value.Date, len(meetings))
	for i, m := range meetings {
		teaching[i], days[i] = m.Teaching, m.On
	}
	if plan == (value.ID{}) {
		_, err := s.tx.Run(ctx, "clear meetings", `DELETE FROM learning.meeting WHERE unit_id=tenancy.current_unit()
 AND (teaching_id,held_on) IN (SELECT * FROM unnest($1::uuid[],$2::date[]))`, teaching, days)
		return err
	}
	_, err := s.tx.Run(ctx, "plan meetings", `INSERT INTO learning.meeting(plan_id,teaching_id,held_on) SELECT DISTINCT $1::uuid,t,o FROM unnest($2::uuid[],$3::date[]) AS x(t,o)
 ON CONFLICT (unit_id,teaching_id,held_on) DO UPDATE SET plan_id=excluded.plan_id`, plan, teaching, days)
	return err
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit learning", err)
	}
	return db.Doing("audit learning", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}
