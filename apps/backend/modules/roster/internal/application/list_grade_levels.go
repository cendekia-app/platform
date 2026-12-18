package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// List returns the unit's grade levels by position; archived ones only when
// includeArchived.
func (g *GradeLevels) List(ctx context.Context, includeArchived bool) ([]domain.GradeLevel, error) {
	grades, err := g.store.GradeLevels(ctx, includeArchived)
	if err != nil {
		return nil, fmt.Errorf("list grade levels: %w", err)
	}
	return grades, nil
}
