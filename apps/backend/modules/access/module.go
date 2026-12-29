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
	"github.com/jackc/pgx/v5/pgxpool"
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

// Only dated relation answers are cached. Resolve memberships and roles on every request.
const scopeTTL = time.Minute

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the access module. It provides the kernel's tenancy.Resolver,
// authz.Authorizer and authz.Catalogue, and implements spec
// 0005.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform},
	fx.Provide(
		fx.Private,
		postgres.NewMembershipRepository, newAdministration,
		func(repo *postgres.MembershipRepository) application.MembershipRepository { return repo },
		func(repo application.MembershipRepository, cfg config.Config, admin *postgres.Administration) *application.Memberships {
			m := application.NewMemberships(repo, cfg.Env == config.Local)
			m.Directory = admin.Directory
			m.Support = admin
			return m
		},
	),
	fx.Provide(
		func(m *application.Memberships) MFARequirements { return m },
		func(m *application.Memberships) tenancy.Resolver {
			return m
		},
		func(repo *postgres.MembershipRepository, m *application.Memberships, clock value.Clock, cfg config.Config) *application.Authorizer {
			a := application.NewAuthorizer(repo, m, 0, clock, cfg.Env == config.Local)
			a.Console = repo
			return a
		},
		func(a *application.Authorizer) authz.Authorizer { return a },
		newService,
		fx.Annotate(func(s *service) *service { return s }, fx.As(new(Service))),
		func(s *service) RelationBinder { return s },
		func(s *service) FamilyBinder { return s },
		func(s *service) (Families, tenancy.FamilyResolver) { return &s.families, &s.families },
		func() authz.Catalogue { return application.Catalogue{} },
	),
	app.ProvideRoutes(func(admin *postgres.Administration, s *service) app.Routes {
		var store application.Administration
		if admin.Audit != nil {
			store = admin
		}
		return app.Routes{Module: Name, Title: "Cendekia Access API",
			Description: "Roles, permissions and who holds them where. A member's access in a unit drives what the web app " +
				"shows; operators and principals grant roles; principals let Cendekia support act in their unit for a limited time.",
			Tags: []*huma.Tag{{Name: "access", Description: "Peran, akses pengguna dan akses dukungan"}},
			Contracts: func(c app.Contracts) {
				http.RegisterContracts(c, store, s.staffNames)
				http.RegisterFamily(c, &s.families)
			}}
	}),
	app.ProvideMigrations(Name, migrations), app.ProvideOutbox(Name), fx.Invoke(subscribe),
)

type service struct {
	*application.Memberships
	*postgres.Administration
	repo      *postgres.MembershipRepository
	relations *application.Relations
	source    RelationSource
	bind      sync.Once
	families  application.Families
}

// BindFamilies implements FamilyBinder.
func (s *service) BindFamilies(source FamilySource) { s.families.Source = source }

func newService(admin *postgres.Administration, m *application.Memberships, repo *postgres.MembershipRepository, a *application.Authorizer, clock value.Clock) *service {
	return &service{Administration: admin, Memberships: m, repo: repo, relations: application.NewRelations(a, nil, nil, scopeTTL, clock)}
}

func (s *service) Bind(source RelationSource) {
	s.bind.Do(func() { s.source = source; s.relations.Bind(source) })
}

// staffNames knows no one until Bind, as when the API is only described.
func (s *service) staffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if s.source == nil {
		return nil, nil
	}
	return s.source.StaffNames(ctx, staff)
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
	if scope, ok := tenancy.From(ctx); ok && scope.Family() {
		if t.StudentID == nil || *t.StudentID != scope.Child {
			return ErrNotFound
		}
		if _, held := domain.Family(permission, scope.Self); !held {
			return ErrForbidden
		}
		return nil
	}
	if !validScope(ctx, permission) {
		return ErrForbidden
	}
	return decision(s.relations.Can(ctx, permission, application.Target(t)))
}

func (s *service) Filter(ctx context.Context, permission string, on value.Date) (Filter, error) {
	if scope, ok := tenancy.From(ctx); ok && scope.Family() {
		return Filter{}, ErrForbidden // a guardian names the child; there is no list to limit
	}
	if !validScope(ctx, permission) {
		return Filter{}, ErrForbidden
	}
	f, err := s.relations.Filter(ctx, permission, on)
	return Filter(f), decision(err)
}

func (s *service) CurrentStaff(ctx context.Context) (value.ID, error) {
	id, err := s.relations.CurrentStaff(ctx)
	if err != nil && !errors.Is(err, authz.ErrForbidden) && !errors.Is(err, application.ErrNotFound) {
		return value.ID{}, fmt.Errorf("current staff: %w", err)
	}
	return id, decision(err)
}

func (s *service) CurrentRoles(ctx context.Context) ([]string, error) {
	roles, err := s.relations.CurrentRoles(ctx)
	if err != nil {
		if errors.Is(err, authz.ErrForbidden) {
			return nil, ErrForbidden
		}
		return nil, fmt.Errorf("current roles: %w", err)
	}
	keys := make([]string, len(roles))
	for i, role := range roles {
		keys[i] = string(role)
	}
	return keys, nil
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
	read := s.directory
	if onlySupportedUnit(ctx, units) {
		read = s.repo.Members
	}
	rows, err := read(ctx)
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

// onlySupportedUnit reports whether console staff ask about the one unit their support grant opened. They are no member of it,
// so the member check would refuse the first invitation of a new unit (0005 FR-022).
func onlySupportedUnit(ctx context.Context, units []value.ID) bool {
	scope, ok := tenancy.From(ctx)
	subject, signed := tenancy.SubjectFrom(ctx)
	return ok && signed && subject == scope.Subject && tenancy.IsConsoleIdentity(ctx) &&
		scope.SupportGrantID != (value.ID{}) && scope.Unit != (value.ID{}) && len(units) == 1 && units[0] == scope.Unit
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
	if !ok || subject != account.String() || s.Memberships.Directory == nil {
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
	if tenancy.IsConsoleIdentity(ctx) {
		if err := s.CanOnboard(ctx, roles); err != nil {
			return ErrRoleNotGrantable
		}
		return nil
	}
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

func (s *service) CanMoveSignIn(ctx context.Context, actor, account value.ID) error {
	held, err := s.rolesByUnit(ctx, actor, true)
	if err != nil {
		return err
	}
	wanted, err := s.rolesByUnit(ctx, account, false)
	if err != nil {
		return err
	}
	if !domain.MayGrantAll(held, wanted) {
		return ErrRoleNotGrantable
	}
	return nil
}

func (s *service) rolesByUnit(ctx context.Context, account value.ID, writes bool) (map[value.ID][]domain.Role, error) {
	rows, err := s.repo.FoundationAccess(ctx, account.String())
	if err != nil {
		return nil, err
	}
	roles := make(map[value.ID][]domain.Role, len(rows))
	for unit, m := range rows {
		if !writes || !m.ReadOnly {
			roles[unit] = m.Roles
		}
	}
	return roles, nil
}

type inputs struct {
	fx.In
	Audit     Auditor           `optional:"true"`
	Accounts  Accounts          `optional:"true"`
	Directory tenancy.Directory `optional:"true"`
	Units     BoardDirectory    `optional:"true"`
	Bus       event.Bus         `optional:"true"`
}

func newAdministration(repo *postgres.MembershipRepository, clock value.Clock, in inputs) *postgres.Administration {
	return &postgres.Administration{MembershipRepository: repo, Clock: clock, Audit: in.Audit, Accounts: in.Accounts, Directory: in.Directory, Units: in.Units}
}

type eventResources struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Clock value.Clock   `optional:"true"`
}

// Migration-only applications collect the schema without a bus, pool or clock.
func subscribe(in inputs, resources eventResources) error {
	if in.Bus == nil {
		return nil
	}
	if resources.Pool == nil || resources.Clock == nil {
		return errors.New("access event handlers require a database and clock")
	}
	r := newAdministration(postgres.NewMembershipRepository(resources.Pool, resources.Clock), resources.Clock, in)
	if err := in.Bus.Subscribe("org.unit_created", "access.extend_board", r.UnitCreated); err != nil {
		return err
	}
	return in.Bus.Subscribe("people.staff_assignment_ended", "access.end_assignment", r.AssignmentEnded)
}
