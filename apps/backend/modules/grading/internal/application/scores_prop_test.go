package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// AC-003: a final score lies between the lowest and highest that count, remedial work never lowers it, and a pupil has
// one exactly when something counts.
func TestFinalScoreStaysInRange(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		plan := d.Plan{Method: rapid.SampledFrom([]string{d.Average, d.Weighted}).Draw(t, "method"), Passing: 75}
		first, after := map[value.ID]d.Mark{}, map[value.ID]d.Mark{}
		low, high := int32(101), int32(-1)
		for range rapid.IntRange(0, 12).Draw(t, "assessments") {
			a := d.Assessment{ID: value.NewID(), Title: "Tugas", Topic: "materi", Kind: d.Topic, Weight: rapid.Int32Range(1, 100).Draw(t, "weight")}
			plan.Assessments = append(plan.Assessments, a)
			if rapid.IntRange(0, 4).Draw(t, "state") == 0 {
				first[a.ID] = d.Mark{Excused: true}
				after[a.ID] = first[a.ID]
				continue
			}
			score, remedial := rapid.Int32Range(0, 100).Draw(t, "score"), rapid.Int32Range(0, 100).Draw(t, "remedial")
			first[a.ID], after[a.ID] = d.Mark{Score: &score}, d.Mark{Score: &score, Remedial: &remedial}
			low, high = min(low, max(score, remedial)), max(high, score, remedial)
		}
		before, final := plan.Final(first), plan.Final(after)
		if (final == nil) != (high < 0) || (before == nil) != (final == nil) {
			t.Fatalf("final %v of scores up to %d", final, high)
		}
		if final != nil && (*final < low || *final > high || *final < *before) {
			t.Fatalf("final %d, before remedial work %d, scores %d to %d", *final, *before, low, high)
		}
		if (plan.Describe(after) == "") != (final == nil) {
			t.Fatal("a description without a score, or the other way round")
		}
	})
}

// 0062 AC-004
func TestHigherScoreNeverGetsALowerLetter(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		passing := rapid.Int32Range(1, 100).Draw(t, "passing")
		low := rapid.Int32Range(0, 99).Draw(t, "low")
		high := rapid.Int32Range(low+1, 100).Draw(t, "high")
		if a, b := d.Letter(low, passing), d.Letter(high, passing); a < b {
			t.Fatalf("passing %d: %d is %s but %d is %s", passing, low, a, high, b)
		}
		if (d.Letter(low, passing) == "D") != (low < passing) {
			t.Fatalf("passing %d: %d is %s", passing, low, d.Letter(low, passing))
		}
	})
}
