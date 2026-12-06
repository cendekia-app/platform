// Command api serves the REST API (Cloud Run service "api").
//
//	api                 serve until SIGTERM
//	api openapi <dir>   write every module's openapi.yaml under dir
//	api version         print the build version
package main

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = "usage: api [openapi <dir>|version]"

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
		return app.RunUntilSignal(ctx, cfg, "api", app.Kernel(ctx, cfg, log.With("unit", "api")), modules.All, app.Serve)
	case args[0] == "openapi" && len(args) == 2:
		if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.OpenAPI(args[1])).Err(); err != nil {
			return fmt.Errorf("openapi: %w", err)
		}
		return nil
	case args[0] == "version" && len(args) == 1:
		fmt.Println(cfg.Version)
		return nil
	default:
		return fmt.Errorf("unknown arguments %q; %s", args, usage)
	}
}
