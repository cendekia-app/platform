// Package application holds access's use cases. It declares the ports it
// needs; module.go binds the adapters to them.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MembershipRepository reads whether a subject belongs to a unit.
type MembershipRepository interface {
	Membership(ctx context.Context, subject string, unit value.ID) (member, readOnly bool, err error)
}

// Memberships decides request scopes from memberships. It implements
// tenancy.Resolver.
type Memberships struct {
	repo MembershipRepository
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
	member, readOnly, err := m.repo.Membership(ctx, subject, unit)
	if err != nil {
		return tenancy.Scope{}, err
	}
	if !member {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	return tenancy.Scope{Subject: subject, Unit: unit, Write: !readOnly}, nil
}
