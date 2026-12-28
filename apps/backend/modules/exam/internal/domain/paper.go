package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	Draft = "draft"
	Final = "final"

	// MostItems is how many questions one exam holds.
	MostItems = 100
)

// Item is one question on a paper. Points count per line for statements and pairs, otherwise per question.
type Item struct {
	ID       value.ID
	Question Question
	Points   int32
}

// Most is what a pupil can earn with the item.
func (i Item) Most() int32 {
	if i.Question.Kind == Statement || i.Question.Kind == Match {
		return i.Points * int32(len(i.Question.Content.Options)) //nolint:gosec // At most ten lines.
	}
	return i.Points
}

// Earn marks an answer that ReadAnswer accepted.
func (i Item) Earn(answer string) int32 {
	key := i.Question.Key()
	switch i.Question.Kind {
	case Choice, Multiple:
		if answer == key {
			return i.Points
		}
	case Statement, Match:
		var sum int32
		for n := range min(len(answer), len(key)) {
			if answer[n] == key[n] {
				sum += i.Points
			}
		}
		return sum
	}
	return 0
}

type Paper struct {
	ID, Author, Subject value.ID
	Grade, Title        string
	Minutes             int32
	Instructions        string
	Shared              bool
	Status              string
	Items               []Item
	CreatedAt           time.Time
	Version             int32
}

func (p Paper) Clean() (Paper, error) {
	p.Grade, p.Title, p.Instructions = line(p.Grade), line(p.Title), text(p.Instructions)
	if p.Title == "" || p.Grade == "" {
		return p, &FieldError{"body.title", "Isi nama ujian dan tingkatnya"}
	}
	if p.Minutes < 5 || p.Minutes > 300 {
		return p, &FieldError{"body.minutes", "Waktu antara 5 dan 300 menit"}
	}
	return p, nil
}

// Most is what a pupil can earn with the whole paper.
func (p Paper) Most() int32 {
	var sum int32
	for _, i := range p.Items {
		sum += i.Most()
	}
	return sum
}

// Sitting is one paper given to one class.
type Sitting struct {
	ID, Paper, Teaching, Class, Semester value.ID
	HeldOn                               value.Date
	Screen                               *Screen // nil on paper
	Version                              int32
	SentVersion                          *int32
	SentAt                               *time.Time
}

// Response is a recorded answer. Answer is empty for a kind a teacher marks.
type Response struct {
	Item   value.ID
	Answer string
	Points int32
}

// Result is one pupil in a sitting.
type Result struct {
	Student   value.ID
	Absent    bool
	Responses map[value.ID]Response
}

// Complete reports whether nothing is left to record for the pupil.
func (p Paper) Complete(r Result) bool {
	if r.Absent {
		return true
	}
	for _, i := range p.Items {
		if _, ok := r.Responses[i.ID]; !ok {
			return false
		}
	}
	return len(p.Items) > 0
}

// Mark is the share of the points earned, out of 100 and rounded half up. It is nil until the pupil is complete.
func (p Paper) Mark(r Result) *int32 {
	most := p.Most()
	if r.Absent || most == 0 || !p.Complete(r) {
		return nil
	}
	var sum int32
	for _, i := range p.Items {
		sum += r.Responses[i.ID].Points
	}
	mark := (200*sum + most) / (2 * most)
	return &mark
}
