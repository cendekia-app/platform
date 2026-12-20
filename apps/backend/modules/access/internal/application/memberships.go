// Package application holds access's use cases. It declares the ports it
// needs; module.go binds the adapters to them.
package application

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Access is what a subject holds in one unit: whether it is a member there,
// whether that membership is read-only (BR-003) and its roles.
type Access struct {
	Member, ReadOnly bool
	Roles            []domain.Role
}

// MembershipRepository reads memberships and their roles.
type MembershipRepository interface {
	FoundationAccess(context.Context, string) (map[value.ID]Access, error)
	// Membership reads the subject's access in one unit.
	Membership(ctx context.Context, subject string, unit value.ID) (Access, error)
	// Roles reads the roles the subject holds in any unit.
	Roles(ctx context.Context, subject string) ([]domain.Role, error)
}

// Memberships decides request scopes from memberships. It implements
// tenancy.Resolver.
type Memberships struct {
	Support interface {
		Support(context.Context, string, value.ID) (tenancy.Scope, error)
	}
	repo      MembershipRepository
	Directory tenancy.Directory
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
	if tenancy.IsConsoleIdentity(ctx) {
		if m.Support == nil {
			return tenancy.Scope{}, tenancy.ErrForbidden
		}
		grant, err := m.Support.Support(ctx, subject, unit)
		if err != nil {
			return tenancy.Scope{}, err
		}
		scope, err := m.unitScope(ctx, subject, unit, grant.Write)
		if err != nil {
			return tenancy.Scope{}, err
		}
		scope.Support, scope.SupportGrantID = grant.Support, grant.SupportGrantID
		return scope, nil
	}
	if m.localDev && subject == tenancy.LocalSubject {
		return m.unitScope(ctx, subject, unit, true)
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
	return m.unitScope(ctx, subject, unit, write && !a.ReadOnly)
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

func (m *Memberships) unitScope(ctx context.Context, subject string, unit value.ID, write bool) (tenancy.Scope, error) {
	s := tenancy.Scope{Subject: subject, Unit: unit, Write: write}
	if m.Directory != nil {
		bindings, err := m.Directory.Bindings(tenancy.With(ctx, tenancy.Scope{Subject: subject, Unit: unit}))
		if err != nil {
			return tenancy.Scope{}, err
		}
		s.Foundation = bindings[unit]
		if s.Foundation == (value.ID{}) {
			return tenancy.Scope{}, tenancy.ErrForbidden
		}
	}
	return s, nil
}

// ResolveFoundation intersects the subject's memberships with org's stored
// ancestry. The header alone never grants visibility to a unit.
func (m *Memberships) ResolveFoundation(ctx context.Context, subject string, f value.ID) (tenancy.Scope, error) {
	if m.Directory == nil || subject == "" || f == (value.ID{}) {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	members, err := m.repo.FoundationAccess(ctx, subject)
	if err != nil {
		return tenancy.Scope{}, err
	}
	ids := slices.SortedFunc(maps.Keys(members), func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	if len(ids) == 0 {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	bindings, err := m.Directory.Bindings(tenancy.With(ctx, tenancy.Scope{Subject: subject, Units: ids}))
	if err != nil {
		return tenancy.Scope{}, err
	}
	s := tenancy.Scope{Subject: subject, Foundation: f}
	for _, id := range ids {
		if bindings[id] == f {
			if m.seen != nil {
				m.seen.put(subject, id, members[id])
			}
			s.Units = append(s.Units, id)
		}
	}
	if len(s.Units) == 0 {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	return s, nil
}
