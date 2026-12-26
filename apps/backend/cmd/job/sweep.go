package main

import (
	"context"
	"errors"
	"log/slog"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
)

// Use a separate worker login. Reconcile's ledger login never gains relay privileges.
func sweep(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if cfg.RelayDatabaseURL == "" {
		if cfg.IsLocal() || cfg.RelayURL == "" {
			return nil
		}
		return errors.New("missing nightly relay login")
	}
	cfg.DatabaseURL = cfg.RelayDatabaseURL
	cfg.ConsoleDatabaseURL = ""
	if err := db.CheckRole(ctx, cfg.DatabaseURL); err != nil {
		return errors.New("invalid nightly relay login")
	}
	var relay *event.Relay
	a := fx.New(app.Kernel(ctx, cfg, log), modules.All, fx.Provide(app.NewRelay, func() auth.IdentityProvider { return clerk.New(cfg.ClerkSecretKey) }), auth.Worker, notify.RelayConsumers, fx.Populate(&relay))
	if err := a.Start(ctx); err != nil {
		return errors.New("start nightly relay")
	}
	defer func() { _ = a.Stop(context.WithoutCancel(ctx)) }()
	return relay.Sweep(ctx)
}
