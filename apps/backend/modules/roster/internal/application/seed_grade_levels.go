package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// Seed creates the default grade levels of the unit's level (FR-006).
// Retrying with the same key returns the grade levels as the first request
// returned them; the unit's level is looked up only for a new seed.
func (g *GradeLevels) Seed(ctx context.Context, key string) ([]domain.GradeLevel, error) {
	req, err := gradeRequest{Op: "seed"}.bytes()
	if err != nil {
		return nil, err
	}
	out, err := g.create(ctx, key, req, func(existing []domain.GradeLevel) ([]domain.GradeLevel, error) {
		level, err := g.units.Level(ctx)
		if err != nil {
			return nil, err
		}
		return domain.SeedGradeLevels(level, existing)
	})
	if err != nil {
		return nil, fmt.Errorf("seed grade levels: %w", err)
	}
	return out, nil
}
