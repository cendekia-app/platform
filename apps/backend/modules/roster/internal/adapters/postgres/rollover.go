package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// MoneyChecks reads what the pupils of a plan still have open, in the plan's transaction.
type MoneyChecks func(ctx context.Context, tx pgx.Tx, graduates, staying []value.ID) ([]domain.RolloverCheck, error)

// RolloverStore is the PostgreSQL application.RolloverStore.
type RolloverStore struct {
	*EnrolmentStore
	People people.Rollover
	Checks MoneyChecks
}

var _ application.RolloverStore = (*RolloverStore)(nil)

const planColumns = `id,source_year_id,target_year_id,status,editor,coalesce(submitter,''),digest,coalesce(approval_ref,''),
 first_submitted_at,locked_at,created_at,version`

func scanPlan(row pgx.CollectableRow) (domain.RolloverPlan, error) {
	var p domain.RolloverPlan
	err := row.Scan(&p.ID, &p.Source, &p.Target, &p.Status, &p.Editor, &p.Submitter, &p.Digest, &p.Approval, &p.Submitted, &p.LockedAt, &p.CreatedAt, &p.Version)
	return p, err //nolint:wrapcheck // the caller names the read
}

// Rollovers implements application.RolloverStore.
func (s *RolloverStore) Rollovers(ctx context.Context) ([]domain.RolloverPlan, error) {
	var plans []domain.RolloverPlan
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		rows, err := q.db.Query(ctx, `SELECT `+planColumns+` FROM rollover_plan WHERE unit_id=$1 ORDER BY created_at DESC,id DESC LIMIT 200`, unit)
		if err != nil {
			return fmt.Errorf("list rollovers: %w", err)
		}
		if plans, err = pgx.CollectRows(rows, scanPlan); err != nil {
			return fmt.Errorf("collect rollovers: %w", err)
		}
		return nil
	})
	return plans, err
}

// Run implements application.RolloverStore.
func (s *RolloverStore) Run(ctx context.Context, write bool, fn func(application.RolloverTx) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok || write && !scope.Write {
		return tenancy.ErrForbidden
	}
	return inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		tx, ok := q.db.(pgx.Tx)
		if !ok || s.People == nil || s.Checks == nil {
			return application.ErrUnavailable
		}
		if write {
			if err := lockGroups(ctx, q, unit); err != nil {
				return err
			}
		}
		return fn(&rolloverTx{writer: &writer{q: q, unit: unit, trail: s.trail}, store: s, tx: tx})
	})
}

type rolloverTx struct {
	*writer
	store *RolloverStore
	tx    pgx.Tx
}

func (w *rolloverTx) Rollover(ctx context.Context, id value.ID) (domain.Rollover, error) {
	var r domain.Rollover
	rows, err := w.tx.Query(ctx, `SELECT `+planColumns+` FROM rollover_plan WHERE unit_id=$1 AND id=$2`, w.unit, id)
	if err != nil {
		return r, fmt.Errorf("read rollover: %w", err)
	}
	r.RolloverPlan, err = pgx.CollectExactlyOneRow(rows, scanPlan)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, domain.ErrNotFound
	}
	if err != nil {
		return r, fmt.Errorf("read rollover: %w", err)
	}
	state, err := w.store.readGroups(ctx, w.q, w.unit)
	if err != nil {
		return r, err
	}
	for _, y := range state.Years {
		switch y.ID {
		case r.Source:
			r.SourceYear = y
		case r.Target:
			r.TargetYear = y
		}
	}
	for _, g := range state.Groups {
		// A locked plan still names a class that was archived later.
		if (g.SchoolYearID == r.Source || g.SchoolYearID == r.Target) && (!g.Archived || r.Status == "locked") {
			r.Classes = append(r.Classes, g)
		}
	}
	if r.Grades, err = readGrades(ctx, w.q, w.unit, false); err != nil {
		return r, err
	}
	if r.Decisions, err = w.decisions(ctx, id); err != nil {
		return r, err
	}
	r.Pupils, err = w.pupils(ctx, r)
	return r, err
}

func (w *rolloverTx) decisions(ctx context.Context, plan value.ID) (map[value.ID]domain.RolloverDecision, error) {
	rows, err := w.tx.Query(ctx, `SELECT student_id,source_class_id,outcome,target_class_id,coalesce(reason,''),coalesce(decision_ref,''),graduates_on
 FROM rollover_decision WHERE unit_id=$1 AND plan_id=$2 AND NOT excluded_at_lock`, w.unit, plan)
	if err != nil {
		return nil, fmt.Errorf("read rollover decisions: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.RolloverDecision])
	if err != nil {
		return nil, fmt.Errorf("collect rollover decisions: %w", err)
	}
	out := make(map[value.ID]domain.RolloverDecision, len(found))
	for _, d := range found {
		out[d.Student] = d
	}
	return out, nil
}

// pupils are the active pupils without a place in the target year. Once locked, they are the pupils it decided about.
func (w *rolloverTx) pupils(ctx context.Context, r domain.Rollover) ([]domain.RolloverPupil, error) {
	if r.Status == "locked" {
		ids := make([]value.ID, 0, len(r.Decisions))
		for id := range r.Decisions {
			ids = append(ids, id)
		}
		known, err := w.store.People.StudentsForRollover(ctx, w.tx, ids)
		if err != nil {
			return nil, fmt.Errorf("read rollover pupils: %w", err)
		}
		out := make([]domain.RolloverPupil, len(known))
		for i, s := range known {
			out[i] = domain.RolloverPupil{Student: s.ID, Name: s.FullName, NIS: s.NIS, Class: r.Decisions[s.ID].Source}
		}
		return out, nil
	}
	active, err := w.store.People.StudentsForRollover(ctx, w.tx, nil)
	if err != nil {
		return nil, fmt.Errorf("read rollover pupils: %w", err)
	}
	classes, err := w.classAtEnd(ctx, r.SourceYear.Semesters[1])
	if err != nil {
		return nil, err
	}
	placed, err := w.idSet(ctx, `SELECT DISTINCT e.student_id FROM enrolment e JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 WHERE e.unit_id=$1 AND s.school_year_id=$2 AND e.status='active'`, w.unit, r.Target)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RolloverPupil, 0, len(active))
	for _, s := range active {
		if placed[s.ID] {
			continue
		}
		p := domain.RolloverPupil{Student: s.ID, Name: s.FullName, NIS: s.NIS, Since: s.Since}
		if id, ok := classes[s.ID]; ok {
			p.Class = &id
		}
		out = append(out, p)
	}
	return out, nil
}

// classAtEnd maps each pupil to the class they are in on the semester's last day.
func (w *rolloverTx) classAtEnd(ctx context.Context, s domain.Semester) (map[value.ID]value.ID, error) {
	rows, err := w.tx.Query(ctx, `SELECT student_id,class_group_id FROM placement_span
 WHERE unit_id=$1 AND semester_id=$2 AND $3 BETWEEN effective_from AND through_day`, w.unit, s.ID, s.Period.End)
	if err != nil {
		return nil, fmt.Errorf("read closing classes: %w", err)
	}
	defer rows.Close()
	out := map[value.ID]value.ID{}
	for rows.Next() {
		var student, class value.ID
		if err := rows.Scan(&student, &class); err != nil {
			return nil, fmt.Errorf("scan closing class: %w", err)
		}
		out[student] = class
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read closing classes: %w", err)
	}
	return out, nil
}

func (w *rolloverTx) idSet(ctx context.Context, sql string, args ...any) (map[value.ID]bool, error) {
	rows, err := w.tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("read placed pupils: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return nil, fmt.Errorf("collect placed pupils: %w", err)
	}
	out := make(map[value.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (w *rolloverTx) CopyClass(ctx context.Context, g domain.ClassGroup) error {
	return w.store.saveAndAudit(ctx, w.q, domain.ClassGroup{}, g, w.subject(ctx), true)
}

func (*rolloverTx) subject(ctx context.Context) string {
	scope, _ := tenancy.From(ctx)
	return scope.Subject
}

func (w *rolloverTx) Create(ctx context.Context, p domain.RolloverPlan) error {
	tag, err := w.tx.Exec(ctx, `INSERT INTO rollover_plan(id,source_year_id,target_year_id,editor,created_at) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(unit_id,source_year_id) DO NOTHING`, p.ID, p.Source, p.Target, p.Editor, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert rollover: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrRolloverExists
	}
	return recordSetup(ctx, w.trail, w.q, "roster.rollover", "create", p.ID, nil, planFields(p))
}

func planFields(p domain.RolloverPlan) map[string]string {
	return map[string]string{"sourceYearId": p.Source.String(), "targetYearId": p.Target.String(), "status": p.Status}
}

func (w *rolloverTx) Decide(ctx context.Context, plan value.ID, decisions []domain.RolloverDecision) error {
	batch := &pgx.Batch{}
	for _, d := range decisions {
		batch.Queue(`INSERT INTO rollover_decision(plan_id,student_id,source_class_id,outcome,target_class_id,reason,decision_ref,graduates_on)
 VALUES($1,$2,$3,$4,$5,nullif($6,''),nullif($7,''),$8)
 ON CONFLICT(unit_id,plan_id,student_id) DO UPDATE SET source_class_id=excluded.source_class_id,outcome=excluded.outcome,
 target_class_id=excluded.target_class_id,reason=excluded.reason,decision_ref=excluded.decision_ref,graduates_on=excluded.graduates_on,updated_at=now()`,
			plan, d.Student, d.Source, string(d.Outcome), d.Target, d.Reason, d.Reference, d.GraduatesOn)
	}
	if err := w.tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("save rollover decisions: %w", err)
	}
	return nil
}

func (w *rolloverTx) Save(ctx context.Context, r domain.Rollover, previous int32, action string) error {
	p := r.RolloverPlan
	// Preserve old decisions for audit, but keep only the approved cohort in locked history.
	// The plan and its decisions become immutable together in this transaction.
	if p.Status == "locked" {
		approved := make([]value.ID, len(r.Pupils))
		for i, pupil := range r.Pupils {
			approved[i] = pupil.Student
		}
		if _, err := w.tx.Exec(ctx, `UPDATE rollover_decision SET excluded_at_lock=true
 WHERE unit_id=tenancy.current_unit() AND plan_id=$1 AND NOT (student_id=ANY($2::uuid[]))`, p.ID, approved); err != nil {
			return fmt.Errorf("freeze rollover cohort: %w", err)
		}
	}
	var before string
	err := w.tx.QueryRow(ctx, `UPDATE rollover_plan n SET status=$3,editor=$4,submitter=nullif($5,''),digest=$6,approval_ref=nullif($7,''),
 first_submitted_at=$8,locked_at=$9,version=$10 FROM rollover_plan o
 WHERE n.unit_id=tenancy.current_unit() AND n.id=$1 AND n.version=$2 AND (o.unit_id,o.id)=(n.unit_id,n.id) RETURNING o.status`,
		p.ID, previous, p.Status, p.Editor, p.Submitter, p.Digest, p.Approval, p.Submitted, p.LockedAt, p.Version).Scan(&before)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrVersionMismatch
	}
	if err != nil {
		return fmt.Errorf("save rollover: %w", err)
	}
	old := p
	old.Status = before
	return recordSetup(ctx, w.trail, w.q, "roster.rollover", action, p.ID, planFields(old), planFields(p))
}

func (w *rolloverTx) Money(ctx context.Context, r domain.Rollover) ([]domain.RolloverCheck, error) {
	graduates, staying := r.Leaving()
	return w.store.Checks(ctx, w.tx, students(graduates), students(staying))
}

func students(decisions []domain.RolloverDecision) []value.ID {
	out := make([]value.ID, len(decisions))
	for i, d := range decisions {
		out[i] = d.Student
	}
	return out
}

// Graduate records the graduations and ends the placements now, before the year closes. The status event that follows
// finds nothing left to end.
func (w *rolloverTx) Graduate(ctx context.Context, graduates []domain.RolloverDecision) error {
	if len(graduates) == 0 {
		return nil
	}
	in := make([]people.Graduation, len(graduates))
	for i, d := range graduates {
		in[i] = people.Graduation{StudentID: d.Student, On: *d.GraduatesOn}
	}
	entries, err := w.store.People.GraduateStudents(ctx, w.tx, in)
	if err != nil {
		return fmt.Errorf("graduate students: %w", err)
	}
	unit := w.unit
	for i, entry := range entries {
		p := people.StudentStatusChangedV1{UnitID: unit, StudentID: in[i].StudentID, Event: "graduated", EffectiveOn: in[i].On, StatusEntryID: entry}
		found, err := affectedEnrolments(ctx, w.tx, p)
		if err != nil {
			return err
		}
		for _, a := range found {
			r, err := loadEnrolment(ctx, w.q, a.ID)
			if err != nil {
				return err
			}
			r.Group = a.Group
			if err := w.store.leave(ctx, w.q, r, a, p); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *rolloverTx) Place(ctx context.Context, semester domain.Semester, staying []domain.RolloverDecision) error {
	for _, d := range staying {
		r := domain.Enrolment{ID: value.NewID(), Student: d.Student, Semester: semester.ID, Group: *d.Target, From: semester.Period.Start, Version: 1}
		tag, err := w.tx.Exec(ctx, `INSERT INTO enrolment(id,student_id,semester_id) VALUES ($1,$2,$3)
 ON CONFLICT(unit_id,student_id,semester_id) DO NOTHING`, r.ID, r.Student, r.Semester)
		if err != nil {
			return fmt.Errorf("insert enrolment: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrAlreadyEnrolled
		}
		if err := w.store.place(ctx, w.q, r, value.ID{}, "enrolled", nil, ""); err != nil {
			return err
		}
	}
	return nil
}

func (w *rolloverTx) Unplaced(ctx context.Context, from, to domain.Semester) ([]domain.RolloverDecision, error) {
	active, err := w.store.People.StudentsForRollover(ctx, w.tx, nil)
	if err != nil {
		return nil, fmt.Errorf("read active pupils: %w", err)
	}
	classes, err := w.classAtEnd(ctx, from)
	if err != nil {
		return nil, err
	}
	// An enrolment that ended or was cancelled in the new semester is also left alone.
	placed, err := w.idSet(ctx, `SELECT student_id FROM enrolment WHERE unit_id=$1 AND semester_id=$2`, w.unit, to.ID)
	if err != nil {
		return nil, err
	}
	archived, err := w.idSet(ctx, `SELECT id FROM class_group WHERE unit_id=$1 AND archived_at IS NOT NULL`, w.unit)
	if err != nil {
		return nil, err
	}
	var out []domain.RolloverDecision
	for _, s := range active {
		if class, ok := classes[s.ID]; ok && !placed[s.ID] && !archived[class] {
			out = append(out, domain.RolloverDecision{Student: s.ID, Target: &class})
		}
	}
	return out, nil
}
