package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestWeeklyThresholds(t *testing.T) {
	mon, err := value.ParseDate("2026-12-21")
	if err != nil {
		t.Fatal(err)
	}
	a, b, p := value.NewID(), value.NewID(), value.NewID()
	marks := []Mark{
		{a, p, mon, "alpa", false}, {a, p, mon, "alpa", false},
		{a, p, mon.AddDays(1), "hadir", true},
		{a, p, mon.AddDays(2), "sakit", true},
		{a, p, mon.AddDays(3), "alpa", false},
		{b, p, mon.AddDays(4), "alpa", false},
		{b, p, mon.AddDays(5), "alpa", false},
		{b, p, mon.AddDays(6), "alpa", false},
		{b, p, mon.AddDays(7), "alpa", false},
	}
	for _, tc := range []struct {
		kind        string
		days        int32
		start, want int
	}{
		{"alpa", 1, 0, 2}, {"alpa", 2, 3, 1}, {"alpa", 2, 4, 0}, {"alpa", 3, 4, 1},
		{"late", 1, 0, 1}, {"late", 2, 0, 0}, {"late", 1, 2, 0},
		{"sakit", 1, 0, 0}, {"alpa", 0, 0, 0}, {"alpa", 8, 0, 0},
	} {
		rule := Rule{Kind: tc.kind, Days: tc.days}
		if got := rule.Crossings(marks, mon.AddDays(tc.start)); len(got) != tc.want {
			t.Errorf("%+v: got %d crossings", tc, len(got))
		}
	}
}
