package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// GradeLevels holds the grade level use cases (FR-006, FR-007).
type GradeLevels struct {
	store GradeLevelStore
	units Units
}

// NewGradeLevels returns the grade level use cases backed by store.
func NewGradeLevels(store GradeLevelStore, units Units) *GradeLevels {
	return &GradeLevels{store: store, units: units}
}

// gradeRequest is what an idempotency key binds. Op keeps a seed and a create
// with the same key apart.
type gradeRequest struct {
	Op       string
	Code     string `json:",omitempty"`
	Name     string `json:",omitempty"`
	Position int32  `json:",omitempty"`
}

func (r gradeRequest) bytes() ([]byte, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("grade level request: %w", err)
	}
	return b, nil
}

// create replays key or builds, inserts and remembers new grade levels under
// the unit's lock.
func (g *GradeLevels) create(ctx context.Context, key string, req []byte,
	build func(existing []domain.GradeLevel) ([]domain.GradeLevel, error),
) ([]domain.GradeLevel, error) {
	var out []domain.GradeLevel
	err := g.store.Write(ctx, func(w GradeLevelWriter) error {
		created, found, err := w.Replay(ctx, key, req)
		if err != nil {
			return err
		}
		if found {
			out = created
			return nil
		}
		existing, err := w.GradeLevels(ctx)
		if err != nil {
			return err
		}
		grades, err := build(existing)
		if err != nil {
			return err
		}
		if err := w.Insert(ctx, grades); err != nil {
			return err
		}
		out = grades
		return w.Remember(ctx, key, req, grades)
	})
	return out, err
}

// update applies change to grade level id under the unit's lock and stores it.
func (g *GradeLevels) update(ctx context.Context, id value.ID,
	change func(GradeLevelWriter, domain.GradeLevel, []domain.GradeLevel) (domain.GradeLevel, error),
) (domain.GradeLevel, error) {
	var out domain.GradeLevel
	err := g.store.Write(ctx, func(w GradeLevelWriter) error {
		all, err := w.GradeLevels(ctx)
		if err != nil {
			return err
		}
		grade, ok := findGrade(all, id)
		if !ok {
			return domain.ErrGradeLevelNotFound
		}
		changed, err := change(w, grade, all)
		if err != nil {
			return err
		}
		out = changed
		return w.Update(ctx, changed, grade.Version)
	})
	return out, err
}

func findGrade(grades []domain.GradeLevel, id value.ID) (domain.GradeLevel, bool) {
	for _, g := range grades {
		if g.ID == id {
			return g, true
		}
	}
	return domain.GradeLevel{}, false
}
