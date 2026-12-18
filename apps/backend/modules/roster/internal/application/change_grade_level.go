package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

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
