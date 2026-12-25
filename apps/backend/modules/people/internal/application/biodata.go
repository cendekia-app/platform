package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// PermBiodataUpdate is what a saved part is audited under. The entry names the part and no answer (0059/BR-003).
const (
	PermBiodataUpdate          = "people.biodata.update"
	PermSensitiveBiodataUpdate = "people.sensitive_biodata.update"
)

// BiodataAnswers is one part of a student's biodata. Version is 1 while nobody saved the part.
type BiodataAnswers struct {
	Part    string
	Answers map[string]string
	Version int32
}

// BiodataStore keeps sealed biodata of students of the caller's unit. A student of another unit is domain.ErrNotFound.
type BiodataStore interface {
	// BiodataOf reads the named parts that were saved.
	BiodataOf(ctx context.Context, student value.ID, parts []string) ([]BiodataAnswers, error)
	SaveBiodata(ctx context.Context, student value.ID, b BiodataAnswers, permission string, now time.Time) (BiodataAnswers, error)
}

// Biodata holds the long biodata of students (0059/FR-001, FR-002).
type Biodata struct {
	Store BiodataStore
	Clock value.Clock
	// On tells whether the unit has biodata switched on.
	On func(context.Context) (bool, error)
}

func (u *Biodata) ready(ctx context.Context) error {
	on, err := u.On(ctx)
	if err == nil && !on {
		err = domain.ErrBiodataOff
	}
	return err
}

// Read answers the named parts in the order asked, each with version 1 when nobody saved it.
func (u *Biodata) Read(ctx context.Context, student value.ID, parts ...string) ([]BiodataAnswers, error) {
	if err := u.ready(ctx); err != nil {
		return nil, err
	}
	saved, err := u.Store.BiodataOf(ctx, student, parts)
	if err != nil {
		return nil, err
	}
	found := make(map[string]BiodataAnswers, len(saved))
	for _, b := range saved {
		found[b.Part] = b
	}
	out := make([]BiodataAnswers, len(parts))
	for i, part := range parts {
		out[i] = BiodataAnswers{Part: part, Version: 1}
		if b, ok := found[part]; ok {
			out[i] = b
		}
	}
	return out, nil
}

// Save checks one part and replaces it whole.
func (u *Biodata) Save(ctx context.Context, student value.ID, b BiodataAnswers) (BiodataAnswers, error) {
	if err := u.ready(ctx); err != nil {
		return BiodataAnswers{}, err
	}
	b, permission, err := b.Checked()
	if err != nil {
		return BiodataAnswers{}, err
	}
	return u.Store.SaveBiodata(ctx, student, b, permission, u.Clock.Now())
}

// Checked returns the answers as they are kept, and the permission that saving them is audited under.
func (b BiodataAnswers) Checked() (BiodataAnswers, string, error) {
	part, ok := domain.FindBiodataPart(b.Part)
	if !ok {
		return BiodataAnswers{}, "", domain.ErrNotFound
	}
	clean, err := domain.CleanBiodata(part, b.Answers)
	if err != nil {
		return BiodataAnswers{}, "", err
	}
	b.Answers = clean
	if part.Sensitive {
		return b, PermSensitiveBiodataUpdate, nil
	}
	return b, PermBiodataUpdate, nil
}
