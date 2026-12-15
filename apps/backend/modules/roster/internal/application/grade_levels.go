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

// List returns the unit's grade levels by position; archived ones only when
// includeArchived.
func (g *GradeLevels) List(ctx context.Context, includeArchived bool) ([]domain.GradeLevel, error) {
	grades, err := g.store.GradeLevels(ctx, includeArchived)
	if err != nil {
		return nil, fmt.Errorf("list grade levels: %w", err)
	}
	return grades, nil
}

// Seed creates the default grade levels of the unit's level (FR-006).
// Retrying with the same key returns the grade levels as the first request
// returned them.
func (g *GradeLevels) Seed(ctx context.Context, key string) ([]domain.GradeLevel, error) {
	level, err := g.units.Level(ctx)
	if err != nil {
		return nil, fmt.Errorf("seed grade levels: %w", err)
	}
	req, err := gradeRequest{Op: "seed"}.bytes()
	if err != nil {
		return nil, err
	}
	out, err := g.create(ctx, key, req, func(existing []domain.GradeLevel) ([]domain.GradeLevel, error) {
		return domain.SeedGradeLevels(level, existing)
	})
	if err != nil {
		return nil, fmt.Errorf("seed grade levels: %w", err)
	}
	return out, nil
}

// CreateGradeLevel is an operator's new grade level.
type CreateGradeLevel struct {
	Key      string // Idempotency-Key
	Code     string
	Name     string
	Position int32
}

// Create records one grade level (FR-007). Retrying with the same key returns
// it as the first request returned it.
func (g *GradeLevels) Create(ctx context.Context, c CreateGradeLevel) (domain.GradeLevel, error) {
	req, err := gradeRequest{Op: "create", Code: c.Code, Name: c.Name, Position: c.Position}.bytes()
	if err != nil {
		return domain.GradeLevel{}, err
	}
	out, err := g.create(ctx, c.Key, req, func(existing []domain.GradeLevel) ([]domain.GradeLevel, error) {
		grade, err := domain.NewGradeLevel(c.Code, c.Name, c.Position, existing)
		if err != nil {
			return nil, err
		}
		return []domain.GradeLevel{grade}, nil
	})
	if err != nil {
		return domain.GradeLevel{}, fmt.Errorf("create grade level: %w", err)
	}
	if len(out) != 1 {
		return domain.GradeLevel{}, fmt.Errorf("create grade level: key %q replayed %d grade levels", c.Key, len(out))
	}
	return out[0], nil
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

// Change renames or reorders a grade level (FR-007); nil keeps a field.
func (g *GradeLevels) Change(ctx context.Context, id value.ID, version int32, name *string, position *int32) (domain.GradeLevel, error) {
	out, err := g.update(ctx, id, func(w GradeLevelWriter, grade domain.GradeLevel, all []domain.GradeLevel) (domain.GradeLevel, error) {
		return grade.Change(version, name, position, all)
	})
	if err != nil {
		return domain.GradeLevel{}, fmt.Errorf("change grade level: %w", err)
	}
	return out, nil
}

// Archive retires a grade level that no current class group uses (FR-007).
func (g *GradeLevels) Archive(ctx context.Context, id value.ID, version int32) (domain.GradeLevel, error) {
	out, err := g.update(ctx, id, func(w GradeLevelWriter, grade domain.GradeLevel, _ []domain.GradeLevel) (domain.GradeLevel, error) {
		if version != grade.Version || grade.Archived {
			return grade.Archive(version, false)
		}
		inUse, err := w.InUse(ctx, id)
		if err != nil {
			return domain.GradeLevel{}, err
		}
		return grade.Archive(version, inUse)
	})
	if err != nil {
		return domain.GradeLevel{}, fmt.Errorf("archive grade level: %w", err)
	}
	return out, nil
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
