// Package application holds access's use cases. It declares the ports it
// needs; module.go binds the adapters to them.
package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Access is what a subject holds in one unit: whether it is a member there,
// whether that membership is read-only (BR-003) and its roles.
type Access struct {
	Foundation       value.ID
	Member, ReadOnly bool
	Roles            []domain.Role
}

// MembershipRepository reads memberships and their roles.
type MembershipRepository interface {
	// Membership reads the subject's access in one unit.
	Membership(ctx context.Context, subject string, unit value.ID) (Access, error)
	// Roles reads the roles the subject holds in any unit.
	Roles(ctx context.Context, subject string) ([]domain.Role, error)
}

// Memberships decides request scopes from memberships. It implements
// tenancy.Resolver.
type Memberships struct {
	repo MembershipRepository
	// seen, when set, keeps every answer read so the authorizer that shares
	// it needs no second query for the same request.
	seen *accessCache
	// localDev lets tenancy.LocalSubject write to every unit. Only true with
	// APP_ENV=local, the one place sign-in may be off.
	localDev bool
}

// NewMemberships returns the membership use cases.
func NewMemberships(repo MembershipRepository, localDev bool) *Memberships {
	return &Memberships{repo: repo, localDev: localDev}
}

// Resolve implements tenancy.Resolver.
func (m *Memberships) Resolve(ctx context.Context, subject string, unit value.ID) (tenancy.Scope, error) {
	if m.localDev && subject == tenancy.LocalSubject {
		return tenancy.Scope{Subject: subject, Unit: unit, Write: true}, nil
	}
	a, err := m.repo.Membership(ctx, subject, unit)
	if err != nil {
		return tenancy.Scope{}, err
	}
	if m.seen != nil {
		m.seen.put(subject, unit, a)
	}
	if !a.Member {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	write := false
	for _, role := range a.Roles {
		if !role.ReadOnly() {
			write = true
			break
		}
	}
	return tenancy.Scope{Subject: subject, Unit: unit, Foundation: a.Foundation, Write: write && !a.ReadOnly}, nil
}

// RequiresMFA checks roles across all active memberships before unit selection.
func (m *Memberships) RequiresMFA(ctx context.Context, account value.ID) (bool, error) {
	roles, err := m.repo.Roles(ctx, account.String())
	if err != nil {
		return false, fmt.Errorf("check MFA roles: %w", err)
	}
	for _, role := range roles {
		if role.RequiresMFA() {
			return true, nil
		}
	}
	return false, nil
}
