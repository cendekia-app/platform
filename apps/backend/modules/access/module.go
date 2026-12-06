// Package access owns roles, permissions and relationships such as
// guardian–student and homeroom teacher–class (roadmap EP-04). Authorisation is
// decided here, never in Clerk metadata. Today it holds memberships, which
// decide every tenant request's scope: the kernel asks it through
// tenancy.Resolver.
package access

import (
	"embed"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "access"

// scopeTTL is how long a membership answer is remembered: a removed member
// loses access within it.
const scopeTTL = time.Minute

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the access module. It provides the kernel's tenancy.Resolver.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform},
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewMembershipRepository, fx.As(new(application.MembershipRepository))),
		func(repo application.MembershipRepository, cfg config.Config) *application.Memberships {
			return application.NewMemberships(repo, cfg.Env == config.Local)
		},
	),
	fx.Provide(func(m *application.Memberships, clock value.Clock) tenancy.Resolver {
		return tenancy.Cached(m, scopeTTL, clock)
	}),
	app.ProvideMigrations(Name, migrations),
)
