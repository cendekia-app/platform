// Package domain holds the rules of an individual learning plan (spec 0064).
package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Where a plan stands.
const (
	Draft  = "draft"  // being written
	Shared = "shared" // the guardians read it
	Agreed = "agreed" // in use
	Ended  = "ended"
)

// Step moves a plan on.
type Step string

const (
	Share  Step = "share"
	Agree  Step = "agree"
	Return Step = "return" // the guardian wants to talk first
	End    Step = "end"
)

// How a guardian answered.
const (
	ViaPortal   = "portal"
	ViaInPerson = "in_person"
	ViaPhone    = "phone"
)

const reviewDays = 366

type (
	// Goal is what the pupil works towards, and how the school sees that it was reached.
	Goal struct {
		ID      value.ID `json:"id"`
		Aim     string   `json:"aim"`
		Steps   string   `json:"steps"`
		Measure string   `json:"measure"`
	}
	// Accommodation is what a teacher does for the pupil.
	Accommodation struct {
		Kind   string `json:"kind"`
		Detail string `json:"detail"`
	}
	// Content is what a support teacher writes. It changes only in a draft.
	Content struct {
		AssessedOn                 value.Date
		Strengths, Barriers, Needs string
		Begins, Review             value.Date
		Goals                      []Goal
		Accommodations             []Accommodation
	}
	Plan struct {
		ID, Student value.ID
		State       string
		Version     int32
		Content
		Note               string // of the guardian who wants to talk first
		SharedAt, AgreedAt *time.Time
		Guardian           *value.ID // who agreed
		Via                string
		EndedAt            *time.Time
		EndReason          string
	}
)

// Next is the state after a step, or ErrMovedOn when the plan does not allow the step now.
func (p Plan) Next(step Step) (string, error) {
	switch {
	case p.State == Draft && step == Share:
		if !p.complete() {
			return "", ErrIncomplete
		}
		return Shared, nil
	case p.State == Shared && step == Agree:
		return Agreed, nil
	case p.State == Shared && step == Return:
		return Draft, nil
	case p.State != Ended && step == End:
		return Ended, nil
	}
	return "", ErrMovedOn
}

func (c Content) complete() bool {
	return c.Strengths != "" && c.Needs != "" && len(c.Goals) > 0 && len(c.Accommodations) > 0
}

// Due reports whether a plan in use has reached its review. It stays in use.
func (p Plan) Due(today value.Date) bool { return p.State == Agreed && !p.Review.After(today) }

// Has reports whether the goal belongs to the plan.
func (c Content) Has(goal value.ID) bool {
	for _, g := range c.Goals {
		if g.ID == goal {
			return true
		}
	}
	return false
}

// Clean trims the texts, gives new goals an ID and checks the days. A draft may still lack texts.
func (c Content) Clean(today value.Date) (Content, error) {
	c.Strengths, c.Barriers, c.Needs = strings.TrimSpace(c.Strengths), strings.TrimSpace(c.Barriers), strings.TrimSpace(c.Needs)
	switch {
	case c.AssessedOn.After(today):
		return c, &FieldError{"body.assessedOn", "Tanggal penilaian belum lewat"}
	case !c.Review.After(c.Begins):
		return c, &FieldError{"body.review", "Pilih tanggal sesudah rencana mulai"}
	case c.Review.After(c.Begins.AddDays(reviewDays)):
		return c, &FieldError{"body.review", "Tinjau rencana paling lama setahun setelah mulai"}
	}
	goals := make([]Goal, len(c.Goals))
	seen := map[value.ID]bool{}
	for i, g := range c.Goals {
		g.Aim, g.Steps, g.Measure = strings.TrimSpace(g.Aim), strings.TrimSpace(g.Steps), strings.TrimSpace(g.Measure)
		if g.Aim == "" {
			return c, &FieldError{fmt.Sprintf("body.goals[%d].aim", i), "Isi tujuannya"}
		}
		if g.ID == (value.ID{}) || seen[g.ID] {
			g.ID = value.NewID()
		}
		seen[g.ID] = true
		goals[i] = g
	}
	helps := make([]Accommodation, len(c.Accommodations))
	for i, a := range c.Accommodations {
		if a.Detail = strings.TrimSpace(a.Detail); a.Detail == "" {
			return c, &FieldError{fmt.Sprintf("body.accommodations[%d].detail", i), "Isi cara membantunya"}
		}
		helps[i] = a
	}
	c.Goals, c.Accommodations = goals, helps
	return c, nil
}

// Progress is one note on a goal. It is never changed, only voided.
type Progress struct {
	ID, Plan, Goal value.ID
	Staff          *value.ID
	Level          string // not_yet, partly or reached
	Note           string
	At             time.Time
	Voided         bool
	VoidReason     string
}
