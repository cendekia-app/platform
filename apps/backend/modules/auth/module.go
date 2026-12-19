// Package auth verifies Clerk sessions and maps Clerk users to Cendekia people
// (roadmap EP-02). It stores the signed-in subject with tenancy.WithSubject.
// Clerk handles identity only; roles and permissions live in the access module.
// CBT exam tokens are issued here, not by Clerk.
package auth

import (
	"embed"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "auth"

//go:embed migrations/*.sql
var migrations embed.FS

// identityIn takes the Clerk adapter when the composition root provides one.
type identityIn struct {
	fx.In
	Identity application.IdentityProvider `optional:"true"`
}

// Module is the auth module. It puts session verification in front of every
// route under /api/. With an empty CLERK_SECRET_KEY (local development) every
// request passes and a warning is logged once. It serves the caller account and documents remaining operations
// (spec 0003) as contract stubs.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(http.NewInvitationLimits),
	fx.Provide(fx.Annotate(
		func(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool, roles access.MFARequirements, clock value.Clock, limits *http.InvitationLimits) server.Middleware {
			return limits.Middleware(cfg.ClerkSecretKey, log, application.NewSessions(postgres.Accounts{Pool: pool}, roles, clock))
		},
		fx.ResultTags(`group:"api_middleware"`),
	)),
	fx.Provide(func(pool *pgxpool.Pool, clock value.Clock, in identityIn) *application.StaffInvitations {
		var identity application.IdentityProvider = application.UnwiredIdentity{}
		if in.Identity != nil {
			identity = in.Identity
		}
		// people, access, notify and org provide no services yet, so their ports fail closed.
		return &application.StaffInvitations{
			Store:       postgres.Invitations{Pool: pool, Effects: postgres.UnwiredEffects{}, Clock: clock},
			Permissions: application.UnwiredPermissions{}, Identity: identity, Units: application.UnwiredUnits{}, Clock: clock,
		}
	}),
	app.ProvideRoutes(func(invitations *application.StaffInvitations, limits *http.InvitationLimits) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Auth API",
			Description: "Sign-in, invitations and accounts. Staff get into Cendekia from an emailed invitation; " +
				"operators invite, deactivate and reset accounts of their unit.",
			Tags:      []*huma.Tag{{Name: "auth", Description: "Akun, undangan dan masuk"}},
			Contracts: limits.Contracts(invitations)}
	}),
)
