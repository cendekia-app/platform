package postgres

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	a "github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func rejectImport(n int32, col, code string) people.RowOutcome {
	message := map[string]string{"reference-not-found": "Data rujukan tidak ditemukan di file ini atau di Cendekia.", "duplicate-in-file": "Data yang sama muncul lebih dari sekali di file ini.", "rule-violation": "Periksa kembali data rombel dan tanggal penempatan."}
	return people.RowOutcome{Row: n, Action: "rejected", Issues: []people.RowIssue{{Column: col, Severity: "error", Code: code, Message: message[code]}}}
}

func (s *EnrolmentStore) ImportClassGroups(ctx context.Context, tx pgx.Tx, rows []a.ClassGroupRow) ([]people.RowOutcome, error) {
	scope, e := rosterImportScope(ctx, tx)
	if e != nil {
		return nil, e
	}
	q := New(tx)
	if e := lockGroups(ctx, q, scope.Unit); e != nil {
		return nil, e
	}
	state, e := s.readGroups(ctx, q, scope.Unit)
	if e != nil {
		return nil, e
	}
	state.Grades, e = readGrades(ctx, q, scope.Unit, false)
	if e != nil {
		return nil, e
	}
	counts := map[string]int{}
	key := func(r a.ClassGroupRow) string {
		return r.SchoolYearName + "/" + strings.ToLower(strings.TrimSpace(r.Name))
	}
	for _, r := range rows {
		counts[key(r)]++
	}
	out := make([]people.RowOutcome, len(rows))
	for i, r := range rows {
		if counts[key(r)] > 1 {
			out[i] = rejectImport(r.Row, "Nama Rombel", "duplicate-in-file")
			continue
		}
		o, e := s.importGroup(ctx, q, state, r, scope.Subject)
		if e != nil {
			return nil, e
		}
		out[i] = o
	}
	return out, nil
}

func (s *EnrolmentStore) importGroup(ctx context.Context, q *Queries, state a.GroupState, r a.ClassGroupRow, subject string) (people.RowOutcome, error) {
	var year domain.SchoolYear
	var grade domain.GradeLevel
	for _, y := range state.Years {
		if y.Name == r.SchoolYearName {
			year = y
		}
	}
	for _, g := range state.Grades {
		if matchesGrade(g, r.GradeLevel) {
			grade = g
		}
	}
	if year.ID == (value.ID{}) || year.Status == domain.Closed {
		return rejectImport(r.Row, "Tahun Ajaran", "reference-not-found"), nil
	}
	if grade.ID == (value.ID{}) {
		return rejectImport(r.Row, "Tingkat", "reference-not-found"), nil
	}
	if r.HomeroomIdentifier != "" && r.Teacher == (value.ID{}) {
		return rejectImport(r.Row, "Wali Kelas", "reference-not-found"), nil
	}
	old := domain.ClassGroup{ID: value.NewID(), SchoolYearID: year.ID}
	if r.ProposedID != (value.ID{}) {
		old.ID = r.ProposedID
	}
	for _, g := range state.Groups {
		if g.SchoolYearID == year.ID && strings.EqualFold(r.Name, g.Name) {
			old = g
			break
		}
	}
	return s.writeImportGroup(ctx, q, r, old, grade, year, subject)
}

func (s *EnrolmentStore) writeImportGroup(ctx context.Context, q *Queries, r a.ClassGroupRow, old domain.ClassGroup, grade domain.GradeLevel, year domain.SchoolYear, subject string) (people.RowOutcome, error) {
	if r.Capacity == nil {
		r.Capacity = old.Capacity
	}
	g, e := old.Change(old.Version, domain.GroupDetails{Grade: grade, Name: r.Name, Capacity: r.Capacity}, nil)
	if e != nil {
		return groupIssue(r.Row, "Nama Rombel", e), nil
	}
	from := value.Today(s.clock)
	if from.Before(year.Period.Start) {
		from = year.Period.Start
	}
	current, ok := old.Homeroom(from)
	assign := r.Teacher != (value.ID{}) && (!ok || current.StaffID == nil || *current.StaffID != r.Teacher)
	if assign {
		g, e = g.Assign(year.Period, r.Teacher, from)
		if e != nil {
			return groupIssue(r.Row, "Wali Kelas", e), nil
		}
		g.Version = old.Version + 1
	}
	o := groupOutcome(r, old, g, assign)
	if o.Action == "unchanged" {
		return o, nil
	}
	if err := s.save(ctx, q, g, subject, assign); err != nil {
		return o, err
	}
	op, before, after := "update", groupFields(old), groupFields(g)
	if assign {
		maps.Copy(after, assignmentFields(g.History[len(g.History)-1]))
		if ok {
			maps.Copy(before, assignmentFields(current))
		}
	}
	if old.Version == 0 {
		op, before = "create", nil
	}
	return o, recordSetup(ctx, s.Audit, q, "roster.class_group", op, g.ID, before, after)
}

func groupIssue(n int32, col string, err error) people.RowOutcome {
	out := rejectImport(n, col, "rule-violation")
	var field *domain.FieldError
	if errors.As(err, &field) {
		if field.Location == "body.capacity" {
			out.Issues[0].Column = "Kapasitas"
		}
		out.Issues[0].Message = field.Message
	}
	return out
}

func groupOutcome(r a.ClassGroupRow, old, g domain.ClassGroup, assign bool) people.RowOutcome {
	o := people.RowOutcome{Row: r.Row, RecordID: &g.ID, Action: "created"}
	if old.Version != 0 {
		if old.GradeLevelID != g.GradeLevelID {
			o.ChangedFields = append(o.ChangedFields, "gradeLevel")
		}
		if old.Name != g.Name {
			o.ChangedFields = append(o.ChangedFields, "name")
		}
		if r.Capacity != nil && (old.Capacity == nil || *r.Capacity != *old.Capacity) {
			o.ChangedFields = append(o.ChangedFields, "capacity")
		}
		if assign {
			o.ChangedFields = append(o.ChangedFields, "homeroom")
		}
		o.Action = "unchanged"
		if len(o.ChangedFields) == 0 {
			return o
		}
		o.Action = "updated"
	}
	return o
}

func (s *EnrolmentStore) ImportPlacements(ctx context.Context, tx pgx.Tx, rows []a.PlacementRow) ([]people.RowOutcome, error) {
	scope, e := rosterImportScope(ctx, tx)
	if e != nil {
		return nil, e
	}
	q := New(tx)
	if e := lockGroups(ctx, q, scope.Unit); e != nil {
		return nil, e
	}
	out := make([]people.RowOutcome, len(rows))
	for i, r := range rows {
		o, e := s.importPlacement(ctx, q, r)
		if e != nil {
			return nil, e
		}
		out[i] = o
	}
	return out, nil
}

func (s *EnrolmentStore) importPlacement(ctx context.Context, q *Queries, r a.PlacementRow) (people.RowOutcome, error) {
	var group value.ID
	var start value.Date
	e := q.db.QueryRow(ctx, `SELECT g.id,s.starts_on FROM semester s JOIN class_group g ON g.school_year_id=s.school_year_id AND g.unit_id=s.unit_id
 JOIN school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id) AND y.status<>'closed'
 WHERE s.id=$1 AND lower(g.name)=lower($2) AND g.archived_at IS NULL`, r.SemesterID, r.ClassGroupName).Scan(&group, &start)
	if errors.Is(e, pgx.ErrNoRows) {
		return rejectImport(r.Row, "Rombel", "reference-not-found"), nil
	}
	if e != nil {
		return people.RowOutcome{}, fmt.Errorf("resolve class group: %w", e)
	}
	current := domain.Enrolment{ID: value.NewID(), Student: r.StudentID, Semester: r.SemesterID}
	var id value.ID
	e = q.db.QueryRow(ctx, `SELECT id FROM enrolment WHERE semester_id=$1 AND student_id=$2 FOR UPDATE`, r.SemesterID, r.StudentID).Scan(&id)
	if e == nil {
		current, e = loadEnrolment(ctx, q, id)
	}
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return people.RowOutcome{}, fmt.Errorf("resolve enrolment: %w", e)
	}
	return s.writeImportPlacement(ctx, q, r, current, group, start)
}

func (s *EnrolmentStore) writeImportPlacement(ctx context.Context, q *Queries, r a.PlacementRow, current domain.Enrolment, group value.ID, start value.Date) (people.RowOutcome, error) {
	today := value.Today(s.clock)
	o := people.RowOutcome{Row: r.Row, RecordID: &current.ID, Action: "created"}
	if current.Group == group {
		o.Action = "unchanged"
		return o, nil
	}
	o.ChangedFields = []string{"classGroup"}
	if current.Version > 0 {
		o.Action = "updated"
		o.Issues = []people.RowIssue{{Code: "class-change", Column: "Rombel", Severity: "warning", Message: "Siswa akan dipindahkan dari rombel lamanya."}}
		start = today
	}
	if !r.EffectiveFrom.IsZero() {
		start = r.EffectiveFrom
	}
	c := a.EnrolmentChange{ID: current.ID, Student: r.StudentID, Group: group, Semester: r.SemesterID, From: start, Version: current.Version}
	e := validatePlacement(ctx, q, c, current)
	switch {
	case errors.Is(e, domain.ErrPlacementDate), errors.Is(e, domain.ErrOutsideSemester):
		return groupIssue(r.Row, "Tanggal Masuk Rombel", e), nil
	case errors.Is(e, domain.ErrWrongYear), errors.Is(e, domain.ErrClassGroupArchived), errors.Is(e, domain.ErrNotFound):
		return groupIssue(r.Row, "Rombel", e), nil
	case e != nil:
		return people.RowOutcome{}, fmt.Errorf("check import placement: %w", e)
	case current.Ended != nil:
		return groupIssue(r.Row, "Rombel", nil), nil
	}
	_, e = s.apply(ctx, q, c, current, "active", today)
	return o, e
}

func rosterImportScope(ctx context.Context, tx pgx.Tx) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) {
		return scope, tenancy.ErrForbidden
	}
	if _, e := tx.Exec(ctx, "SET LOCAL search_path = roster"); e != nil {
		return scope, fmt.Errorf("select roster schema: %w", e)
	}
	return scope, nil
}
func matchesGrade(g domain.GradeLevel, label string) bool {
	return !g.Archived && (strings.EqualFold(g.Name, label) || strings.EqualFold(g.Code, label))
}
