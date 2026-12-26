package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func num(n int32) *int32 { return &n }

// plan builds a plan with one topic per weight, and marks one pupil in that order.
func pupil(method string, weights []int32, scores ...int32) (Plan, map[value.ID]Mark) {
	p := Plan{Method: method, Passing: 75}
	marks := map[value.ID]Mark{}
	for i, w := range weights {
		a := Assessment{ID: value.NewID(), Title: "Sumatif", Topic: string(rune('a' + i)), Kind: Topic, Weight: w}
		p.Assessments = append(p.Assessments, a)
		if i < len(scores) {
			marks[a.ID] = Mark{Assessment: a.ID, Score: num(scores[i])}
		}
	}
	return p, marks
}

// The rows are the examples of the ministry's 2025 guide, pages 57 and 58.
func TestFinalFollowsTheGuide(t *testing.T) {
	tests := []struct {
		method  string
		weights []int32
		scores  []int32
		want    int32
	}{
		{Weighted, []int32{20, 20, 20, 40}, []int32{64, 68, 40, 96}, 73},
		{Weighted, []int32{20, 20, 20, 40}, []int32{87, 79, 80, 78}, 80},
		{Weighted, []int32{20, 20, 20, 40}, []int32{90, 90, 90, 94}, 92},
		{Average, []int32{20, 20, 20, 40}, []int32{85, 83, 60, 84}, 78},
		{Average, []int32{1, 1, 1, 1}, []int32{64, 68, 80, 96}, 77},
		{Average, []int32{1, 1, 1, 1}, []int32{90, 90, 90, 94}, 91},
		{Average, []int32{1, 1}, []int32{74, 75}, 75},
	}
	for _, tt := range tests {
		p, marks := pupil(tt.method, tt.weights, tt.scores...)
		if got := p.Final(marks); got == nil || *got != tt.want {
			t.Errorf("%s of %v = %v, want %d", tt.method, tt.scores, got, tt.want)
		}
	}
}

func TestRemedialAndExcused(t *testing.T) {
	p, marks := pupil(Average, []int32{1, 1, 1}, 50, 80)
	first, last := p.Assessments[0].ID, p.Assessments[2].ID
	if p.Complete(marks) {
		t.Error("a missing score passes as complete")
	}
	marks[last] = Mark{Assessment: last, Excused: true}
	if !p.Complete(marks) || *p.Final(marks) != 65 {
		t.Errorf("an excused assessment counts: %v", *p.Final(marks))
	}
	marks[first] = Mark{Assessment: first, Score: num(50), Remedial: num(70)}
	if got := *p.Final(marks); got != 75 {
		t.Errorf("after remedial work = %d, want 75", got)
	}
	marks[first] = Mark{Assessment: first, Score: num(50), Remedial: num(20)}
	if got := *p.Final(marks); got != 65 {
		t.Errorf("a worse remedial score lowers the final score to %d", got)
	}
	if p.Final(nil) != nil || p.Describe(nil) != "" {
		t.Error("a pupil without scores has a result")
	}
	for _, bad := range []Mark{{Score: num(101)}, {Score: num(-1)}, {Remedial: num(70)}, {Score: num(70), Excused: true}} {
		if bad.Check() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		scores []int32
		want   string
	}{
		{[]int32{88, 80}, "Menunjukkan penguasaan yang sangat baik dalam a."},
		{[]int32{87, 80}, "Menunjukkan penguasaan yang baik dalam a."},
		{[]int32{60, 90}, "Menunjukkan penguasaan yang sangat baik dalam b. Perlu penguatan dalam a."},
		{[]int32{50, 60}, "Menunjukkan penguasaan yang cukup dalam b. Perlu penguatan dalam a."},
		{[]int32{50, 50}, "Menunjukkan penguasaan yang cukup dalam a."},
	}
	for _, tt := range tests {
		p, marks := pupil(Average, []int32{1, 1}, tt.scores...)
		if got := p.Describe(marks); got != tt.want {
			t.Errorf("%v: %q, want %q", tt.scores, got, tt.want)
		}
	}
	p, marks := pupil(Average, []int32{1, 1}, 90, 20)
	p.Assessments[0].Kind = Semester
	if got := p.Describe(marks); got != "Menunjukkan penguasaan yang cukup dalam b." {
		t.Errorf("a semester assessment speaks over a topic: %q", got)
	}
}

func TestPhase(t *testing.T) {
	for _, tt := range []struct{ level, grade, want string }{
		{"ra", "A", "Fondasi"}, {"mi", "2", "A"}, {"sd", "Kelas 5", "C"}, {"mts", "9", "D"}, {"sma", "10", "E"}, {"smk", "13", "F"}, {"pesantren", "Ula", ""},
	} {
		if got := Phase(tt.level, tt.grade); got != tt.want {
			t.Errorf("Phase(%s, %s) = %q, want %q", tt.level, tt.grade, got, tt.want)
		}
	}
}
