package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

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
