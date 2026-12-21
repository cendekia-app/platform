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

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"

	"github.com/cendekia-app/platform/apps/backend/modules/notify"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, log, err := app.Boot(version)
	if err != nil {
		return err
	}
	switch {
	case len(args) == 0:
		return app.RunUntilSignal(ctx, cfg, "worker", app.Kernel(ctx, cfg, log.With("unit", "worker")), modules.All, fx.Provide(func() auth.IdentityProvider { return clerk.New(cfg.ClerkSecretKey) }), auth.Worker, notify.Worker, finance.Worker, app.Work)
	case len(args) == 1 && args[0] == "version":
		fmt.Println(cfg.Version)
		return nil
	default:
		return fmt.Errorf("unknown arguments %q; usage: worker [version]", args)
	}
}
