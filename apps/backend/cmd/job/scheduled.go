package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/adapters/r2"
	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// jobFunc is one scheduled Cloud Run Job. It runs to completion and exits.
type jobFunc func(ctx context.Context, cfg config.Config, log *slog.Logger) error

// jobs lists the jobs Cloud Scheduler triggers; its free tier covers exactly
// three.
var jobs = map[string]jobFunc{
	// backup: pg_dump -Fc, encrypt with age, upload to the backup bucket in R2.
	"backup": backup,
	// reconcile: check that every journal balances and every balance matches
	// its entries, per unit.
	"reconcile": reconcile,
	// restore-drill: restore the latest backup into a scratch database inside
	// the production project (spec 0002; production data never leaves it), check ledger
	// invariants and record how long the restore took (RTO evidence).
	"restore-drill": restoreDrill,
}

// scheduled returns the named job, or an error listing the valid names.
func scheduled(name string) (jobFunc, error) {
	fn, ok := jobs[name]
	if !ok {
		names := make([]string, 0, len(jobs))
		for n := range jobs {
			names = append(names, n)
		}
		slices.Sort(names)
		return nil, fmt.Errorf("unknown job %q (valid: migrate, %v)", name, names)
	}
	return fn, nil
}

// reconcile checks every unit's ledger once (spec 0011). DATABASE_URL is the
// reconcile login, a member of cendekia_reconcile only. A unit with a
// difference or a failure is logged, not returned: the run still finishes.
func reconcile(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if err := db.CheckRole(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := db.OpenPool(ctx, cfg.DatabaseURL, finance.Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	n := ledger.Nightly{Pool: pool, Clock: value.SystemClock{}, Log: log, Schema: finance.Name}
	if _, err := n.Run(ctx); err != nil {
		return fmt.Errorf("reconcile: %w", err)
	}
	pocketErr := reconcilePocketMoney(ctx, cfg, log)
	feesErr := finance.ReconcileFees(ctx, pool, value.SystemClock{}, log)
	notifyErr := notify.Retain(ctx, cfg.DatabaseURL, value.SystemClock{})
	consoleErr := billing.Retain(ctx, cfg.ConsoleDatabaseURL, value.SystemClock{})
	if errors.Is(consoleErr, billing.ErrConsoleUnconfigured) {
		log.WarnContext(ctx, billing.ErrConsoleUnconfigured.Error())
		consoleErr = nil
	}
	noticesErr := entitlement.RunNotices(ctx, cfg.ConsoleDatabaseURL, value.SystemClock{})
	if errors.Is(noticesErr, entitlement.ErrConsoleUnconfigured) {
		log.WarnContext(ctx, entitlement.ErrConsoleUnconfigured.Error())
		noticesErr = nil
	}
	authErr := auth.Maintain(ctx, cfg.DatabaseURL, clerk.New(cfg.ClerkSecretKey), value.SystemClock{})
	// document.purge_uploads shares the nightly scheduler and reconcile role.
	files, uploadErr := r2.New(cfg, value.SystemClock{})
	if files != nil {
		uploadErr = document.PurgeUploads(ctx, pool, files)
	} else if uploadErr == nil {
		log.WarnContext(ctx, "upload purge disabled without R2")
	}
	return errors.Join(sweep(ctx, cfg, log), pocketErr, feesErr, uploadErr, authErr, purgeIdentifiers(ctx, cfg, log, people.PurgeIdentifiers), notifyErr, consoleErr, noticesErr)
}

// reconcilePocketMoney checks the second ledger, which canteen keeps in its own schema (0070 NFR-003).
func reconcilePocketMoney(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := db.OpenPool(ctx, cfg.DatabaseURL, canteen.Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := (ledger.Nightly{Pool: pool, Clock: value.SystemClock{}, Log: log, Schema: canteen.Name}).Run(ctx); err != nil {
		return fmt.Errorf("reconcile pocket money: %w", err)
	}
	return nil
}

func purgeIdentifiers(ctx context.Context, cfg config.Config, log *slog.Logger, purge func(context.Context, string) error) error {
	if !cfg.PeopleIdentifierPurgeEnabled {
		log.InfoContext(ctx, "identifier purge disabled")
		return nil
	}
	return purge(ctx, cfg.DatabaseURL)
}
