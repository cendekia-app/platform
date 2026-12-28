package search_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

func TestWeeklyCap(t *testing.T) {
	first, err := value.ParseDate("2026-12-21")
	if err != nil {
		t.Fatal(err)
	}
	rapid.Check(t, func(t *rapid.T) {
		days := rapid.Int32Range(1, 7).Draw(t, "days")
		flags := rapid.SliceOfN(rapid.Bool(), 35, 35).Draw(t, "absences")
		counts := [5]int32{}
		marks := []d.Mark{}
		for i, absent := range flags {
			if !absent {
				continue
			}
			m := d.Mark{Day: first.AddDays(i), Status: "alpa"}
			marks = append(marks, m, m)
			counts[i/7]++
		}
		want := 0
		for _, n := range counts {
			if n >= days {
				want++
			}
		}
		rule := d.Rule{Kind: "alpa", Days: days}
		got := rule.Crossings(marks, first)
		if len(got) != want {
			t.Fatalf("got %d, want %d", len(got), want)
		}
		seen := map[value.Date]bool{}
		for _, v := range got {
			if seen[v.Week] || v.Observed < days || v.Observed > 7 {
				t.Fatalf("invalid week %+v", v)
			}
			seen[v.Week] = true
		}
	})
}
