package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// ChildSavings leaves the choice of account to the family policy, which knows only the child of the request. Balance and
// movements come from one snapshot, so they agree.
func (r *SavingsRepository) ChildSavings(ctx context.Context, p ledger.Page) (domain.Account, ledger.MovementPage, error) {
	var a domain.Account
	var page ledger.MovementPage
	err := r.read(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT s.id,s.student_id,s.ledger_account_id,s.status,s.opened_on,l.balance
 FROM savings_account s JOIN ledger_account l ON (l.unit_id,l.id)=(s.unit_id,s.ledger_account_id)
 WHERE s.unit_id=tenancy.family_unit() AND s.student_id=tenancy.family_child()`).
			Scan(&a.ID, &a.StudentID, &a.LedgerAccountID, &a.Status, &a.OpenedOn, &a.Balance)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrAccountNotFound
		}
		if err != nil {
			return fmt.Errorf("read a child's savings: %w", err)
		}
		if err := exactAccountAmounts(a.Balance, 0); err != nil {
			return err
		}
		page, err = ledger.NewBook(r.pool, r.clock).Movements(ctx, tx, a.LedgerAccountID, value.Date{}, value.Date{}, p)
		return err
	})
	return a, page, err
}
