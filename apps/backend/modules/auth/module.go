// Package auth verifies Clerk sessions and maps Clerk users to Cendekia people
// (roadmap EP-02). It stores the signed-in subject with tenancy.WithSubject.
// Clerk handles identity only; roles and permissions live in the access module.
// CBT exam tokens are issued here, not by Clerk.
package auth

import (
	"log/slog"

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
// request passes and a warning is logged once.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform},
	fx.Provide(fx.Annotate(
		func(cfg config.Config, log *slog.Logger) server.Middleware {
			return http.Middleware(cfg.ClerkSecretKey, log)
		},
		fx.ResultTags(`group:"api_middleware"`),
	)),
)
