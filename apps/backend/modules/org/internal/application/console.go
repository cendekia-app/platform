package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// EnsureFoundation creates f if its ID does not exist yet, otherwise returns
// the existing record with created = false.
func (c *Console) EnsureFoundation(ctx context.Context, id value.ID, name string) (domain.Foundation, bool, error) {
	f, err := domain.ValidateFoundation(id, name)
	if err != nil {
		return domain.Foundation{}, false, err
	}
	out, created, err := c.repo.EnsureFoundation(ctx, f)
	if err != nil {
		return domain.Foundation{}, false, fmt.Errorf("ensure foundation: %w", err)
	}
	return out, created, nil
}

// EnsureInstitution creates inst if its ID does not exist yet, otherwise
// returns the existing record with created = false.
func (c *Console) EnsureInstitution(ctx context.Context, id, foundationID value.ID, name string) (domain.Institution, bool, error) {
	inst, err := domain.ValidateInstitution(id, foundationID, name)
	if err != nil {
		return domain.Institution{}, false, err
	}
	out, created, err := c.repo.EnsureInstitution(ctx, inst)
	if err != nil {
		return domain.Institution{}, false, fmt.Errorf("ensure institution: %w", err)
	}
	return out, created, nil
}

// EnsureUnit creates u if its ID does not exist yet, otherwise returns the
// existing record with created = false.
func (c *Console) EnsureUnit(ctx context.Context, in domain.Unit) (domain.Unit, bool, error) {
	u, err := domain.ValidateUnit(in)
	if err != nil {
		return domain.Unit{}, false, err
	}
	out, created, err := c.repo.EnsureUnit(ctx, u)
	if err != nil {
		return domain.Unit{}, false, fmt.Errorf("ensure unit: %w", err)
	}
	return out, created, nil
}
