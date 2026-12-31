package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestDailyRoster(t *testing.T) {
	a, b := value.NewID(), value.NewID()
	f := Facts{Open: true, Pupils: []value.ID{a, b}}
	marks := []Mark{{a, "hadir", true}, {b, "sakit", false}}
	if e := f.Validate(marks); e != nil {
		t.Fatal(e)
	}
	for i, bad := range [][]Mark{nil, marks[:1], {marks[0], marks[0]}, {marks[0], {b, "izin", true}}, {marks[0], {b, "free", false}}, {marks[0], {value.NewID(), "alpa", false}}} {
		if f.Validate(bad) == nil {
			t.Errorf("accepted invalid case %d", i)
		}
	}
	r := &Revision{Basis: f.Basis(), Marks: marks}
	var total Totals
	f.Pupils = []value.ID{b, a}
	total.Count(f, r)
	total.Count(f, nil)
	f.Pupils[1] = value.NewID()
	total.Count(f, r)
	if total != (Totals{Expected: 6, Recorded: 2, Present: 1, Late: 1, Sick: 1, Missing: 2, Held: 2}) {
		t.Fatal(total)
	}
}
func TestSchoolWindow(t *testing.T) {
	friday, err := value.ParseDate("2026-12-18")
	if err != nil {
		t.Fatal(err)
	}
	c := Calendar{Confirmed: true, Window: 3, Week: []int32{1, 2, 3, 4, 5}, Holidays: []value.Date{friday.AddDays(3)}}
	last, err := c.Deadline(friday, func(value.Date) (Calendar, error) { return c, nil })
	if err != nil || last != friday.AddDays(6) {
		t.Fatal(last, err)
	}
	c.Confirmed = false
	if c.Open(friday) {
		t.Fatal("unconfirmed calendar")
	}
}

// Monday 13 to Thursday 16 July 2026, with a holiday on Wednesday. Pupil a moves from class x to class y on Tuesday.
func TestTally(t *testing.T) {
	day := func(s string) value.Date {
		v, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	a, b, x, y := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	cal := Calendar{Confirmed: true, Week: []int32{1, 2, 3, 4, 5}, Holidays: []value.Date{day("2026-07-15")}}
	dates := []string{"2026-07-13", "2026-07-14", "2026-07-15", "2026-07-16"}
	days := make([]SchoolDay, 0, len(dates))
	for _, iso := range dates {
		rosters := map[value.ID][]value.ID{x: {b}, y: {a}}
		if iso == "2026-07-13" {
			rosters = map[value.ID][]value.ID{x: {a, b}}
		}
		days = append(days, SchoolDay{Date: day(iso), Open: cal.Open(day(iso)), Rosters: rosters})
	}
	latest := map[ClassDate]*Revision{}
	enter := func(class value.ID, i int, marks ...Mark) {
		latest[ClassDate{class, days[i].Date}] = &Revision{Basis: days[i].Facts(class).Basis(), Marks: marks}
	}
	enter(x, 0, Mark{Student: a, Status: "sakit"}, Mark{Student: b, Status: "hadir", Late: true})
	enter(x, 1, Mark{Student: b, Status: "alpa"})
	enter(y, 1, Mark{Student: a, Status: "izin"})
	enter(x, 2, Mark{Student: b, Status: "alpa"}) // a holiday counts nothing
	enter(y, 3, Mark{Student: a, Status: "hadir"})

	got := Tally(days, latest)
	if want := (Totals{Expected: 3, Recorded: 3, Present: 1, Sick: 1, Excused: 1}); got[a] != want || !got[a].Complete() {
		t.Errorf("a pupil who changed class = %+v, want %+v", got[a], want)
	}
	if want := (Totals{Expected: 3, Recorded: 2, Present: 1, Late: 1, Unexcused: 1, Missing: 1}); got[b] != want || got[b].Complete() {
		t.Errorf("a missing day = %+v, want %+v", got[b], want)
	}

	latest[ClassDate{x, days[0].Date}].Basis = "changed"
	latest[ClassDate{x, days[1].Date}].Voided = true
	got = Tally(days, latest)
	if want := (Totals{Expected: 3, Held: 1, Missing: 2}); got[b] != want {
		t.Errorf("held and voided days are not absences: %+v, want %+v", got[b], want)
	}
}

func TestClosedDayHoldsEachRecordedPupilOnce(t *testing.T) {
	pupil, other := value.NewID(), value.NewID()
	date := day(t, "2027-02-12")
	closed := SchoolDay{Date: date, Semester: value.NewID()}
	latest := map[ClassDate]*Revision{}
	for range 2 {
		class := value.NewID()
		accepted := Facts{Day: date, Semester: closed.Semester, Class: class, Open: true, Pupils: []value.ID{pupil}}
		latest[ClassDate{class, date}] = &Revision{Basis: accepted.Basis(), Marks: []Mark{{Student: pupil, Status: "alpa"}}}
	}
	latest[ClassDate{value.NewID(), date}] = &Revision{Voided: true, Marks: []Mark{{Student: other, Status: "sakit"}}}
	got := Tally([]SchoolDay{closed}, latest)
	if len(got) != 1 || got[pupil] != (Totals{Expected: 1, Held: 1}) {
		t.Error("a closed day should hold each recorded pupil once, without counting absences or voids")
	}
}

func TestCoverageHidesSmallCounts(t *testing.T) {
	pupils := func(n int, each Totals) map[value.ID]Totals {
		out := map[value.ID]Totals{}
		for range n {
			out[value.NewID()] = each
		}
		return out
	}
	full := pupils(6, Totals{Expected: 2, Recorded: 2})
	if sum, shown := Coverage(full); !shown || sum.Expected != 12 || sum.Recorded != 12 {
		t.Errorf("a full month: %+v %v", sum, shown)
	}
	if _, shown := Coverage(pupils(4, Totals{Expected: 20, Recorded: 20})); shown {
		t.Error("four pupils were shown")
	}
	full[value.NewID()] = Totals{Expected: 20, Missing: 20} // many days, one pupil
	if _, shown := Coverage(full); shown {
		t.Error("the missing days of one pupil were shown")
	}
}
