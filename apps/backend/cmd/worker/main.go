// Command worker runs background work (Cloud Run service "worker"): the
// outbox relay that delivers every module's events to their handlers.
//
//	worker              run until SIGTERM
//	worker version      print the build version
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cendekia-app/platform/apps/backend/modules/audit"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/cloudtasks"
	"github.com/cendekia-app/platform/apps/backend/adapters/r2"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/integration"

	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/security"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, log, err := app.Boot()
	if err != nil {
		return err
	}
	switch {
	case len(args) == 0:
		if !cfg.IsLocal() && (cfg.RelayURL == "") != (cfg.RelayInvoker == "") {
			return fmt.Errorf("relay worker requires both target and invoker")
		}
		return app.RunUntilSignal(ctx, cfg, "worker", app.Kernel(ctx, cfg, log.With("unit", "worker")), work(cfg))
	case len(args) == 1 && args[0] == "version":
		fmt.Println(cfg.Version)
		return nil
	default:
		return fmt.Errorf("unknown arguments %q; usage: worker [version]", args)
	}
}

// work is everything the worker runs, shared with the test that proves it wires.
func work(cfg config.Config) fx.Option {
	files, err := r2.New(cfg, value.SystemClock{})
	if err != nil {
		return fx.Error(err)
	}
	storage := fx.Options()
	if files != nil {
		storage = fx.Provide(func() importer.Objects { return files }, func() audit.TrailFiles { return files })
	}
	return fx.Options(
		modules.All,
		fx.Provide(func() auth.IdentityProvider { return clerk.New(cfg.ClerkSecretKey) }),
		fx.Provide(func() app.Invoker {
			return &cloudtasks.Identity{Audience: cfg.RelayURL, Invoker: cfg.RelayInvoker, Clock: value.SystemClock{}}
		}),
		storage, importer.Worker, security.Worker, auth.Worker, notify.Worker, finance.Worker, integration.Worker, app.Work,
	)
}
