package domain

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Rule is one line of the school's own rules. A school that uses no points gives every rule 0.
type Rule struct {
	ID     value.ID `json:"id"`
	Title  string   `json:"title"`
	Points int32    `json:"points"`
}

// Step is what the school does from a number of points on.
type Step struct {
	Points int32  `json:"points"`
	Action string `json:"action"`
}

// Policy is the school's rules with their consequences. Version 1 is the empty policy before anybody wrote one.
type Policy struct {
	Rules   []Rule
	Steps   []Step
	Version int32
}

// Clean trims the texts, numbers new rules and puts the steps in order.
func (p Policy) Clean() (Policy, error) {
	rules, titles, ids := make([]Rule, len(p.Rules)), map[string]bool{}, map[value.ID]bool{}
	for i, r := range p.Rules {
		at := fmt.Sprintf("body.rules[%d].", i)
		r.Title = strings.TrimSpace(r.Title)
		if r.Title == "" {
			return p, &FieldError{at + "title", "Isi aturan"}
		}
		if key := strings.ToLower(r.Title); titles[key] {
			return p, &FieldError{at + "title", "Aturan ini sudah ada"}
		} else {
			titles[key] = true
		}
		if r.ID == (value.ID{}) {
			r.ID = value.NewID()
		}
		if ids[r.ID] {
			return p, &FieldError{at + "id", "Aturan ini sudah ada"}
		}
		ids[r.ID], rules[i] = true, r
	}
	steps := slices.Clone(p.Steps)
	slices.SortStableFunc(steps, func(a, b Step) int { return cmp.Compare(a.Points, b.Points) })
	for i := range steps {
		steps[i].Action = strings.TrimSpace(steps[i].Action)
		if steps[i].Action == "" {
			return p, &FieldError{"body.steps", "Isi tindak lanjut"}
		}
		if i > 0 && steps[i-1].Points == steps[i].Points {
			return p, &FieldError{"body.steps", "Setiap batas poin hanya sekali"}
		}
	}
	p.Rules, p.Steps = rules, steps
	return p, nil
}

// Rule finds a rule by ID.
func (p Policy) Rule(id value.ID) (Rule, bool) {
	i := slices.IndexFunc(p.Rules, func(r Rule) bool { return r.ID == id })
	if i < 0 {
		return Rule{}, false
	}
	return p.Rules[i], true
}

// StepAt is the step that so many points reach, if any. Steps are in order of points.
func (p Policy) StepAt(points int32) (Step, bool) {
	for _, s := range slices.Backward(p.Steps) {
		if points >= s.Points {
			return s, true
		}
	}
	return Step{}, false
}

// What a report can be concluded as.
const (
	Confirmed = "confirmed"
	Unfounded = "unfounded"
	Referred  = "referred" // a breach of the law, passed on to the local working group
)

// Incident is a reported breach. It counts for nothing until somebody concludes it.
type Incident struct {
	ID, Student, Class, SchoolYear value.ID
	ClassName                      string
	HappenedOn                     value.Date
	Rule                           Rule // as it was on the day
	Note                           string
	RecordedBy                     value.ID
	CreatedAt                      time.Time
	Outcome, Guidance              string
	ConcludedBy                    *value.ID
	ConcludedAt                    *time.Time
	Version                        int32
}

// Open tells whether nobody has concluded the report.
func (i Incident) Open() bool { return i.Outcome == "" }

// Conclude closes the report. Only a principal passes one on or changes a conclusion.
func (i Incident) Conclude(outcome, guidance string, by value.ID, at time.Time, principal bool) (Incident, error) {
	if !i.Open() && !principal {
		return i, ErrConcluded
	}
	if outcome == Referred && !principal {
		return i, &FieldError{"body.outcome", "Hanya kepala sekolah yang dapat merujuk"}
	}
	guidance = strings.TrimSpace(guidance)
	if outcome == Confirmed && guidance == "" {
		return i, &FieldError{"body.guidance", "Isi pembinaan yang disepakati dengan murid"}
	}
	i.Outcome, i.Guidance, i.ConcludedBy, i.ConcludedAt = outcome, guidance, &by, &at
	return i, nil
}

// Points sums what is confirmed in one school year.
func Points(rows []Incident, year value.ID) int32 {
	var sum int32
	for _, r := range rows {
		if r.Outcome == Confirmed && r.SchoolYear == year {
			sum += r.Rule.Points
		}
	}
	return sum
}
