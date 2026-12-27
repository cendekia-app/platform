package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Judgement is what the school thinks of one item. Level goes from 1 (kurang) to 4 (sangat baik) and is 0 before anybody chose.
type Judgement struct {
	Number   int32
	Level    int32
	Evidence string
	Version  int32
}

// Improvement is what the school will do about an item.
type Improvement struct {
	ID value.ID
	ImprovementText
	Year    int32
	Version int32
}

type ImprovementText struct {
	Item      int32
	Plan      string
	Lead      string
	DueOn     value.Date
	DoneOn    *value.Date
	DoneNote  string
	Cancelled bool
}

// Evaluation is the school's own view of a year. A year nobody judged is open at version 1.
type Evaluation struct {
	Year       int32
	FinishedOn *value.Date
	Judgements []Judgement
	Version    int32
}

func NoEvaluation(year int32) Evaluation { return Evaluation{Year: year, Version: 1} }

// Judged is what is written about an item, or an empty judgement at version 1.
func (e Evaluation) Judged(number int32) Judgement {
	for _, j := range e.Judgements {
		if j.Number == number {
			return j
		}
	}
	return Judgement{Number: number, Version: 1}
}

// Judge changes one item of an open evaluation.
func (e Evaluation) Judge(items []Item, j Judgement) (Judgement, error) {
	if e.FinishedOn != nil {
		return j, ErrFinished
	}
	if !has(items, j.Number) {
		return j, ErrNotFound
	}
	before := e.Judged(j.Number)
	if before.Version != j.Version {
		return j, &VersionError{before.Version}
	}
	if j.Level < 0 || j.Level > 4 {
		return j, &FieldError{"body.level", "Pilih satu capaian"}
	}
	j.Evidence = strings.TrimSpace(j.Evidence)
	j.Version++
	return j, nil
}

// Finish fixes the levels once every item has one.
func (e *Evaluation) Finish(items []Item, today value.Date) error {
	if e.FinishedOn != nil {
		return ErrFinished
	}
	for _, item := range items {
		if e.Judged(item.Number).Level == 0 {
			return ErrIncomplete
		}
	}
	e.FinishedOn = &today
	e.Version++
	return nil
}

func (e *Evaluation) Reopen() error {
	if e.FinishedOn == nil {
		return ErrOpen
	}
	e.FinishedOn = nil
	e.Version++
	return nil
}

func has(items []Item, number int32) bool { return number >= 1 && int(number) <= len(items) }

// Clean returns the text as it is kept, or the first rule it breaks.
func (t ImprovementText) Clean(items []Item, today value.Date) (ImprovementText, error) {
	var err error
	if !has(items, t.Item) {
		return t, &FieldError{"body.item", "Pilih butir"}
	}
	if t.Plan, err = words("body.plan", t.Plan, "Isi yang akan dilakukan"); err != nil {
		return t, err
	}
	if t.Lead, err = words("body.lead", t.Lead, "Isi penanggung jawab"); err != nil {
		return t, err
	}
	t.DoneNote = strings.TrimSpace(t.DoneNote)
	if t.DoneOn != nil && t.DoneOn.After(today) {
		return t, &FieldError{"body.doneOn", "Tanggal belum terjadi"}
	}
	if t.DoneOn == nil {
		t.DoneNote = ""
	}
	return t, nil
}

// Same tells whether two improvements say the same.
func (i Improvement) Same(o Improvement) bool {
	a, b := i.ImprovementText, o.ImprovementText
	sameDone := (a.DoneOn == nil) == (b.DoneOn == nil) && (a.DoneOn == nil || *a.DoneOn == *b.DoneOn)
	a.DoneOn, b.DoneOn = nil, nil
	return sameDone && a == b && i.Year == o.Year
}
