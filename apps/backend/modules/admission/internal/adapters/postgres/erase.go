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
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// EraseApplications isolates failures by unit. The database owns the retention clock.
func EraseApplications(ctx context.Context, pool *pgxpool.Pool, files Files) error {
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
		if err := eraseSubmissions(scoped, pool, files, unit); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// eraseSubmissions deletes the photos before the rows (0039/FR-011), so a failure keeps the names of what is left.
func eraseSubmissions(ctx context.Context, pool *pgxpool.Pool, files Files, unit value.ID) error {
	var gone []value.ID
	err := db.InTenantBatch(ctx, pool, func(b *pgx.Batch) {
		b.Queue("SELECT * FROM admission.erasable_submissions()").Query(func(rows pgx.Rows) error {
			var err error
			gone, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
			return eraseRows(err)
		})
	})
	if err != nil || len(gone) == 0 {
		return eraseRows(err)
	}
	for _, submission := range gone {
		for _, document := range d.AllPapers() {
			if err := files.Delete(ctx, photoKey(unit, submission, document)); err != nil {
				return eraseError("delete photo", err)
			}
		}
	}
	return eraseRows(db.InTenantBatch(ctx, pool, func(b *pgx.Batch) { b.Queue("SELECT admission.erase_submissions($1)", gone) }))
}

func eraseRows(err error) error {
	if err == nil {
		return nil
	}
	return eraseError("erase submissions", err)
}

// The job runner prints returned errors. PostgreSQL details can include a failing row.
func eraseError(operation string, err error) error {
	return fmt.Errorf("%s: %s", operation, event.ErrorClass(err))
}
