package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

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
