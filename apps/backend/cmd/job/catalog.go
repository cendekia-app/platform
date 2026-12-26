package main

import (
	"context"
	"errors"
	"log/slog"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// Use the migration command's embedded release catalogue. Modules without a schema
// do not register migrations. Never pass the privileged archive URL to modules.
func checkCatalogue(ctx context.Context, versions map[string]int64) error {
	cfg := config.Config{Env: config.Local, DatabaseURL: "postgres://catalog.invalid/catalog", DBMaxConns: 1}
	a := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), modules.All, fx.Invoke(func(in app.MigrationsIn) error {
		if len(in.All) == 0 {
			return errors.New("empty release catalogue")
		}
		for _, m := range in.All {
			if versions[m.Schema] <= 0 {
				return errors.New("missing migrated schema")
			}
		}
		return nil
	}))
	defer func() { _ = a.Stop(context.WithoutCancel(ctx)) }()
	if a.Err() != nil {
		return errors.New("incomplete release catalogue")
	}
	return nil
}
