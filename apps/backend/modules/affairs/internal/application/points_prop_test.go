package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

// Points are the sum of confirmed breaches of one year in any order, and the step is the highest one they reach.
func TestPointsAndStep(t *testing.T) {
	this, last := value.NewID(), value.NewID()
	rapid.Check(t, func(t *rapid.T) {
		var want int32
		rows := make([]d.Incident, rapid.IntRange(0, 30).Draw(t, "reports"))
		for i := range rows {
			points := rapid.Int32Range(0, 100).Draw(t, "points")
			outcome := rapid.SampledFrom([]string{"", d.Confirmed, d.Unfounded, d.Referred}).Draw(t, "outcome")
			year := rapid.SampledFrom([]value.ID{this, last}).Draw(t, "year")
			rows[i] = d.Incident{Rule: d.Rule{Points: points}, Outcome: outcome, SchoolYear: year}
			if outcome == d.Confirmed && year == this {
				want += points
			}
		}
		if got := d.Points(rows, this); got != want {
			t.Fatalf("points = %d, want %d", got, want)
		}
		limits := rapid.SliceOfNDistinct(rapid.Int32Range(1, 500), 0, 6, rapid.ID).Draw(t, "steps")
		p := d.Policy{}
		var reached int32
		for _, l := range limits {
			p.Steps = append(p.Steps, d.Step{Points: l, Action: "x"})
			if l <= want {
				reached = max(reached, l)
			}
		}
		p, err := p.Clean()
		if err != nil {
			t.Fatal(err)
		}
		if step, ok := p.StepAt(want); step.Points != reached || ok != (reached > 0) {
			t.Fatalf("step at %d = %v %v, want %d", want, step, ok, reached)
		}
	})
}
