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

// EraseApplications isolates failures by unit. The database owns the retention clock.
func EraseApplications(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, "SELECT * FROM admission.erasable_units()")
	if err != nil {
		return eraseError("list units", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return eraseError("read units", err)
	}
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: unit, Write: true})
		if err := db.InTenantBatch(scoped, pool, func(b *pgx.Batch) { b.Queue("SELECT admission.erase_applications()") }); err != nil {
			failures = append(failures, eraseError("erase applications", err))
		}
	}
	return errors.Join(failures...)
}

// The job runner prints returned errors. PostgreSQL details can include a failing row.
func eraseError(operation string, err error) error {
	return fmt.Errorf("%s: %s", operation, event.ErrorClass(err))
}
