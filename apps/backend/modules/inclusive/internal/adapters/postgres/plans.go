package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

const plans = `SELECT id,student_id,state,version,assessed_on,strengths,barriers,needs,begins_on,review_on,goals,accommodations,
 answer_note,shared_at,agreed_at,guardian_id,coalesce(given_via,''),ended_at,coalesce(end_reason,'')
 FROM inclusive.plan WHERE unit_id=tenancy.current_unit()`

func scanPlan(row pgx.CollectableRow) (d.Plan, error) {
	var p d.Plan
	return p, db.Doing("scan plan", row.Scan(&p.ID, &p.Student, &p.State, &p.Version, &p.AssessedOn, &p.Strengths, &p.Barriers, &p.Needs, &p.Begins, &p.Review, &p.Goals, &p.Accommodations,
		&p.Note, &p.SharedAt, &p.AgreedAt, &p.Guardian, &p.Via, &p.EndedAt, &p.EndReason))
}

func (s session) Open(ctx context.Context) ([]d.Plan, error) {
	return db.List(ctx, s.tx, "read open plans", plans+` AND state<>'ended' ORDER BY student_id,id`, nil, scanPlan)
}

func (s session) PlansOf(ctx context.Context, student value.ID) ([]d.Plan, error) {
	return db.List(ctx, s.tx, "read plans of a pupil", plans+` AND student_id=$1 ORDER BY array_position(ARRAY['draft','shared','agreed','ended'],state),written_at DESC,id DESC`, []any{student}, scanPlan)
}

func (s session) Plan(ctx context.Context, id value.ID) (d.Plan, error) {
	return one(db.List(ctx, s.tx, "read plan", plans+` AND id=$1 FOR UPDATE`, []any{id}, scanPlan))
}

func (s session) AddDraft(ctx context.Context, p d.Plan, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "add plan", `INSERT INTO inclusive.plan(id,student_id,state,assessed_on,strengths,barriers,needs,begins_on,review_on,goals,accommodations,written_by,written_at)
 VALUES($1,$2,'draft',$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (unit_id,student_id) WHERE state IN ('draft','shared') DO NOTHING`,
		p.ID, p.Student, p.AssessedOn, p.Strengths, p.Barriers, p.Needs, p.Begins, p.Review, p.Goals, p.Accommodations, by, at)
	if err != nil || n > 0 {
		return err
	}
	return s.stale(ctx, p.Student)
}

func (s session) SaveDraft(ctx context.Context, student, plan value.ID, version int32, c d.Content, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "save plan", `UPDATE inclusive.plan SET version=version+1,assessed_on=$3,strengths=$4,barriers=$5,needs=$6,begins_on=$7,review_on=$8,goals=$9,accommodations=$10,written_by=$11,written_at=$12
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND state='draft' AND version=$2 AND id=$13`,
		student, version, c.AssessedOn, c.Strengths, c.Barriers, c.Needs, c.Begins, c.Review, c.Goals, c.Accommodations, by, at, plan)
	if err != nil || n > 0 {
		return err
	}
	return s.stale(ctx, student)
}

// stale names the version of the plan in the making, or answers ErrMovedOn when there is none to change.
func (s session) stale(ctx context.Context, student value.ID) error {
	p, err := one(db.List(ctx, s.tx, "read plan in the making", plans+` AND student_id=$1 AND state IN ('draft','shared')`, []any{student}, scanPlan))
	switch {
	case errors.Is(err, d.ErrNotFound) || err == nil && p.State == d.Shared:
		return d.ErrMovedOn
	case err != nil:
		return err
	}
	return &d.VersionError{Current: p.Version}
}

func (s session) Move(ctx context.Context, id value.ID, m a.Mark) error {
	const at = ` WHERE unit_id=tenancy.current_unit() AND id=$1`
	var err error
	switch m.To {
	case d.Shared:
		_, err = s.tx.Run(ctx, "share plan", `UPDATE inclusive.plan SET state='shared',version=version+1,answer_note='',shared_by=$2,shared_at=$3`+at, id, m.By, m.At)
	case d.Agreed:
		_, err = s.tx.Run(ctx, "agree to plan", `UPDATE inclusive.plan SET state='agreed',version=version+1,agreed_by=$2,agreed_at=$3,guardian_id=$4,given_via=$5`+at, id, m.By, m.At, m.Guardian, m.Via)
	case d.Draft:
		_, err = s.tx.Run(ctx, "return plan", `UPDATE inclusive.plan SET state='draft',version=version+1,answer_note=$2`+at, id, m.Note)
	case d.Ended:
		_, err = s.tx.Run(ctx, "end plan", `UPDATE inclusive.plan SET state='ended',version=version+1,ended_by=$2,ended_at=$3,end_reason=$4`+at, id, m.By, m.At, m.Note)
	}
	return err
}

func (s session) Replace(ctx context.Context, student, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "replace plan", `UPDATE inclusive.plan SET state='ended',version=version+1,ended_by=$2,ended_at=$3,end_reason='Diganti rencana baru'
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND state='agreed'`, student, by, at)
	return err
}

const progress = `SELECT id,plan_id,goal_id,staff_id,level,note,recorded_at,voided_at IS NOT NULL,coalesce(void_reason,'') FROM inclusive.progress WHERE unit_id=tenancy.current_unit()`

func (s session) ProgressOf(ctx context.Context, plans []value.ID) ([]d.Progress, error) {
	return db.List(ctx, s.tx, "read progress", progress+` AND plan_id=ANY($1::uuid[]) ORDER BY recorded_at DESC,id`, []any{plans}, pgx.RowToStructByPos[d.Progress])
}

func (s session) Progress(ctx context.Context, id value.ID) (d.Progress, error) {
	return one(db.List(ctx, s.tx, "read progress note", progress+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Progress]))
}

func (s session) ProgressByKey(ctx context.Context, plan value.ID, key string) (d.Progress, error) {
	p, err := one(db.List(ctx, s.tx, "read progress of a key", progress+` AND plan_id=$1 AND submission_key=$2`, []any{plan, key}, pgx.RowToStructByPos[d.Progress]))
	if errors.Is(err, d.ErrNotFound) {
		return d.Progress{}, nil
	}
	return p, err
}

func (s session) AddProgress(ctx context.Context, p d.Progress, by value.ID, key string) error {
	_, err := s.tx.Run(ctx, "add progress", `INSERT INTO inclusive.progress(id,plan_id,goal_id,staff_id,level,note,submission_key,recorded_by,recorded_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		p.ID, p.Plan, p.Goal, p.Staff, p.Level, p.Note, key, by, p.At)
	return err
}

func (s session) VoidProgress(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "void progress", `UPDATE inclusive.progress SET voided_at=$3,voided_by=$2,void_reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, by, at, reason)
	if err == nil && n == 0 {
		return d.ErrVoided
	}
	return err
}
