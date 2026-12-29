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
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
)

// Use a separate worker login. Reconcile's ledger login never gains relay privileges.
func sweep(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if cfg.RelayDatabaseURL == "" {
		if cfg.IsLocal() {
			return nil
		}
		return errors.New("pilot-usage: missing nightly relay login")
	}
	consoleURL := cfg.ConsoleDatabaseURL
	cfg.DatabaseURL = cfg.RelayDatabaseURL
	cfg.ConsoleDatabaseURL = ""
	if err := db.CheckRole(ctx, cfg.DatabaseURL); err != nil {
		return errors.New("pilot-usage: invalid nightly relay login")
	}
	var relay *event.Relay
	var usage finance.UsageStep
	a := fx.New(app.Kernel(ctx, cfg, log), modules.All, fx.Provide(app.NewRelay, func() auth.IdentityProvider { return clerk.New(cfg.ClerkSecretKey) }), auth.Worker, notify.RelayConsumers, fx.Populate(&relay, &usage))
	if err := a.Start(ctx); err != nil {
		return errors.New("start nightly relay and pilot-usage")
	}
	defer func() { _ = a.Stop(context.WithoutCancel(ctx)) }()
	relayErr := relay.Sweep(ctx)
	if err := usage(ctx, consoleURL); err != nil {
		// The job prints returned errors. Directory and database errors can contain staff data.
		return errors.Join(relayErr, errors.New("pilot-usage: refresh weekly savings snapshots failed"))
	}
	return relayErr
}
