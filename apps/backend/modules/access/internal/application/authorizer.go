package application

import (
	"context"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Console membership is always read fresh. Tenant roles never grant it.
type ConsoleMembership interface {
	ConsoleMember(context.Context, string) (bool, error)
}

// Authorizer decides permissions from the role × permission matrix (spec 0005).
// It implements authz.Authorizer.
//
// On a unit route it uses the caller's roles in that unit; on a route without
// a unit, the roles the caller holds in any unit. Reads use answers up to ttl
// old, so a warm cache costs no query (NFR-002); every other permission reads
// the roles again, so a revoked role never writes.
type Authorizer struct {
	Console  ConsoleMembership
	repo     MembershipRepository
	cache    *accessCache
	localDev bool
}

// NewAuthorizer returns an Authorizer remembering answers for ttl. It shares
// its cache with m, so a scope just resolved needs no second query.
func NewAuthorizer(repo MembershipRepository, m *Memberships, ttl time.Duration, clock value.Clock, localDev bool) *Authorizer {
	c := newAccessCache(ttl, clock)
	if m != nil {
		m.seen = c
	}
	return &Authorizer{repo: repo, cache: c, localDev: localDev}
}

// Authorize implements authz.Authorizer.
func (a *Authorizer) Authorize(ctx context.Context, permission string) error {
	_, err := a.hold(ctx, permission)
	return err
}

// AuthorizeRole returns the role from the same decision used to admit a request.
// Several own relations together answer as "teller,homeroom_teacher": which of
// them matches depends on the row.
func (a *Authorizer) AuthorizeRole(ctx context.Context, permission string) (string, error) {
	h, err := a.hold(ctx, permission)
	return h.role, err
}

type holding struct {
	role      string
	fresh     bool
	all       bool
	relations []domain.Relation
}

// hold decides permission for the caller like Authorize and says how they
// hold it, so Can and Filter can apply the relations of own cells.
func (a *Authorizer) hold(ctx context.Context, permission string) (holding, error) {
	if s, ok := tenancy.From(ctx); ok && s.Family() {
		role, held := domain.Family(permission, s.Self)
		if subject, signed := tenancy.SubjectFrom(ctx); !signed || subject != s.Subject || !held {
			return holding{}, fmt.Errorf("%w: %s for a child", authz.ErrForbidden, permission)
		}
		return holding{role: string(role), fresh: true}, nil
	}
	if domain.Implicit(permission) {
		return holding{all: true}, nil
	}
	if _, ok := domain.Pilot(permission); !ok {
		return holding{}, fmt.Errorf("%w: %s is not an active permission", authz.ErrForbidden, permission)
	}
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return holding{}, fmt.Errorf("%w: no subject", authz.ErrForbidden)
	}
	if a.localDev && subject == tenancy.LocalSubject {
		return holding{all: true}, nil
	}
	_, inUnit := tenancy.From(ctx)
	if domain.ConsoleOnly(permission) || (tenancy.IsConsoleIdentity(ctx) && !inUnit && domain.ConsoleGrant(permission)) {
		return a.consoleAccess(ctx, subject, permission)
	}
	return a.holdTenant(ctx, subject, permission)
}
func (a *Authorizer) holdTenant(ctx context.Context, subject, permission string) (holding, error) {
	scope, inUnit := tenancy.From(ctx)
	if tenancy.IsConsoleIdentity(ctx) && inUnit {
		if scope.Subject == subject && scope.SupportGrantID != (value.ID{}) && domain.Supports(scope.Support, permission) {
			return holding{all: true, fresh: true, role: "support"}, nil
		}
		return holding{}, authz.ErrForbidden
	}
	if inUnit && len(scope.Units) > 0 {
		return a.holdFoundation(ctx, scope, subject, permission)
	}
	fresh := !domain.IsRead(permission)
	refresh := fresh || authz.NeedsFreshReads(ctx)
	acc, err := a.access(ctx, subject, scope.Unit, inUnit, !refresh)
	if err != nil {
		return holding{}, err
	}
	if inUnit && (!acc.Member || (acc.ReadOnly && fresh)) {
		return holding{}, fmt.Errorf("%w: %s in this unit", authz.ErrForbidden, permission)
	}
	h, held := holdingOf(acc.Roles, permission)
	h.fresh = refresh
	if !held {
		return holding{}, fmt.Errorf("%w: no role holds %s", authz.ErrForbidden, permission)
	}
	return h, nil
}

// Every readable unit must grant the permission independently.
func (a *Authorizer) holdFoundation(ctx context.Context, scope tenancy.Scope, subject, permission string) (holding, error) {
	if !domain.IsRead(permission) || scope.Subject != subject {
		return holding{}, authz.ErrForbidden
	}
	var result holding
	for _, unit := range scope.Units {
		acc, err := a.access(ctx, subject, unit, true, !authz.NeedsFreshReads(ctx))
		if err != nil {
			return holding{}, err
		}
		h, held := holdingOf(acc.Roles, permission)
		result = h
		if !acc.Member || !held || !h.all {
			return holding{}, authz.ErrForbidden
		}
	}
	return result, nil
}

// holdingOf is how roles hold permission together; held is false when none
// holds it.
func holdingOf(roles []domain.Role, permission string) (h holding, held bool) {
	for _, r := range roles {
		switch domain.Holds(r, permission) {
		case domain.CellAll:
			return holding{all: true, role: string(r)}, true
		case domain.CellOwn:
			if held {
				h.role += ","
			}
			h.role += string(r)
			held = true
			h.relations = append(h.relations, domain.RelationOf(r, permission))
		case domain.CellNone, domain.CellSupportRead, domain.CellSupportWrite, domain.CellConsole:
			// Support and console access come from grants (ST-04.7), not roles.
		}
	}
	return h, held
}

// access returns the subject's access in unit, or in any unit when inUnit is
// false, from the cache when cached is true and the answer is warm.
func (a *Authorizer) access(ctx context.Context, subject string, unit value.ID, inUnit, cached bool) (Access, error) {
	if !inUnit {
		unit = value.ID{}
	}
	if cached {
		if acc, ok := a.cache.get(subject, unit); ok {
			return acc, nil
		}
	}
	var acc Access
	var err error
	if inUnit {
		acc, err = a.repo.Membership(ctx, subject, unit)
	} else {
		var roles []domain.Role
		roles, err = a.repo.Roles(ctx, subject)
		acc = Access{Member: len(roles) > 0, Roles: roles}
	}
	if err != nil {
		return Access{}, fmt.Errorf("read access: %w", err)
	}
	a.cache.put(subject, unit, acc)
	return acc, nil
}

var _ authz.Authorizer = (*Authorizer)(nil)

// Catalogue lists the permissions of spec 0005's catalogue for the kernel's
// start-up check. It implements authz.Catalogue.
type Catalogue struct{}

// Declared implements authz.Catalogue.
func (Catalogue) Declared(permission string) bool {
	return domain.Known(permission) || domain.Implicit(permission)
}

// ConsoleGrant implements authz.Catalogue.
func (Catalogue) ConsoleGrant(permission string) bool { return domain.ConsoleGrant(permission) }

// ConsoleOnly implements authz.Catalogue.
func (Catalogue) ConsoleOnly(permission string) bool { return domain.ConsoleOnly(permission) }

var _ authz.Catalogue = Catalogue{}

func (a *Authorizer) consoleAccess(ctx context.Context, subject, permission string) (holding, error) {
	if tenancy.IsConsoleIdentity(ctx) && a.Console != nil {
		ok, err := a.Console.ConsoleMember(ctx, subject)
		if err != nil {
			return holding{}, fmt.Errorf("check console membership: %w", err)
		}
		if ok {
			return holding{all: true, fresh: true, role: "console"}, nil
		}
	}
	return holding{}, fmt.Errorf("%w: %s needs console staff", authz.ErrForbidden, permission)
}
