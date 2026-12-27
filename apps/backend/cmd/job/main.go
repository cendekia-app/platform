// Command job runs one task to completion and exits (Cloud Run Jobs).
//
//	job migrate         apply every module's migrations (before each deploy)
//	job erase-address <unit-id> <receipt-ref>  read one address from protected stdin
//	job seed            seed local, development or staging from the demo scenario
//	job seed --entitlements <unit-id>  seed only the agreement and activations for an existing unit
//	job <name>          run a scheduled job: backup, reconcile, restore-drill
//	job version         print the build version
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

const usage = "usage: job <migrate|seed|erase-address|backup|reconcile|restore-drill|version>\njob erase-address <unit-id> <receipt-ref> reads one address from protected stdin. Run once per unit holding the address. Use the support ticket UUID as the receipt reference"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if entitlementSeed(args) {
		return runSeed(ctx, os.LookupEnv, args[2])
	}
	erasing := len(args) == 3 && args[0] == "erase-address"
	if len(args) != 1 && !erasing {
		return errors.New(usage)
	}
	if args[0] == "audit-digest" || args[0] == "audit-verify" {
		return auditJob(ctx, args[0] == "audit-verify")
	}
	if args[0] == "seed" {
		return runSeed(ctx, os.LookupEnv, "")
	}
	if args[0] == "backup" || args[0] == "restore-drill" {
		ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		cfg := config.Config{Env: os.Getenv("APP_ENV"), DatabaseURL: os.Getenv("DATABASE_URL")}
		return jobs[args[0]](ctx, cfg, obs.NewLogger(os.Stdout, "info").With("unit", args[0]))
	}
	cfg, log, err := app.Boot()
	if err != nil {
		return err
	}
	if erasing {
		return eraseAddress(ctx, cfg, log, args[1:], os.Stdin)
	}
	switch args[0] {
	case "privacy-due", "privacy-alerts":
		return privacyJob(ctx, cfg, log, args[0])
	case "migrate":
		return migrate(ctx, cfg, log)
	case "version":
		fmt.Println(cfg.Version)
		return nil
	}
	return runScheduled(ctx, cfg, log, args[0])
}
func privacyJob(ctx context.Context, cfg config.Config, log *slog.Logger, name string) error {
	if name == "privacy-due" && (!cfg.PrivacyEnabled || !cfg.PrivacyRequestsEnabled) {
		return errors.New("request reminders disabled")
	}
	if err := db.CheckRole(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := db.OpenPool(ctx, cfg.DatabaseURL, privacy.Name, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	if name == "privacy-alerts" {
		return privacy.AlertNotices(ctx, pool, log, value.SystemClock{})
	}
	return privacy.PublishDue(ctx, pool, value.SystemClock{})
}
func migrate(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.Migrate).Err(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
func runScheduled(ctx context.Context, cfg config.Config, log *slog.Logger, name string) error {
	fn, err := scheduled(name)
	if err != nil {
		return err
	}
	if err := fn(ctx, cfg, log.With("unit", name)); err != nil {
		return fmt.Errorf("job %s: %w", name, err)
	}
	return nil
}

func entitlementSeed(args []string) bool {
	return len(args) == 3 && args[0] == "seed" && args[1] == "--entitlements" && args[2] != ""
}
