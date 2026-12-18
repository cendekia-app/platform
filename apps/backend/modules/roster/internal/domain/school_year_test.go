package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func day(t *testing.T, s string) domain.Day {
	t.Helper()
	v, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	d, err := domain.ParseDay(v, "test")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func period(t *testing.T, start, end string) domain.Period {
	t.Helper()
	return domain.Period{Start: day(t, start), End: day(t, end)}
}

// year2026 is AC-001's school year: July to June, semesters July–December and January–June.
func year2026(t *testing.T) (string, domain.Period, []domain.SemesterInput) {
	t.Helper()
	return "2026/2027", period(t, "2026-07-01", "2027-06-30"), []domain.SemesterInput{
		{Number: 1, Period: period(t, "2026-07-01", "2026-12-31")},
		{Number: 2, Period: period(t, "2027-01-01", "2027-06-30")},
	}
}

func newYear(t *testing.T, name string, p domain.Period, semesters []domain.SemesterInput) domain.SchoolYear {
	t.Helper()
	y, err := domain.NewSchoolYear(name, p, semesters)
	if err != nil {
		t.Fatal(err)
	}
	return y
}

func ac001Year(t *testing.T) domain.SchoolYear {
	t.Helper()
	name, p, semesters := year2026(t)
	return newYear(t, name, p, semesters)
}

func wantField(t *testing.T, err error, location string) {
	t.Helper()
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Location != location {
		t.Fatalf("err = %v, want a field error on %s", err, location)
	}
}

func TestNewSchoolYear(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	if y.Status != domain.Planned || y.Version != 1 || y.Semesters[0].Number != 1 || y.Semesters[1].Number != 2 {
		t.Fatalf("got %+v, want planned version 1 with semesters 1 and 2", y)
	}

	name, p, semesters := year2026(t)
	reversed := []domain.SemesterInput{semesters[1], semesters[0]}
	if y := newYear(t, name, p, reversed); y.Semesters[0].Period != semesters[0].Period {
		t.Error("semesters given 2 then 1 must be stored in number order")
	}

	for _, bad := range []string{"2026/2028", "2026/2025", "2026-2027", "26/27", ""} {
		_, err := domain.NewSchoolYear(bad, p, semesters)
		wantField(t, err, "body.name")
	}
	_, err := domain.NewSchoolYear(name, period(t, "2027-06-30", "2026-07-01"), semesters)
	wantField(t, err, "body.endsOn")
	_, err = domain.NewSchoolYear(name, p, semesters[:1])
	wantField(t, err, "body.semesters")
	_, err = domain.NewSchoolYear(name, p, []domain.SemesterInput{semesters[0], semesters[0]})
	wantField(t, err, "body.semesters[1].number")
}

func TestSemesterDates(t *testing.T) {
	t.Parallel()
	name, p, _ := year2026(t)
	cases := map[string][]domain.SemesterInput{
		"semester 2 starts inside semester 1 (AC-002)": {
			{Number: 1, Period: period(t, "2026-07-01", "2026-12-31")},
			{Number: 2, Period: period(t, "2026-12-15", "2027-06-30")},
		},
		"semester 1 starts before the year": {
			{Number: 1, Period: period(t, "2026-06-30", "2026-12-31")},
			{Number: 2, Period: period(t, "2027-01-01", "2027-06-30")},
		},
		"semester 2 ends after the year": {
			{Number: 1, Period: period(t, "2026-07-01", "2026-12-31")},
			{Number: 2, Period: period(t, "2027-01-01", "2027-07-01")},
		},
		"semester 2 before semester 1": {
			{Number: 1, Period: period(t, "2027-01-01", "2027-06-30")},
			{Number: 2, Period: period(t, "2026-07-01", "2026-12-31")},
		},
		"semester ends before it starts": {
			{Number: 1, Period: period(t, "2026-12-31", "2026-07-01")},
			{Number: 2, Period: period(t, "2027-01-01", "2027-06-30")},
		},
	}
	for label, semesters := range cases {
		if _, err := domain.NewSchoolYear(name, p, semesters); !errors.Is(err, domain.ErrSemesterDatesInvalid) {
			t.Errorf("%s: err = %v, want semester-dates-invalid", label, err)
		}
	}
}

func TestCheckNoOverlap(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	next := newYear(t, "2027/2028", period(t, "2027-06-01", "2028-06-30"), []domain.SemesterInput{
		{Number: 1, Period: period(t, "2027-07-01", "2027-12-31")},
		{Number: 2, Period: period(t, "2028-01-01", "2028-06-30")},
	})
	if err := domain.CheckNoOverlap(next, []domain.SchoolYear{y}); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("2027/2028 from 2027-06-01: err = %v, want school-year-overlap (AC-002)", err)
	}
	next.Period.Start = day(t, "2027-07-01")
	if err := domain.CheckNoOverlap(next, []domain.SchoolYear{y}); err != nil {
		t.Errorf("2027/2028 from 2027-07-01: %v", err)
	}
	if err := domain.CheckNoOverlap(y, []domain.SchoolYear{y}); err != nil {
		t.Errorf("a year never overlaps itself: %v", err)
	}
	again := ac001Year(t)
	again.Period = period(t, "2030-07-01", "2031-06-30")
	if err := domain.CheckNoOverlap(again, []domain.SchoolYear{y}); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("a repeated name: err = %v, want school-year-overlap", err)
	}
}

func TestActivate(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	active, err := y.Activate(1, []domain.SchoolYear{y})
	if err != nil || active.Status != domain.Active || active.Version != 2 {
		t.Fatalf("activate: %+v, %v", active, err)
	}
	if _, err := y.Activate(2, nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
	other := newYear(t, "2027/2028", period(t, "2027-07-01", "2028-06-30"), []domain.SemesterInput{
		{Number: 1, Period: period(t, "2027-07-01", "2027-12-31")},
		{Number: 2, Period: period(t, "2028-01-01", "2028-06-30")},
	})
	if _, err := other.Activate(1, []domain.SchoolYear{active, other}); !errors.Is(err, domain.ErrActiveYearExists) {
		t.Errorf("second active year: err = %v, want active-year-exists (AC-003)", err)
	}
	if _, err := active.Activate(2, []domain.SchoolYear{active}); !errors.Is(err, domain.ErrActiveYearExists) {
		t.Errorf("activating the active year: err = %v", err)
	}
	closed := y
	closed.Status = domain.Closed
	if _, err := closed.Activate(1, nil); !errors.Is(err, domain.ErrSchoolYearClosed) {
		t.Errorf("closed year: err = %v", err)
	}
}

func TestChangeDates(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	end := day(t, "2027-07-15")
	changed, err := y.ChangeDates(1, nil, &end)
	if err != nil || changed.Period.End != end || changed.Version != 2 {
		t.Fatalf("move the end later: %+v, %v", changed, err)
	}
	early := day(t, "2027-06-01")
	if _, err := y.ChangeDates(1, nil, &early); !errors.Is(err, domain.ErrSemesterDatesInvalid) {
		t.Errorf("end before semester 2 ends: err = %v", err)
	}
	if _, err := y.ChangeDates(1, &end, nil); err == nil {
		t.Error("start after end: want an error")
	}
	if _, err := y.ChangeDates(3, nil, &end); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
}

func TestChangeSemesterDates(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	s2 := y.Semesters[1]
	start := day(t, "2027-01-06")
	changed, i, err := y.ChangeSemesterDates(s2.ID, 1, &start, nil)
	if err != nil || i != 1 || changed.Semesters[1].Period.Start != start || changed.Semesters[1].Version != 2 {
		t.Fatalf("move semester 2's start: %+v, %v", changed.Semesters[1], err)
	}
	if changed.Version != y.Version {
		t.Error("a semester change must not bump the year's version")
	}
	inside := day(t, "2026-12-15")
	if _, _, err := y.ChangeSemesterDates(s2.ID, 1, &inside, nil); !errors.Is(err, domain.ErrSemesterDatesInvalid) {
		t.Errorf("semester 2 inside semester 1: err = %v", err)
	}
	if _, _, err := y.ChangeSemesterDates(value.NewID(), 1, &start, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown semester: err = %v", err)
	}
	if _, _, err := y.ChangeSemesterDates(s2.ID, 5, &start, nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
}

func TestCurrentSemester(t *testing.T) {
	t.Parallel()
	y := ac001Year(t)
	if _, _, err := domain.CurrentSemester([]domain.SchoolYear{y}, day(t, "2027-01-11")); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("planned year only: err = %v", err)
	}
	y.Status = domain.Active
	_, s, err := domain.CurrentSemester([]domain.SchoolYear{y}, day(t, "2027-01-11"))
	if err != nil || s.Number != 2 {
		t.Errorf("2027-01-11: semester %d, %v; want 2 (AC-004)", s.Number, err)
	}
	if _, _, err := domain.CurrentSemester([]domain.SchoolYear{y}, day(t, "2027-07-15")); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("2027-07-15: err = %v, want no-current-semester (AC-004)", err)
	}
}

func TestDayOfUsesJakarta(t *testing.T) {
	t.Parallel()
	// 18:30 UTC on 31 December is already 1 January in Jakarta.
	got := domain.DayOf(time.Date(2026, 12, 31, 18, 30, 0, 0, time.UTC))
	if got.String() != "2027-01-01" {
		t.Errorf("DayOf = %s, want 2027-01-01", got)
	}
	if _, err := domain.ParseDay(value.Date{}, "body.startsOn"); err == nil {
		t.Error("ParseDay accepted a missing date")
	}
}
