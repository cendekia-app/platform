package domain_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// school is a year with grades X to XIII, a class pair in X and XI, and one class in XII and XIII.
type rolloverSchool struct {
	domain.Rollover
	class map[string]value.ID
}

func newRolloverSchool(t *testing.T) rolloverSchool {
	t.Helper()
	from := ac001Year(t)
	from.Status = domain.Active
	to, err := domain.NextSchoolYear(from)
	if err != nil {
		t.Fatal(err)
	}
	s := rolloverSchool{class: map[string]value.ID{}}
	s.Source, s.Target, s.SourceYear, s.TargetYear = from.ID, to.ID, from, to
	s.Status, s.Decisions = "draft", map[value.ID]domain.RolloverDecision{}
	for i, code := range []string{"x", "xi", "xii", "xiii"} {
		s.Grades = append(s.Grades, domain.GradeLevel{ID: value.NewID(), Code: code, Name: "Kelas " + []string{"X", "XI", "XII", "XIII"}[i], Position: int32(i + 1)})
	}
	add := func(grade int, name string) {
		staff := value.NewID()
		g := domain.ClassGroup{ID: value.NewID(), SchoolYearID: from.ID, GradeLevelID: s.Grades[grade].ID, Name: name, History: []domain.HomeroomAssignment{{StaffID: &staff, EffectiveFrom: from.Period.Start}}}
		next := domain.CopyClass(g, from, to)
		s.Classes = append(s.Classes, g, next)
		s.class["old "+name], s.class["new "+name] = g.ID, next.ID
	}
	add(0, "X A")
	add(0, "X B")
	add(1, "XI A")
	add(1, "XI-B")
	add(2, "XII")
	add(3, "XIII")
	return s
}

func (s *rolloverSchool) pupil(class string) value.ID {
	p := domain.RolloverPupil{Student: value.NewID()}
	if id, ok := s.class["old "+class]; ok {
		p.Class = &id
	}
	s.Pupils = append(s.Pupils, p)
	return p.Student
}

func (s *rolloverSchool) accept(decisions []domain.RolloverDecision) {
	for _, d := range decisions {
		s.Decisions[d.Student] = d
	}
}

func TestNextSchoolYear(t *testing.T) {
	t.Parallel()
	from := ac001Year(t)
	to, err := domain.NextSchoolYear(from)
	if err != nil {
		t.Fatal(err)
	}
	if to.Name != "2027/2028" || to.Period != period(t, "2027-07-01", "2028-06-30") || to.Status != domain.Planned {
		t.Fatalf("got %s %v", to.Name, to.Period)
	}
	for i, s := range to.Semesters {
		if !to.Period.Contains(s.Period.Start) || !to.Period.Contains(s.Period.End) {
			t.Errorf("semester %d leaves the year: %v", i+1, s.Period)
		}
	}
}

func TestProposeKeepsTheSection(t *testing.T) {
	t.Parallel()
	s := newRolloverSchool(t)
	a, b, only, last, none := s.pupil("X A"), s.pupil("X B"), s.pupil("XI A"), s.pupil("XII"), s.pupil("")
	s.accept(s.Propose())
	for student, class := range map[value.ID]string{a: "new XI A", b: "new XI-B", only: "new XII"} {
		d, ok := s.Decisions[student]
		if !ok || d.Outcome != domain.Promote || *d.Target != s.class[class] {
			t.Errorf("%s: got %+v", class, d)
		}
	}
	for _, student := range []value.ID{last, none} {
		if d, ok := s.Decisions[student]; ok {
			t.Errorf("proposed %+v, want the school to decide", d)
		}
	}
}

func TestDecideFitsEveryPupilOrNone(t *testing.T) {
	t.Parallel()
	s := newRolloverSchool(t)
	x, _, twelfth, thirteenth, none := s.pupil("X A"), s.pupil("X A"), s.pupil("XII"), s.pupil("XIII"), s.pupil("")
	today, done := day(t, "2027-06-20"), day(t, "2027-06-10")
	graduate := domain.RolloverDecision{Outcome: domain.Graduate, Reference: "SK-1", GraduatesOn: &done}
	to := func(o domain.Outcome, class string) domain.RolloverDecision {
		id := s.class[class]
		return domain.RolloverDecision{Outcome: o, Target: &id}
	}
	repeat := to(domain.Repeat, "new X B")
	repeat.Reason, repeat.Reference = "attendance", "Rapat 12"
	future, outside := graduate, graduate
	future.GraduatesOn, outside.GraduatesOn = new(day(t, "2027-06-25")), new(day(t, "2026-06-01"))
	for name, tc := range map[string]struct {
		students []value.ID
		d        domain.RolloverDecision
		ok       bool
	}{
		"promote":                  {[]value.ID{x}, to(domain.Promote, "new XI A"), true},
		"promote two grades":       {[]value.ID{x}, to(domain.Promote, "new XII"), false},
		"promote into this year":   {[]value.ID{x}, to(domain.Promote, "old XI A"), false},
		"promote with one outside": {[]value.ID{x, twelfth}, to(domain.Promote, "new XI A"), false},
		"unknown pupil":            {[]value.ID{x, value.NewID()}, to(domain.Promote, "new XI A"), false},
		"repeat":                   {[]value.ID{x}, repeat, true},
		"repeat without reason":    {[]value.ID{x}, to(domain.Repeat, "new X B"), false},
		"graduate too low":         {[]value.ID{x}, graduate, false},
		"graduate XII":             {[]value.ID{twelfth}, graduate, true},
		"XII goes on to XIII":      {[]value.ID{twelfth}, to(domain.Promote, "new XIII"), true},
		"graduate XIII":            {[]value.ID{thirteenth}, graduate, true},
		"graduate later":           {[]value.ID{thirteenth}, future, false},
		"graduate before the year": {[]value.ID{thirteenth}, outside, false},
		"place without a class":    {[]value.ID{none}, to(domain.Promote, "new X A"), true},
		"graduate without a class": {[]value.ID{none}, graduate, false},
		"nobody":                   {nil, graduate, false},
	} {
		got, err := s.Decide(tc.students, nil, tc.d, today)
		if tc.ok != (err == nil) || !tc.ok && !errors.Is(err, domain.ErrRolloverDecision) {
			t.Errorf("%s: %v", name, err)
		}
		if tc.ok && len(got) != len(tc.students) {
			t.Errorf("%s: decided %d", name, len(got))
		}
	}
	class := s.class["old X A"]
	if got, err := s.Decide(nil, &class, to(domain.Promote, "new XI A"), today); err != nil || len(got) != 2 {
		t.Errorf("whole class: %d, %v", len(got), err)
	}
	s.Status = "locked"
	if _, err := s.Decide(nil, &class, repeat, today); !errors.Is(err, domain.ErrRolloverLocked) {
		t.Errorf("locked: %v", err)
	}
}

func TestGraduationIsNotBeforeThePupilJoined(t *testing.T) {
	t.Parallel()
	s := newRolloverSchool(t)
	id := s.pupil("XII")
	on := s.SourceYear.Period.Start.AddDays(100)
	graduate := domain.RolloverDecision{Outcome: domain.Graduate, Reference: "SK-1", GraduatesOn: &on}
	s.Pupils[0].Since = on.AddDays(1)
	var field *domain.FieldError
	if _, err := s.Decide([]value.ID{id}, nil, graduate, s.SourceYear.Period.End); !errors.As(err, &field) || field.Location != "body.graduatesOn" {
		t.Fatalf("a graduation before the pupil joined: %v", err)
	}
	s.Pupils[0].Since = on
	decided, err := s.Decide([]value.ID{id}, nil, graduate, s.SourceYear.Period.End)
	if err != nil {
		t.Fatal(err)
	}
	s.accept(decided)
	if _, ok := s.Decision(s.Pupils[0]); !ok {
		t.Fatal("the decision does not stand")
	}
	// The pupil left and came back after the date, so the school decides again.
	s.Pupils[0].Since = on.AddDays(1)
	if _, ok := s.Decision(s.Pupils[0]); ok {
		t.Fatal("the decision outlives the pupil's return")
	}
}

func TestRolloverChecks(t *testing.T) {
	t.Parallel()
	s := newRolloverSchool(t)
	moved, _ := s.pupil("X A"), s.pupil("X A")
	s.pupil("")
	s.accept(s.Propose())
	want := func(checks []domain.RolloverCheck, codes map[string]int32) {
		t.Helper()
		if len(checks) != len(codes) {
			t.Fatalf("got %+v, want %v", checks, codes)
		}
		for _, c := range checks {
			if codes[c.Code] != c.Count {
				t.Errorf("%s = %d, want %d", c.Code, c.Count, codes[c.Code])
			}
		}
	}
	want(s.Checks(nil), map[string]int32{"undecided": 1})
	before, err := s.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}

	// A pupil who changes class needs a new decision, and the agreed plan no longer matches.
	other := s.class["old X B"]
	s.Pupils[0].Class = &other
	want(s.Checks(nil), map[string]int32{"undecided": 2})
	if after, err := s.Fingerprint(); err != nil || bytes.Equal(before, after) {
		t.Error("fingerprint ignores a class change")
	}
	s.accept([]domain.RolloverDecision{{Student: moved, Source: &other, Outcome: domain.Promote, Target: new(s.class["new XI A"])}})

	unavailable := map[value.ID]bool{}
	for i, g := range s.Classes {
		if g.ID == s.class["new XI A"] {
			s.Classes[i].Capacity = new(int32(1))
			unavailable[*g.History[0].StaffID] = true
		}
	}
	checks := s.Checks(unavailable)
	want(checks, map[string]int32{"undecided": 1, "teacher_invalid": 1, "over_capacity": 1})
	if !domain.Blocked(checks, true) {
		t.Error("a blocker was acknowledged away")
	}
	warning := []domain.RolloverCheck{{Code: "over_capacity", Severity: domain.Warning, Count: 1}}
	if domain.Blocked(warning, true) || !domain.Blocked(warning, false) {
		t.Error("a warning needs exactly an acknowledgement")
	}
}

func TestRolloverOpensAfterReviewAndTheFirstDay(t *testing.T) {
	t.Parallel()
	s := newRolloverSchool(t)
	first := time.Date(2027, 6, 30, 17, 0, 0, 0, time.UTC) // 1 July 00:00 in Jakarta
	early, late := first.Add(-10*24*time.Hour), first.Add(-time.Hour)
	for submitted, want := range map[time.Time]time.Time{early: first, late: late.Add(domain.RolloverReview)} {
		s.Submitted = &submitted
		if got := s.OpensAt(); !got.Equal(want) {
			t.Errorf("submitted %v opens %v, want %v", submitted, got, want)
		}
	}
}

func TestContinuable(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	second := y.Semesters[1]
	y.Status = domain.Active
	for _, tc := range []struct {
		semester value.ID
		today    domain.Day
		want     error
	}{
		{second.ID, second.Period.Start.AddDays(-31), nil},
		{second.ID, second.Period.End, nil},
		{second.ID, second.Period.Start.AddDays(-32), domain.ErrNotContinuable},
		{y.Semesters[0].ID, second.Period.Start, domain.ErrNotContinuable},
	} {
		if err := y.Continuable(tc.semester, tc.today); !errors.Is(err, tc.want) {
			t.Errorf("%v: %v, want %v", tc.today, err, tc.want)
		}
	}
	y.Status = domain.Closed
	if err := y.Continuable(second.ID, second.Period.Start); !errors.Is(err, domain.ErrSchoolYearClosed) {
		t.Errorf("closed: %v", err)
	}
}
