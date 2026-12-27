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
