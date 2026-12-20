// Command job runs one task to completion and exits (Cloud Run Jobs).
//
//	job migrate         apply every module's migrations (before each deploy)
//	job seed            seed local, development or staging from the demo scenario
//	job seed --entitlements <unit-id>  seed only the agreement and activations for an existing unit
//	job <name>          run a scheduled job: backup, reconcile, restore-drill
//	job version         print the build version
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = "usage: job <migrate|seed|backup|reconcile|restore-drill|version>"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 3 && args[0] == "seed" && args[1] == "--entitlements" && args[2] != "" {
		return runSeed(ctx, version, os.LookupEnv, args[2])
	}
	if len(args) > 1 && args[0] == "finance.expire_debit_requests" {
		return expireDebits(ctx, args[1:])
	}
	if len(args) != 1 {
		return errors.New(usage)
	}
	if args[0] == "seed" {
		return runSeed(ctx, version, os.LookupEnv, "")
	}
	cfg, log, err := app.Boot(version)
	if err != nil {
		return err
	}
	switch args[0] {
	case "migrate":
		if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.Migrate).Err(); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
		return nil
	case "version":
		fmt.Println(cfg.Version)
		return nil
	}
	fn, err := scheduled(args[0])
	if err != nil {
		return err
	}
	if err := fn(ctx, cfg, log.With("unit", args[0])); err != nil {
		return fmt.Errorf("job %s: %w", args[0], err)
	}
	return nil
}

func expireDebits(ctx context.Context, units []string) error {
	cfg, log, err := app.Boot(version)
	if err != nil {
		return err
	}
	var job finance.DebitExpiry
	application := fx.New(app.Kernel(ctx, cfg, log), modules.All, fx.Populate(&job))
	if err = application.Start(ctx); err != nil {
		return fmt.Errorf("start expiry: %w", err)
	}
	defer func() { _ = application.Stop(ctx) }()
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "finance.expire_debit_requests"})
	var failures []error
	for _, raw := range units {
		id, err := value.ParseID(raw)
		if err == nil {
			err = job.Expire(tenancy.With(ctx, tenancy.Scope{Unit: id, Write: true}))
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("expire unit requests: %w", err))
		}
	}
	return errors.Join(failures...)
}
