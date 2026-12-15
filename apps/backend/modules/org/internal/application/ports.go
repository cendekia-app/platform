// Package application holds org's use cases. It declares the ports it needs;
// module.go binds the adapters to them.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// ConsoleRepository persists organisation tree nodes inside console scope.
type ConsoleRepository interface {
	EnsureFoundation(ctx context.Context, f domain.Foundation) (domain.Foundation, bool, error)
	EnsureInstitution(ctx context.Context, inst domain.Institution) (domain.Institution, bool, error)
	EnsureUnit(ctx context.Context, u domain.Unit) (domain.Unit, bool, error)
}

// Console holds org's console use cases.
type Console struct {
	repo ConsoleRepository
}

// NewConsole returns Console use cases backed by repo.
func NewConsole(repo ConsoleRepository) *Console { return &Console{repo: repo} }
