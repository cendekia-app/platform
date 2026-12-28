package application

import (
	"context"
	"maps"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// CustomRecord names a student, guardian or staff member of the caller's unit.
type CustomRecord struct {
	Entity string // "student", "guardian" or "staff"
	ID     value.ID
}

// CustomAnswers is what one record holds in the fields its unit added. Version is 1 while nobody saved any. Text is the
// same as people read it, for the school's own copy.
type CustomAnswers struct {
	Answers map[string]string `json:"answers"`
	Text    []string          `json:"text"`
	Version int32             `json:"-"`
}

// CustomStore keeps the sealed answers. A record of another unit is domain.ErrNotFound.
type CustomStore interface {
	CustomAnswersOf(ctx context.Context, r CustomRecord) (CustomAnswers, error)
	// SaveCustomAnswers replaces the answers with what change makes of the stored ones.
	SaveCustomAnswers(ctx context.Context, r CustomRecord, version int32, change func(stored CustomAnswers) (CustomAnswers, error), now time.Time) (CustomAnswers, error)
}

// Custom answers the questions a unit added to its records (0010/FR-013).
type Custom struct {
	Store CustomStore
	Clock value.Clock
	// Form returns the questions of an entity in the order of its form.
	Form func(ctx context.Context, entity string, archived bool) ([]form.Field, error)
}

// Read returns the questions in use with what the record holds for them.
func (u *Custom) Read(ctx context.Context, r CustomRecord) ([]form.Field, CustomAnswers, error) {
	fields, err := u.Form(ctx, r.Entity, false)
	if err != nil {
		return nil, CustomAnswers{}, err
	}
	saved, err := u.Store.CustomAnswersOf(ctx, r)
	return fields, saved, err
}

// Save checks the answers to the questions in use. What an archived question holds stays as it is (0010/FR-015).
func (u *Custom) Save(ctx context.Context, r CustomRecord, version int32, answers map[string]string) ([]form.Field, CustomAnswers, error) {
	fields, err := u.Form(ctx, r.Entity, false)
	if err != nil {
		return nil, CustomAnswers{}, err
	}
	every, err := u.Form(ctx, r.Entity, true)
	if err != nil {
		return nil, CustomAnswers{}, err
	}
	asked := form.Part{Fields: fields}
	clean, err := domain.CleanCustom(asked, answers)
	if err != nil {
		return nil, CustomAnswers{}, err
	}
	saved, err := u.Store.SaveCustomAnswers(ctx, r, version, func(stored CustomAnswers) (CustomAnswers, error) {
		kept := maps.Clone(clean)
		for key, answer := range stored.Answers {
			if _, inUse := asked.Find(key); !inUse {
				kept[key] = answer
			}
		}
		return CustomAnswers{Answers: kept, Text: form.Part{Fields: every}.Lines(kept)}, nil
	}, u.Clock.Now())
	return fields, saved, err
}
