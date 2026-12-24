package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// BooksAgree refuses a school's copy while its journals, balances and postings disagree (spec 0050).
func BooksAgree() export.Check {
	return export.Check{Name: "finance.books", Run: func(ctx context.Context, tx pgx.Tx) error {
		scope, ok := tenancy.From(ctx)
		if !ok {
			return tenancy.ErrForbidden
		}
		// The ledger engine names its tables without a schema. Put the caller's own schema back afterwards.
		var before string
		if err := tx.QueryRow(ctx, "SELECT current_setting('search_path')").Scan(&before); err != nil {
			return fmt.Errorf("read schema: %w", err)
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('search_path', 'finance', true)"); err != nil {
			return fmt.Errorf("choose schema: %w", err)
		}
		report, err := ledger.Reconcile(ctx, tx, scope.Unit)
		if err != nil {
			return fmt.Errorf("check books: %w", err)
		}
		if report.DifferenceCount > 0 {
			return export.ErrMismatch
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('search_path', $1, true)", before); err != nil {
			return fmt.Errorf("restore schema: %w", err)
		}
		return nil
	}}
}
