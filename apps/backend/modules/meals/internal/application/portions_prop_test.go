package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

func TestPortionBalances(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		draw := func() d.Portions {
			return d.Portions{Regular: rapid.Int32Range(0, 10).Draw(t, "regular"), Special: rapid.Int32Range(0, 6).Draw(t, "special")}
		}
		a, b := value.NewID(), value.NewID()
		cap := d.Portions{Regular: 9, Special: 4}
		s := d.MealService{Plan: d.MealPlan{Classes: []d.ClassPortions{{Group: a, Count: cap}, {Group: b, Count: cap}}}, Groups: []d.MealGroup{{Group: a}, {Group: b}}, Receipt: &d.MealReceipt{Check: "pass", Arrived: d.Portions{Regular: 13, Special: 7}, Rejected: d.Portions{Regular: 1, Special: 2}}}
		expected := [2]d.Portions{}
		for range 40 {
			i := rapid.IntRange(0, 1).Draw(t, "class")
			p := draw()
			q := expected[1-i]
			valid := p.Regular <= 9 && p.Special <= 4 && p.Regular+q.Regular <= 12 && p.Special+q.Special <= 5
			err := s.Handoff(s.Plan.Day, d.MealHandoff{Group: s.Groups[i].Group, Checked: true, Served: p})
			if valid != (err == nil) {
				t.Fatal("invalid decision")
			}
			if valid {
				expected[i] = p
			}
			for j, g := range s.Groups {
				if g.Served != nil && *g.Served != expected[j] {
					t.Fatal("wrong balance")
				}
			}
		}
	})
}
