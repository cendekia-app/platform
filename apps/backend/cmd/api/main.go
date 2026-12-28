// Command api serves the REST API (Cloud Run service "api").
//
//	api                 serve until SIGTERM
//	api openapi <dir>   write every module's openapi.yaml under dir
//	api version         print the build version
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/cendekia-app/platform/apps/backend/modules/admission"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/cloudtasks"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/adapters/fingerspot"
	"github.com/cendekia-app/platform/apps/backend/adapters/r2"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

const usage = "usage: api [openapi <dir>|version]"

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
		warnBalancer(cfg, log)
		ctx, err = withRelay(ctx, cfg, log)
		if err != nil {
			return err
		}
		files, err := r2.New(cfg, value.SystemClock{})
		if err != nil {
			return err
		}
		storage := fx.Options()
		if files != nil {
			storage = fx.Options(fx.Provide(func() document.LogoObjects { return files }, func() importer.Objects { return files }, func() audit.TrailFiles { return files }, func() admission.Files { return files }, func() communication.Files { return files }))
		}
		return app.RunUntilSignal(ctx, cfg, "api", app.Kernel(ctx, cfg, log.With("unit", "api")), modules.All, storage, fx.Provide(func() auth.IdentityProvider { return clerk.New(cfg.ClerkSecretKey) }), fx.Provide(func() attendance.CardReader { return fingerspot.Reader{} }), app.Serve)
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

func warnBalancer(cfg config.Config, log *slog.Logger) {
	if cfg.CloudRunService != "" && cfg.CloudRunBalancerIP == "" {
		log.Warn("CLOUD_RUN_BALANCER_IP is unset. Notification rate limits assume direct Cloud Run traffic and may group clients behind a load balancer.")
	}
}

// Leave existing polling deployments unchanged until Cloud Tasks is configured.
func withRelay(ctx context.Context, cfg config.Config, log *slog.Logger) (context.Context, error) {
	if !cfg.IsLocal() && (cfg.RelayURL != "" || cfg.RelayQueue != "" || cfg.RelayInvoker != "") {
		q, err := cloudtasks.New(cfg, value.SystemClock{}, job.NewLocalQueue(log))
		if err != nil {
			return ctx, err
		}
		ctx = db.WithOutboxCommit(ctx, func(ctx context.Context) {
			if err := event.RequestRelay(context.WithoutCancel(ctx), q); err != nil {
				log.ErrorContext(ctx, "relay task enqueue failed")
			}
		})
	}

	return ctx, nil
}
