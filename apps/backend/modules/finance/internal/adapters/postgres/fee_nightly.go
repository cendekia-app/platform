package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ReconcileFeesNightly compares every unit's bills with its receivable journals
// through the last complete day, on the reconcile job's login. A unit that
// fails stays pending in its reports; the others still run.
func ReconcileFeesNightly(ctx context.Context, pool *pgxpool.Pool, clock value.Clock, log *slog.Logger) error {
	rows, err := pool.Query(ctx, "SELECT unit FROM ledger_reconcile_units() AS unit")
	if err != nil {
		return fmt.Errorf("fee reconciliation units: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("fee reconciliation units: %w", err)
	}
	repo := &FeeRepository{SavingsRepository: NewSavingsRepository(pool, clock)}
	day := value.Today(clock).AddDays(-1)
	var failed int
	for _, unit := range units {
		scope := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: unit, Write: true})
		bounded, cancel := context.WithTimeout(scope, ledger.UnitTimeout)
		mismatches, err := repo.ReconcileFees(bounded, day)
		cancel()
		if ctx.Err() != nil {
			return fmt.Errorf("fee reconciliation: %w", ctx.Err())
		}
		if err != nil {
			failed++
			// Only the SQLSTATE: the error's text may quote data.
			var pg *pgconn.PgError
			code := ""
			if errors.As(err, &pg) {
				code = pg.Code
			}
			log.ErrorContext(ctx, "fee reconciliation failed", slog.String("unit_id", unit.String()), slog.String("sqlstate", code))
		} else if mismatches > 0 {
			log.ErrorContext(ctx, "fee reconciliation not matched", slog.String("unit_id", unit.String()),
				slog.String("through_on", day.String()), slog.Int("mismatch_count", int(mismatches)))
		}
	}
	log.InfoContext(ctx, "fee reconciliation finished", slog.Int("units", len(units)), slog.Int("failed", failed))
	return nil
}
