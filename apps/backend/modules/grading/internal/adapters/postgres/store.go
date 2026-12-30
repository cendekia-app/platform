// Package postgres keeps scores and report cards under the caller's tenant scope.
package postgres

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Tx    pgx.Tx
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx pgx.Tx
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	if s.Tx != nil {
		return fn(session{s, s.Tx})
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
	if err != nil {
		return fmt.Errorf("grading transaction: %w", err)
	}
	return nil
}

func failed(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),tenancy.family_unit(),(tenancy.readable_units())[1]))"

func (s session) exec(ctx context.Context, what, query string, args ...any) error {
	_, err := s.tx.Exec(ctx, query, args...)
	return failed(what, err)
}

// each runs a query and calls fn after scanning every row into dest.
func (s session) each(ctx context.Context, what, query string, args, dest []any, fn func() error) error {
	rows, err := s.tx.Query(ctx, query, args...)
	if err != nil {
		return failed(what, err)
	}
	_, err = pgx.ForEachRow(rows, dest, fn)
	return failed(what, err)
}

func (s session) Hold(ctx context.Context, class, semester value.ID) error {
	// The class may have no row to lock yet.
	return s.exec(ctx, "hold class reports", `SELECT pg_advisory_xact_lock(hashtextextended('grading.class_report'||tenancy.current_unit()::text||$1::text||$2::text,0))`, class, semester)
}

func (s session) Books(ctx context.Context, semester value.ID, teaching []value.ID) (map[value.ID]d.Book, error) {
	out, at := map[value.ID]d.Book{}, map[value.ID]value.ID{}
	var b d.Book
	err := s.each(ctx, "read gradebooks", `SELECT id,teaching_id,semester_id,class_group_id,method,passing,status,reason,version,submitted_at
 FROM grading.gradebook WHERE unit_id=`+readable+` AND semester_id=$1 AND teaching_id=ANY($2::uuid[])`, []any{semester, teaching},
		[]any{&b.ID, &b.Teaching, &b.Semester, &b.Class, &b.Plan.Method, &b.Plan.Passing, &b.Status, &b.Reason, &b.Version, &b.SubmittedAt}, func() error {
			out[b.Teaching], at[b.ID] = b, b.Teaching
			return nil
		})
	if err != nil || len(out) == 0 {
		return out, err
	}
	var x d.Assessment
	var book value.ID
	err = s.each(ctx, "read assessments", `SELECT gradebook_id,id,title,topic,kind,weight,source_id FROM grading.assessment
 WHERE unit_id=`+readable+` AND gradebook_id=ANY($1::uuid[]) ORDER BY gradebook_id,position,id`, []any{slices.Collect(maps.Keys(at))},
		[]any{&book, &x.ID, &x.Title, &x.Topic, &x.Kind, &x.Weight, &x.Source}, func() error {
			b := out[at[book]]
			b.Plan.Assessments = append(b.Plan.Assessments, x)
			out[at[book]] = b
			return nil
		})
	return out, err
}

func (s session) SaveBook(ctx context.Context, b *d.Book, by d.Person) error {
	var who *value.ID
	var at *time.Time
	if b.Status == d.Submitted {
		who, at = &by.Account, &by.At
	}
	if b.Version == 0 {
		b.ID = value.NewID()
	}
	return failed("save gradebook", s.tx.QueryRow(ctx, `INSERT INTO grading.gradebook(id,teaching_id,semester_id,class_group_id,method,passing,status,reason,submitted_by,submitted_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,teaching_id,semester_id) DO UPDATE SET method=excluded.method,passing=excluded.passing,
 status=excluded.status,reason=excluded.reason,submitted_by=excluded.submitted_by,submitted_at=excluded.submitted_at,version=grading.gradebook.version+1 RETURNING version`,
		b.ID, b.Teaching, b.Semester, b.Class, b.Plan.Method, b.Plan.Passing, b.Status, b.Reason, who, at).Scan(&b.Version))
}

func (s session) SavePlan(ctx context.Context, b d.Book) error {
	n := len(b.Plan.Assessments)
	ids, titles, topics, kinds, weights, sources := make([]value.ID, n), make([]string, n), make([]string, n), make([]string, n), make([]int32, n), make([]*value.ID, n)
	for i, x := range b.Plan.Assessments {
		ids[i], titles[i], topics[i], kinds[i], weights[i], sources[i] = x.ID, x.Title, x.Topic, x.Kind, x.Weight, x.Source
	}
	if err := s.exec(ctx, "remove rubrics of assessments", `DELETE FROM grading.rubric_use WHERE unit_id=tenancy.current_unit() AND kind='assessment'
 AND work_id IN (SELECT id FROM grading.assessment WHERE unit_id=tenancy.current_unit() AND gradebook_id=$1 AND id<>ALL($2::uuid[]))`, b.ID, ids); err != nil {
		return err
	}
	if err := s.exec(ctx, "remove assessments", `DELETE FROM grading.assessment WHERE unit_id=tenancy.current_unit() AND gradebook_id=$1 AND id<>ALL($2::uuid[])`, b.ID, ids); err != nil {
		return err
	}
	return s.exec(ctx, "save assessments", `INSERT INTO grading.assessment(id,gradebook_id,title,topic,kind,weight,source_id,position)
 SELECT i,$1,t,o,k,w,s,n FROM unnest($2::uuid[],$3::text[],$4::text[],$5::text[],$6::int[],$7::uuid[]) WITH ORDINALITY AS x(i,t,o,k,w,s,n)
 ON CONFLICT (id) DO UPDATE SET title=excluded.title,topic=excluded.topic,kind=excluded.kind,weight=excluded.weight,position=excluded.position`,
		b.ID, ids, titles, topics, kinds, weights, sources)
}

func (s session) Results(ctx context.Context, book value.ID) (a.Results, error) {
	out := a.Results{Marks: map[value.ID]map[value.ID]d.Mark{}, Texts: map[value.ID]string{}}
	var m d.Mark
	err := s.each(ctx, "read scores", `SELECT s.student_id,s.assessment_id,s.score,s.remedial,s.excused FROM grading.score s
 JOIN grading.assessment a ON (a.unit_id,a.id)=(s.unit_id,s.assessment_id) WHERE a.unit_id=`+readable+` AND a.gradebook_id=$1`, []any{book},
		[]any{&m.Student, &m.Assessment, &m.Score, &m.Remedial, &m.Excused}, func() error {
			if out.Marks[m.Student] == nil {
				out.Marks[m.Student] = map[value.ID]d.Mark{}
			}
			out.Marks[m.Student][m.Assessment] = m
			return nil
		})
	if err != nil {
		return out, err
	}
	var student value.ID
	var text string
	err = s.each(ctx, "read descriptions", `SELECT student_id,description FROM grading.result WHERE unit_id=`+readable+` AND gradebook_id=$1`, []any{book},
		[]any{&student, &text}, func() error { out.Texts[student] = text; return nil })
	return out, err
}

func (s session) SaveMarks(ctx context.Context, book value.ID, marks []d.Mark, texts map[value.ID]string) error {
	for _, m := range marks {
		var err error
		if m.Empty() {
			err = s.exec(ctx, "clear score", `DELETE FROM grading.score WHERE unit_id=tenancy.current_unit() AND assessment_id=$1 AND student_id=$2`, m.Assessment, m.Student)
		} else {
			err = s.exec(ctx, "save score", `INSERT INTO grading.score(assessment_id,student_id,score,remedial,excused) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,assessment_id,student_id) DO UPDATE SET score=excluded.score,remedial=excluded.remedial,excused=excluded.excused`, m.Assessment, m.Student, m.Score, m.Remedial, m.Excused)
		}
		if err != nil {
			return err
		}
	}
	for student, text := range texts {
		var err error
		if text == "" {
			err = s.exec(ctx, "clear description", `DELETE FROM grading.result WHERE unit_id=tenancy.current_unit() AND gradebook_id=$1 AND student_id=$2`, book, student)
		} else {
			err = s.exec(ctx, "save description", `INSERT INTO grading.result(gradebook_id,student_id,description) VALUES($1,$2,$3)
 ON CONFLICT (unit_id,gradebook_id,student_id) DO UPDATE SET description=excluded.description`, book, student, text)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s session) Reports(ctx context.Context, semester value.ID) (map[value.ID]d.Report, error) {
	out := map[value.ID]d.Report{}
	var r d.Report
	err := s.each(ctx, "read class reports", `SELECT id,class_group_id,semester_id,status,reason,version,submitted_at,published_at FROM grading.class_report
 WHERE unit_id=`+readable+` AND semester_id=$1`, []any{semester},
		[]any{&r.ID, &r.Class, &r.Semester, &r.Status, &r.Reason, &r.Version, &r.SubmittedAt, &r.PublishedAt}, func() error {
			out[r.Class] = r
			return nil
		})
	return out, err
}

func (s session) SaveReport(ctx context.Context, r *d.Report, by d.Person) error {
	if r.Version == 0 {
		// The first write is always the homeroom teacher filling in a draft.
		r.ID, r.Version = value.NewID(), 1
		return s.exec(ctx, "add class report", `INSERT INTO grading.class_report(id,class_group_id,semester_id) VALUES($1,$2,$3)`, r.ID, r.Class, r.Semester)
	}
	return failed("save class report", s.tx.QueryRow(ctx, `UPDATE grading.class_report SET status=$2,reason=$3,version=version+1,
 submitted_by=CASE $2 WHEN 'submitted' THEN $4::uuid WHEN 'published' THEN submitted_by END,
 submitted_at=CASE $2 WHEN 'submitted' THEN $5::timestamptz WHEN 'published' THEN submitted_at END,
 published_by=CASE $2 WHEN 'published' THEN $4::uuid END,published_at=CASE $2 WHEN 'published' THEN $5::timestamptz END
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, r.ID, r.Status, r.Reason, by.Account, by.At).Scan(&r.Version))
}

func (s session) Entries(ctx context.Context, report value.ID) (map[value.ID]d.Entry, error) {
	rows, err := s.tx.Query(ctx, `SELECT student_id,sick,excused,unexcused,note,cocurricular,activities,height,weight,conduct,diligence,cleanliness FROM grading.pupil_report
 WHERE unit_id=`+readable+` AND class_report_id=$1`, report)
	if err != nil {
		return nil, failed("read report entries", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Entry, error) {
		var e d.Entry
		err := row.Scan(&e.Student, &e.Sick, &e.Excused, &e.Unexcused, &e.Note, &e.Cocurricular, &e.Activities, &e.Height, &e.Weight, &e.Conduct, &e.Diligence, &e.Cleanliness)
		return e, failed("scan report entry", err)
	})
	out := make(map[value.ID]d.Entry, len(list))
	for _, e := range list {
		out[e.Student] = e
	}
	return out, failed("read report entries", err)
}

func (s session) SaveEntries(ctx context.Context, report value.ID, entries []d.Entry) error {
	for _, e := range entries {
		activities, err := json.Marshal(append([]d.Activity{}, e.Activities...))
		if err != nil {
			return failed("save report entry", err)
		}
		if err := s.exec(ctx, "save report entry", `INSERT INTO grading.pupil_report(class_report_id,student_id,sick,excused,unexcused,note,cocurricular,activities,height,weight,conduct,diligence,cleanliness)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (unit_id,class_report_id,student_id) DO UPDATE SET sick=excluded.sick,excused=excluded.excused,
 unexcused=excluded.unexcused,note=excluded.note,cocurricular=excluded.cocurricular,activities=excluded.activities,height=excluded.height,weight=excluded.weight,
 conduct=excluded.conduct,diligence=excluded.diligence,cleanliness=excluded.cleanliness`,
			report, e.Student, e.Sick, e.Excused, e.Unexcused, e.Note, e.Cocurricular, activities, e.Height, e.Weight, e.Conduct, e.Diligence, e.Cleanliness); err != nil {
			return err
		}
	}
	return nil
}

const cardsQuery = ` student_id,semester_id,class_group_id,revision,issued_on,content FROM grading.report_card WHERE unit_id=` + readable

// cards reads the latest card of each pupil and semester.
func (s session) cards(ctx context.Context, where string, args ...any) ([]d.Card, error) {
	return s.issued(ctx, `SELECT DISTINCT ON (student_id,semester_id)`+cardsQuery+` AND `+where+` ORDER BY student_id,semester_id,revision DESC`, args...)
}

func (s session) Revisions(ctx context.Context, student, semester value.ID) ([]d.Card, error) {
	return s.issued(ctx, `SELECT`+cardsQuery+` AND student_id=$1 AND semester_id=$2 ORDER BY revision DESC`, student, semester)
}

func (s session) issued(ctx context.Context, query string, args ...any) ([]d.Card, error) {
	rows, err := s.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, failed("read report cards", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Card, error) {
		var c d.Card
		err := row.Scan(&c.Student, &c.Semester, &c.Class, &c.Revision, &c.IssuedOn, &c.Content)
		return c, failed("scan report card", err)
	})
	return out, failed("read report cards", err)
}

func (s session) Cards(ctx context.Context, class, semester value.ID) (map[value.ID]d.Card, error) {
	list, err := s.cards(ctx, `class_group_id=$1 AND semester_id=$2`, class, semester)
	out := make(map[value.ID]d.Card, len(list))
	for _, c := range list {
		out[c.Student] = c
	}
	return out, err
}

func (s session) PupilCards(ctx context.Context, student value.ID) ([]d.Card, error) {
	return s.IssuedCards(ctx, []value.ID{student})
}

func (s session) IssuedCards(ctx context.Context, students []value.ID) ([]d.Card, error) {
	out, err := s.cards(ctx, `student_id=ANY($1)`, students)
	slices.SortFunc(out, func(x, y d.Card) int {
		return cmp.Or(cmp.Compare(y.Content.SchoolYear, x.Content.SchoolYear), cmp.Compare(y.Content.Semester, x.Content.Semester))
	})
	return out, err
}

func (s session) LatestRevision(ctx context.Context, student, semester value.ID) (int32, error) {
	var last int32
	err := s.tx.QueryRow(ctx, `SELECT coalesce(max(revision),0) FROM grading.report_card WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND semester_id=$2`, student, semester).Scan(&last)
	return last, failed("read revision", err)
}

func (s session) Issue(ctx context.Context, cards []d.Card, by d.Person) error {
	for _, c := range cards {
		content, err := json.Marshal(c.Content)
		if err != nil {
			return failed("issue report card", err)
		}
		if err := s.exec(ctx, "issue report card", `INSERT INTO grading.report_card(id,student_id,semester_id,class_group_id,revision,issued_on,issued_by,issued_at,content)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, value.NewID(), c.Student, c.Semester, c.Class, c.Revision, c.IssuedOn, by.Account, by.At, content); err != nil {
			return err
		}
	}
	return nil
}

func (s session) Record(ctx context.Context, c a.Change) error {
	e := audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID}
	for _, field := range slices.Sorted(maps.Keys(c.Fields)) {
		v, err := json.Marshal(c.Fields[field])
		if err != nil {
			return fmt.Errorf("audit grading: %w", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: field, New: v})
	}
	return failed("audit grading", s.Audit.Record(ctx, s.tx, e))
}

// Unreported counts pupils of a unit that keeps scores here who got no report card in the last four months: the second
// semester of a year that is being closed.
func Unreported(ctx context.Context, tx pgx.Tx, pupils []value.ID) (int32, error) {
	var n int32
	err := tx.QueryRow(ctx, `SELECT count(*)::int FROM unnest($1::uuid[]) AS p(id)
 WHERE EXISTS (SELECT 1 FROM grading.gradebook WHERE unit_id=tenancy.current_unit())
 AND NOT EXISTS (SELECT 1 FROM grading.report_card c WHERE c.unit_id=tenancy.current_unit() AND c.student_id=p.id AND c.issued_at>now()-interval '4 months')`, pupils).Scan(&n)
	return n, failed("count pupils without a report", err)
}
