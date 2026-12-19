package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// FindAccounts prefers the scanned card, including a blocked card, over the active one.
func (r *SavingsRepository) FindAccounts(ctx context.Context, q application.AccountFilter) ([]application.AccountView, error) {
	var result []application.AccountView
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT a.id,a.student_id,a.ledger_account_id,a.status,a.version,a.opened_on,a.closed_on,a.frozen_reason,l.balance,
 coalesce(c.id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(c.status,''),coalesce(c.version,0)
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 LEFT JOIN savings_card c ON (c.unit_id,c.account_id)=(a.unit_id,a.id)
 AND (($1='' AND c.status='active') OR c.code=$1)
 WHERE ($1='' OR c.id IS NOT NULL) AND ($2='' OR a.status=$2)
 AND ($3::uuid IS NULL OR a.id=$3) AND ($4::uuid IS NULL OR a.student_id=$4)`,
			q.CardCode, q.Status, optionalID(q.ID), optionalID(q.Student)).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var a application.AccountView
				if err := rows.Scan(&a.ID, &a.StudentID, &a.LedgerAccountID, &a.Status, &a.Version, &a.OpenedOn, &a.ClosedOn, &a.FrozenReason, &a.Balance, &a.CardID, &a.CardStatus, &a.CardVersion); err != nil {
					return fmt.Errorf("read account: %w", err)
				}
				result = append(result, a)
			}
			return rows.Err()
		})
	})
	return result, err
}

func optionalID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}

// History reads the ledger's running balances and validated cursor in one scoped transaction.
func (r *SavingsRepository) History(ctx context.Context, id value.ID, from, to value.Date, p ledger.Page) (ledger.MovementPage, error) {
	var page ledger.MovementPage
	err := r.write(ctx, func(tx pgx.Tx) error {
		var err error
		page, err = ledger.NewBook(r.pool, r.clock).Movements(ctx, tx, id, from, to, p)
		return err
	})
	return page, err
}
