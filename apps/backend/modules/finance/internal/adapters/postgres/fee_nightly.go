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
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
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
		feeErr := checkNightly(scope, unit, day, "fee", log, repo.ReconcileFees)
		gatewayErr := checkNightly(scope, unit, day, "gateway", log, repo.reconcileGateway)
		if ctx.Err() != nil {
			return fmt.Errorf("fee reconciliation: %w", ctx.Err())
		}
		if feeErr != nil || gatewayErr != nil {
			failed++
		}
	}
	log.InfoContext(ctx, "fee reconciliation finished", slog.Int("units", len(units)), slog.Int("failed", failed))
	return nil
}

func checkNightly(ctx context.Context, unit value.ID, day value.Date, kind string, log *slog.Logger,
	run func(context.Context, value.Date) (int32, error)) error {
	bounded, cancel := context.WithTimeout(ctx, ledger.UnitTimeout)
	defer cancel()
	count, err := run(bounded, day)
	log = log.With(slog.String("unit_id", unit.String()), slog.String("through_on", day.String()), slog.String("kind", kind))
	if err != nil {
		// Only the SQLSTATE. The error's text may quote data.
		var pg *pgconn.PgError
		code := ""
		if errors.As(err, &pg) {
			code = pg.Code
		}
		log.ErrorContext(ctx, "fee reconciliation failed", slog.String("sqlstate", code))
	} else if count > 0 {
		log.ErrorContext(ctx, "fee reconciliation not matched", slog.Int("mismatch_count", int(count)))
	}
	return err
}

// Keep the two proofs independent. A missing provider record must never
// roll back the school's own receivables check.
func (r *FeeRepository) reconcileGateway(ctx context.Context, day value.Date) (int32, error) {
	var count int32
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		if e := db.ScopeTx(ctx, tx); e != nil {
			return e
		}
		var e error
		count, e = recordGatewayCheck(ctx, tx, r.clock, day, nil)
		return e
	})
	return count, feeStorageError("run nightly gateway check", err)
}
