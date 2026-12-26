package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// billsApart finds a pupil whose unpaid bills are not what the books say that pupil owes.
const billsApart = `SELECT EXISTS (SELECT FROM
 (SELECT i.student_id, sum(b.balance) AS owed FROM fee_invoice i JOIN fee_invoice_balance b ON (b.unit_id,b.invoice_id)=(i.unit_id,i.id)
  WHERE i.unit_id=tenancy.current_unit() GROUP BY i.student_id) bills
 FULL JOIN (SELECT holder_id AS student_id, balance AS owed FROM ledger_account
  WHERE unit_id=tenancy.current_unit() AND kind='student_fee_receivable') books USING (student_id)
 WHERE coalesce(bills.owed,0)<>coalesce(books.owed,0))`

// BooksAgree refuses a school's copy while its journals, balances and postings disagree, or its bills and its books
// (spec 0050).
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
		var apart bool
		if err := tx.QueryRow(ctx, billsApart).Scan(&apart); err != nil {
			return fmt.Errorf("compare bills: %w", err)
		}
		if apart {
			return export.ErrMismatch
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('search_path', $1, true)", before); err != nil {
			return fmt.Errorf("restore schema: %w", err)
		}
		return nil
	}}
}
