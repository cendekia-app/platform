package application

import (
	"testing"

	"pgregory.net/rapid"

	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// FR-019: whatever the weights, the score of a child stays between the lowest and the highest mark.
func TestWeightedScoreStaysBetweenTheMarks(t *testing.T) {
	t.Parallel()
	kinds := []d.StepKind{d.WrittenTest, d.ChildInterview, d.QuranReading, d.Placement}
	rapid.Check(t, func(t *rapid.T) {
		i := d.Intake{Order: d.ByScore}
		results := make([]d.Result, 0, len(kinds))
		low, high := int32(d.MaxScore), int32(0)
		for _, k := range kinds {
			m := rapid.Int32Range(0, d.MaxScore).Draw(t, "mark")
			i.Steps = append(i.Steps, d.Step{Kind: k, Weight: rapid.Int32Range(1, 100).Draw(t, "weight")})
			results = append(results, d.Result{Step: k, Outcome: d.StepDone, Mark: &m})
			low, high = min(low, m), max(high, m)
		}
		a := d.Application{}
		if err := a.Settle(i, results); err != nil || a.Score == nil || *a.Score < low || *a.Score > high {
			t.Fatalf("%v between %d and %d (%v)", a.Score, low, high, err)
		}
	})
}
