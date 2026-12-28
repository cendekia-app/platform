package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PurgeIdentifiers isolates failures by unit. The database owns the retention
// clock so the job cannot advance the cutoff or supply identifier values.
func PurgeIdentifiers(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, "SELECT * FROM people.identifier_retention_units()")
	if err != nil {
		return retentionError("list retention units", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return retentionError("read retention units", err)
	}
	var failures []error
	if _, err := pool.Exec(ctx, "SELECT people.expire_transfers()"); err != nil {
		failures = append(failures, retentionError("expire transfers", err))
	}
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: unit, Write: true})
		if err := db.InTenantBatch(scoped, pool, func(b *pgx.Batch) {
			b.Queue("SELECT people.purge_identifiers()")
		}); err != nil {
			failures = append(failures, retentionError("purge identifier candidates", err))
		}
	}
	return errors.Join(failures...)
}

// The job runner prints returned errors. PostgreSQL details can include a failing row.
func retentionError(operation string, err error) error {
	return fmt.Errorf("%s: %s", operation, event.ErrorClass(err))
}
