package application

import (
	"slices"
	"strconv"
	"testing"

	"pgregory.net/rapid"

	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// AC-002 of spec 0067: every score has a grade, a higher score never a lower one, and each limit earns its own grade.
func TestGradesFollowTheScore(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		limits := rapid.SliceOfNDistinct(rapid.Int32Range(1, 100), 1, 9, rapid.ID[int32]).Draw(t, "limits")
		slices.SortFunc(limits, func(a, b int32) int { return int(b - a) })
		grades := make([]d.Grade, 0, len(limits)+1)
		for i, limit := range append(limits, 0) {
			grades = append(grades, d.Grade{Name: strconv.Itoa(i), From: limit})
		}
		last := len(limits)
		for score := int32(0); score <= 100; score++ {
			at, err := strconv.Atoi(d.GradeOf(grades, score))
			if err != nil || at > last {
				t.Fatalf("score %d has grade %d after %d, %v", score, at, last, err)
			}
			last = at
		}
		for _, g := range grades {
			if got := d.GradeOf(grades, g.From); got != g.Name {
				t.Fatalf("score %d = %s, want %s", g.From, got, g.Name)
			}
		}
	})
}
