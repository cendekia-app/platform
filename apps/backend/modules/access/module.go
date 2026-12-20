// Package access owns roles, permissions and relationships such as
// guardian–student and homeroom teacher–class (roadmap EP-04). Authorisation is
// decided here, never in Clerk metadata. Today it holds memberships, which
// decide every tenant request's scope: the kernel asks it through
// tenancy.Resolver.
package access

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "access"

// scopeTTL is how long a membership or role answer is remembered for reads: a
// removed member or role loses read access within it. Writes always read again.
const scopeTTL = time.Minute

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the access module. It provides the kernel's tenancy.Resolver,
// authz.Authorizer and authz.Catalogue, and documents its operations (spec
// 0005) as contract stubs.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform},
	fx.Provide(
		fx.Private,
		postgres.NewMembershipRepository,
		func(repo *postgres.MembershipRepository) application.MembershipRepository { return repo },
		fx.Annotate(func(repo application.MembershipRepository, cfg config.Config, d tenancy.Directory) *application.Memberships {
			m := application.NewMemberships(repo, cfg.Env == config.Local)
			m.Directory = d
			return m
		}, fx.ParamTags("", "", `optional:"true"`)),
	),
	fx.Provide(
		func(m *application.Memberships) MFARequirements { return m },
		func(m *application.Memberships, clock value.Clock) tenancy.Resolver {
			return tenancy.Cached(m, scopeTTL, clock)
		},
		func(repo *postgres.MembershipRepository, m *application.Memberships, clock value.Clock, cfg config.Config) *application.Authorizer {
			a := application.NewAuthorizer(repo, m, scopeTTL, clock, cfg.Env == config.Local)
			a.Console = repo
			return a
		},
		func(a *application.Authorizer) authz.Authorizer { return a },
		newService,
		fx.Annotate(func(s *service) *service { return s }, fx.As(new(Service))),
		func(s *service) RelationBinder { return s },
		func() authz.Catalogue { return application.Catalogue{} },
	),
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Access API",
			Description: "Roles, permissions and who holds them where. A member's access in a unit drives what the web app " +
				"shows; operators and principals grant roles; principals let Cendekia support act in their unit for a limited time.",
			Tags:      []*huma.Tag{{Name: "access", Description: "Peran, akses pengguna dan akses dukungan"}},
			Contracts: http.RegisterContracts}
	}),
	app.ProvideMigrations(Name, migrations),
)

type service struct {
	*application.Memberships
	repo      *postgres.MembershipRepository
	relations *application.Relations
	source    RelationSource
	bind      sync.Once
}

func newService(m *application.Memberships, repo *postgres.MembershipRepository, a *application.Authorizer, clock value.Clock) *service {
	return &service{Memberships: m, repo: repo, relations: application.NewRelations(a, nil, nil, scopeTTL, clock)}
}

func (s *service) Bind(source RelationSource) {
	s.bind.Do(func() { s.source = source; s.relations.Bind(source) })
}

func (s *service) Invalidate(ctx context.Context, e event.Event, staff []value.ID, student *value.ID) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit != e.UnitID || scope.Unit == (value.ID{}) {
		return ErrForbidden
	}
	return s.repo.Invalidate(ctx, e, func() {
		if student != nil {
			s.relations.EnrolmentChanged(*student)
		}
		s.relations.HomeroomAssigned(staff...)
	})
}

func decision(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, application.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, application.ErrSamePerson):
		return ErrSamePerson
	default:
		return ErrForbidden
	}
}

func validScope(ctx context.Context, permission string) bool {
	scope, ok := tenancy.From(ctx)
	subject, signed := tenancy.SubjectFrom(ctx)
	return ok && signed && scope.Subject == subject && (scope.Unit != (value.ID{}) || len(scope.Units) > 0) && (domain.IsRead(permission) || scope.Write)
}

func (s *service) Can(ctx context.Context, permission string, t Target) error {
	if !validScope(ctx, permission) {
		return ErrForbidden
	}
	return decision(s.relations.Can(ctx, permission, application.Target(t)))
}

func (s *service) Filter(ctx context.Context, permission string, on value.Date) (Filter, error) {
	if !validScope(ctx, permission) {
		return Filter{}, ErrForbidden
	}
	f, err := s.relations.Filter(ctx, permission, on)
	return Filter(f), decision(err)
}

func (s *service) CurrentStaff(ctx context.Context) (value.ID, error) {
	id, err := s.relations.CurrentStaff(ctx)
	return id, decision(err)
}

func (s *service) ClassGroupsOf(ctx context.Context, staff value.ID) ([]value.ID, error) {
	groups, err := s.relations.ClassGroupsOf(ctx, staff)
	return groups, decision(err)
}

func (s *service) directory(ctx context.Context) ([]postgres.Member, error) {
	scope, ok := tenancy.From(ctx)
	subject, signed := tenancy.SubjectFrom(ctx)
	if ok && !signed && scope.Subject == event.RelaySubject && scope.Write && scope.Unit != (value.ID{}) && scope.Foundation != (value.ID{}) && len(scope.Units) == 0 {
		return s.repo.Members(ctx)
	}
	if !ok || !signed || subject != scope.Subject {
		return nil, ErrForbidden
	}
	if scope.Unit != (value.ID{}) {
		if _, err := s.relations.Active(ctx, true); err != nil {
			return nil, ErrForbidden
		}
	} else if len(scope.Units) == 0 {
		return nil, ErrForbidden
	}
	return s.repo.Members(ctx)
}

func (s *service) AccountsInUnits(ctx context.Context, units []value.ID) ([]value.ID, error) {
	rows, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	var ids []value.ID
	seen := map[value.ID]bool{}
	for _, m := range rows {
		if slices.Contains(units, m.Unit) && !seen[m.Account] {
			ids = append(ids, m.Account)
			seen[m.Account] = true
		}
	}
	return ids, nil
}

func (s *service) BoardAccounts(ctx context.Context, foundation value.ID) ([]value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Foundation != foundation || foundation == (value.ID{}) {
		return nil, ErrForbidden
	}
	rows, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	var ids []value.ID
	for _, m := range rows {
		if m.ReadOnly && slices.Contains(m.Roles, string(domain.FoundationBoard)) && !slices.Contains(ids, m.Account) {
			ids = append(ids, m.Account)
		}
	}
	return ids, nil
}

func (s *service) MembershipsOf(ctx context.Context, account value.ID) ([]Membership, error) {
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok || subject != account.String() || s.Directory == nil {
		return nil, ErrForbidden
	}
	rows, err := s.repo.FoundationAccess(ctx, subject)
	if err != nil {
		return nil, err
	}
	var result []Membership
	for unit, m := range rows {
		scope, err := s.Resolve(ctx, subject, unit)
		if err != nil {
			return nil, err
		}
		item := Membership{UnitID: unit, FoundationID: scope.Foundation, ReadOnly: !scope.Write}
		for _, role := range m.Roles {
			item.Roles = append(item.Roles, string(role))
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *service) staffInUnit(ctx context.Context, role string, permission string, t Target) ([]value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || s.source == nil {
		return nil, ErrForbidden
	}
	rows, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(m postgres.Member) bool {
		return m.ReadOnly || m.Unit != scope.Unit || (role != "" && !slices.Contains(m.Roles, role))
	})
	return s.staffForMembers(ctx, rows, permission, t)
}

func (s *service) staffForMembers(ctx context.Context, rows []postgres.Member, permission string, t Target) ([]value.ID, error) {
	accounts := make([]value.ID, len(rows))
	for i, m := range rows {
		accounts[i] = m.Account
	}
	staff, err := s.source.StaffForAccounts(ctx, accounts)
	if err != nil {
		return nil, ErrForbidden
	}
	var ids []value.ID
	for _, m := range rows {
		id, found := staff[m.Account]
		if !found {
			continue
		}
		if t.Maker != nil && domain.ExcludesMaker(permission) && staff[*t.Maker] == id {
			continue
		}
		if permission != "" {
			allowed, err := s.relations.Holder(ctx, m.Account, id, m.Roles, permission, application.Target(t))
			if err != nil {
				return nil, ErrForbidden
			}
			if !allowed {
				continue
			}
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *service) MembersWithRole(ctx context.Context, role string) ([]value.ID, error) {
	if _, ok := domain.ParseRole(role); !ok {
		return nil, ErrForbidden
	}
	return s.staffInUnit(ctx, role, "", Target{})
}

func (s *service) HoldersOf(ctx context.Context, permission string, t Target) ([]value.ID, error) {
	if _, ok := domain.Pilot(permission); !ok {
		return nil, ErrForbidden
	}
	return s.staffInUnit(ctx, "", permission, t)
}

func (s *service) CanGrant(ctx context.Context, roles []string) error {
	a, err := s.relations.Active(ctx, false)
	if err != nil || len(roles) == 0 {
		return ErrRoleNotGrantable
	}
	for _, key := range roles {
		role, ok := domain.ParseRole(key)
		if !ok || !slices.ContainsFunc(role.GrantableBy(), func(r domain.Role) bool { return slices.Contains(a.Roles, r) }) {
			return ErrRoleNotGrantable
		}
	}
	return nil
}

func (s *service) IsLastOperator(ctx context.Context, account value.ID) (bool, error) {
	if _, err := s.relations.Active(ctx, false); err != nil {
		return false, ErrForbidden
	}
	rows, err := s.directory(ctx)
	if err != nil {
		return false, err
	}
	found := false
	for _, m := range rows {
		if !m.ReadOnly && slices.Contains(m.Roles, string(domain.Operator)) {
			if m.Account != account {
				return false, nil
			}
			found = true
		}
	}
	return found, nil
}

// Invitation acceptance and transactional board grants belong to ST-04.6.
func (*service) GrantFromInvitation(context.Context, pgx.Tx, value.ID, value.ID, []string) error {
	return fmt.Errorf("ST-04.6 invitation grants: %w", ErrForbidden)
}
func (*service) GrantBoard(context.Context, pgx.Tx, value.ID, value.ID) error {
	return fmt.Errorf("ST-04.6 board grants: %w", ErrForbidden)
}
