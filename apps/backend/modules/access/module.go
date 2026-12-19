// Package access owns roles, permissions and relationships such as
// guardian–student and homeroom teacher–class (roadmap EP-04). Authorisation is
// decided here, never in Clerk metadata. Today it holds memberships, which
// decide every tenant request's scope: the kernel asks it through
// tenancy.Resolver.
package access

import (
	"embed"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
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
		func(repo application.MembershipRepository, m *application.Memberships, clock value.Clock, cfg config.Config) authz.Authorizer {
			return application.NewAuthorizer(repo, m, scopeTTL, clock, cfg.Env == config.Local)
		},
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
