// Package auth verifies Clerk sessions and maps Clerk users to Cendekia people
// (roadmap EP-02). It stores the signed-in subject with tenancy.WithSubject.
// Clerk handles identity only; roles and permissions live in the access module.
// CBT exam tokens are issued here, not by Clerk.
package auth

import (
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "auth"

// Module is the auth module. It puts session verification in front of every
// route under /api/. With an empty CLERK_SECRET_KEY (local development) every
// request passes and a warning is logged once. It documents its operations
// (spec 0003) as contract stubs.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access"}},
	fx.Provide(fx.Annotate(
		func(cfg config.Config, log *slog.Logger) server.Middleware {
			return http.Middleware(cfg.ClerkSecretKey, log)
		},
		fx.ResultTags(`group:"api_middleware"`),
	)),
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Auth API",
			Description: "Sign-in, invitations and accounts. Staff get into Cendekia from an emailed invitation; " +
				"operators invite, deactivate and reset accounts of their unit.",
			Tags:      []*huma.Tag{{Name: "auth", Description: "Akun, undangan dan masuk"}},
			Contracts: http.RegisterContracts}
	}),
)
