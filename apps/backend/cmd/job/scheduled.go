package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

// jobFunc is one scheduled Cloud Run Job. It runs to completion and exits.
type jobFunc func(ctx context.Context, cfg config.Config, log *slog.Logger) error

// errNotBuilt marks a job whose implementation arrives with the ledger and
// jobs phase of the implementation order.
var errNotBuilt = errors.New("not built yet")

// jobs lists the jobs Cloud Scheduler triggers; its free tier covers exactly
// three.
var jobs = map[string]jobFunc{
	// backup: pg_dump -Fc, encrypt with age, upload to the backup bucket in R2.
	"backup": func(context.Context, config.Config, *slog.Logger) error { return errNotBuilt },
	// reconcile: check that every journal balances and every balance matches
	// its entries, per unit.
	"reconcile": func(context.Context, config.Config, *slog.Logger) error { return errNotBuilt },
	// restore-drill: restore the latest backup into a scratch database inside
	// the production project (spec 0002; production data never leaves it), check ledger
	// invariants and record how long the restore took (RTO evidence).
	"restore-drill": func(context.Context, config.Config, *slog.Logger) error { return errNotBuilt },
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
