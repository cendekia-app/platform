package domain

import (
	"reflect"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCoverageOfJoinsModulesAndLeavesCoreOut(t *testing.T) {
	day := func(s string) value.Date {
		d, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	first, second := value.NewID(), value.NewID()
	got := CoverageOf(Agreement{Reference: "A-1"}, []Activation{
		{UnitID: first, Module: "core", StartsOn: day("2026-07-01"), EndsOn: day("2027-06-30")},
		{UnitID: second, Module: "core", StartsOn: day("2026-07-01"), EndsOn: day("2027-06-30")},
		{UnitID: first, Module: "finance", StartsOn: day("2026-09-01"), EndsOn: day("2026-09-30")},
		{UnitID: first, Module: "attendance", StartsOn: day("2026-07-16"), EndsOn: day("2026-08-10")},
		{UnitID: first, Module: "grading", StartsOn: day("2026-08-01"), EndsOn: day("2026-08-31")},
		{UnitID: first, Module: "library", StartsOn: day("2026-12-01"), EndsOn: day("2026-12-31")},
	})
	want := map[value.ID][]DateRange{first: {{day("2026-07-16"), day("2026-09-30")}, {day("2026-12-01"), day("2026-12-31")}}}
	if !reflect.DeepEqual(got.Units, want) {
		t.Fatalf("got %v, want %v", got.Units, want)
	}
}
