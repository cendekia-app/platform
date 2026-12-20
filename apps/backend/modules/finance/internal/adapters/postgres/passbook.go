package postgres

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Statement holds a single snapshot across pages so a concurrent backdated
// posting cannot change the opening balance halfway through a print.
func (r *SavingsRepository) Statement(ctx context.Context, id value.ID, from, to value.Date) (value.Rupiah, []ledger.Movement, error) {
	var opening value.Rupiah
	var rows []ledger.Movement
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, r.pool, opts, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		book := ledger.NewBook(r.pool, r.clock)
		p := ledger.Page{Limit: 200}
		for {
			batch, err := book.Movements(ctx, tx, id, from, to, p)
			if err != nil {
				return err
			}
			if len(rows)+len(batch.Items) > domain.MaxPassbookRows || (len(rows)+len(batch.Items) == domain.MaxPassbookRows && batch.NextCursor != "") {
				return domain.ErrPassbookRows
			}
			rows = append(rows, batch.Items...)
			if batch.NextCursor == "" {
				break
			}
			p.Cursor = batch.NextCursor
		}
		slices.Reverse(rows)
		if len(rows) > 0 {
			opening = rows[0].BalanceAfter - rows[0].Change
			return nil
		}
		// With no entries in the period the latest balance up to the end
		// is also its opening balance. A new account starts at zero.
		prior, err := book.Movements(ctx, tx, id, value.Date{}, to, ledger.Page{Limit: 1})
		if err != nil {
			return err
		}
		if len(prior.Items) > 0 {
			opening = prior.Items[0].BalanceAfter
		}
		return nil
	})
	if err != nil {
		return 0, nil, fmt.Errorf("read passbook: %w", err)
	}
	return opening, rows, nil
}
