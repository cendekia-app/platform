package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// How a final score is computed, and what an assessment covers.
const (
	Average  = "average"
	Weighted = "weighted"

	Topic    = "topic"
	Semester = "semester"

	Open      = "open"
	Submitted = "submitted"
	Draft     = "draft"
	Published = "published"
)

type Assessment struct {
	ID                 value.ID
	Title, Topic, Kind string
	Weight             int32
	// Source is what another module calls it, nil for one the teacher added.
	Source *value.ID
}

// MostAssessments is how many one book holds.
const MostAssessments = 40

// Plan is what a teacher assesses in a semester. Passing is the score that counts as reached.
type Plan struct {
	Method      string
	Passing     int32
	Assessments []Assessment
}

// DefaultPlan is what a subject starts with.
func DefaultPlan() Plan { return Plan{Method: Average, Passing: 75} }

// Clean trims the plan and refuses one that cannot be scored.
func (p Plan) Clean() (Plan, error) {
	if p.Method != Average && p.Method != Weighted {
		return p, &FieldError{"body.method", "Pilih cara menghitung nilai akhir"}
	}
	if p.Passing < 1 || p.Passing > 100 {
		return p, &FieldError{"body.passing", "Batas tercapai antara 1 dan 100"}
	}
	if len(p.Assessments) > MostAssessments {
		return p, &FieldError{"body.assessments", "Paling banyak 40 penilaian"}
	}
	rows := make([]Assessment, len(p.Assessments))
	for i, a := range p.Assessments {
		a.Title = strings.Join(strings.Fields(a.Title), " ")
		a.Topic = strings.TrimRight(strings.Join(strings.Fields(a.Topic), " "), ". ")
		if a.Title == "" || a.Topic == "" {
			return p, &FieldError{"body.assessments", "Isi nama dan materi setiap penilaian"}
		}
		if a.Kind != Topic && a.Kind != Semester || a.Weight < 1 || a.Weight > 100 {
			return p, &FieldError{"body.assessments", "Bobot antara 1 dan 100"}
		}
		rows[i] = a
	}
	p.Assessments = rows
	return p, nil
}

// Mark is one pupil's result of one assessment.
type Mark struct {
	Student, Assessment value.ID
	Score, Remedial     *int32
	Excused             bool
}

// Empty means nothing is recorded, so the row goes.
func (m Mark) Empty() bool { return m.Score == nil && !m.Excused }

// Check refuses a mark the rules do not know.
func (m Mark) Check() error {
	bad := func(v *int32) bool { return v != nil && (*v < 0 || *v > 100) }
	if bad(m.Score) || bad(m.Remedial) || m.Excused && m.Score != nil || m.Remedial != nil && m.Score == nil {
		return &FieldError{"body.scores", "Nilai antara 0 dan 100"}
	}
	return nil
}

// Counted is the score that counts: the higher of the two.
func (m Mark) Counted() (int32, bool) {
	if m.Score == nil || m.Excused {
		return 0, false
	}
	if m.Remedial != nil {
		return max(*m.Score, *m.Remedial), true
	}
	return *m.Score, true
}

// Final is the average or weighted average of what counts, rounded half up, nil when nothing does. marks are one
// pupil's, by assessment.
func (p Plan) Final(marks map[value.ID]Mark) *int32 {
	var sum, weights int32
	for _, a := range p.Assessments {
		score, ok := marks[a.ID].Counted()
		if !ok {
			continue
		}
		w := int32(1)
		if p.Method == Weighted {
			w = a.Weight
		}
		sum += w * score
		weights += w
	}
	if weights == 0 {
		return nil
	}
	final := (2*sum + weights) / (2 * weights)
	return &final
}

// Describe composes the description of the 2025 guide: the strongest topic, and the weakest when it is below the score
// to reach. Assessments of the whole semester speak only when no topic was scored.
func (p Plan) Describe(marks map[value.ID]Mark) string {
	for _, kind := range []string{Topic, Semester} {
		var best, worst *Assessment
		var high, low int32
		for i, a := range p.Assessments {
			score, ok := marks[a.ID].Counted()
			if !ok || a.Kind != kind {
				continue
			}
			if best == nil || score > high {
				best, high = &p.Assessments[i], score
			}
			if worst == nil || score < low {
				worst, low = &p.Assessments[i], score
			}
		}
		if best == nil {
			continue
		}
		out := "Menunjukkan penguasaan yang " + p.grade(high) + " dalam " + best.Topic + "."
		if low < p.Passing && worst.ID != best.ID {
			out += " Perlu penguatan dalam " + worst.Topic + "."
		}
		return out
	}
	return ""
}

func (p Plan) grade(score int32) string {
	switch {
	case score < p.Passing:
		return "cukup"
	case 2*score < p.Passing+100:
		return "baik"
	default:
		return "sangat baik"
	}
}

// Complete reports whether every assessment has a score or an excuse for the pupil.
func (p Plan) Complete(marks map[value.ID]Mark) bool {
	for _, a := range p.Assessments {
		if marks[a.ID].Empty() {
			return false
		}
	}
	return len(p.Assessments) > 0
}

// Book is one subject of one class in one semester. Version 0 means nobody has written it yet.
type Book struct {
	ID, Teaching, Semester, Class value.ID
	Plan                          Plan
	Status, Reason                string
	Version                       int32
	SubmittedAt                   *time.Time
}
