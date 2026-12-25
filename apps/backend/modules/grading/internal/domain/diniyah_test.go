package domain_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// The limits of the guide, one line per passing score (AC-004).
func TestLetterFollowsTheGuide(t *testing.T) {
	for _, c := range []struct{ passing, c, b int32 }{{80, 86, 93}, {75, 83, 92}, {70, 79, 89}, {65, 76, 88}} {
		for score, want := range map[int32]string{c.passing - 1: "D", c.passing: "C", c.c: "C", c.c + 1: "B", c.b: "B", c.b + 1: "A", 100: "A"} {
			if got := domain.Letter(score, c.passing); got != want {
				t.Errorf("Letter(%d, %d) = %s, want %s", score, c.passing, got, want)
			}
		}
	}
}

// AC-005
func TestClassAverageNeedsFiveScores(t *testing.T) {
	finals := func(scores ...int32) []*int32 {
		out := make([]*int32, 1, 1+len(scores)) // the first pupil has no score
		for _, s := range scores {
			out = append(out, &s)
		}
		return out
	}
	if got := domain.ClassAverage(finals(70, 80, 90, 100)); got != nil {
		t.Errorf("average of four = %d, want none", *got)
	}
	if got := domain.ClassAverage(finals(70, 71, 71, 70, 71)); got == nil || *got != 71 {
		t.Errorf("average = %v, want 71 (70.6)", got)
	}
	if got := domain.ClassAverage(finals(70, 71, 70, 71, 70, 71)); got == nil || *got != 71 {
		t.Errorf("average = %v, want 71 (70.5 rounds up)", got)
	}
}
