package postgres

import (
	"context"
	"errors"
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
	err := r.write(ctx, func(tx pgx.Tx) error {
		var deposits bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass('finance.deposit_line') IS NOT NULL`).Scan(&deposits); err != nil {
			return fmt.Errorf("find pending deposits: %w", err)
		}
		pending := "0::bigint"
		hidden := "false"
		if deposits {
			// Corrected amounts count, credited lines do not, and lines under an open handover, or a disputed one the
			// reader still has to recount, are hidden so per-student sums never reveal the expected amount of a blind
			// count (FR-007, BR-002).
			hiddenPred := `(h.status='open' OR ` + handoverMustCount("$6", "$7") + `)`
			pending = `(SELECT coalesce(sum(dl.amount),0)::bigint FROM effective_deposit_line dl WHERE dl.account_id=a.id AND dl.status='pending'
 AND NOT EXISTS (SELECT FROM handover_line hl JOIN handover h ON (h.unit_id,h.id)=(hl.unit_id,hl.handover_id) WHERE hl.deposit_line_id=dl.id AND ` + hiddenPred + `))`
			hidden = `EXISTS (SELECT FROM effective_deposit_line dl WHERE dl.account_id=a.id AND dl.status='pending'
 AND EXISTS (SELECT FROM handover_line hl JOIN handover h ON (h.unit_id,h.id)=(hl.unit_id,hl.handover_id) WHERE hl.deposit_line_id=dl.id AND ` + hiddenPred + `))`
		}
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`SELECT a.id,a.student_id,a.ledger_account_id,a.status,a.version,a.opened_on,a.closed_on,a.frozen_reason,l.balance,
 coalesce(c.id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(c.status,''),coalesce(c.version,0),`+pending+`,`+hidden+`
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 LEFT JOIN savings_card c ON (c.unit_id,c.account_id)=(a.unit_id,a.id)
 AND (($1='' AND c.status='active') OR c.code=$1)
 WHERE `+accountReadUnit(ctx)+` AND ($6::uuid IS NULL OR $7::date IS NOT NULL) AND ($1='' OR c.id IS NOT NULL) AND ($2='' OR a.status=$2)
 AND ($3::uuid IS NULL OR a.id=$3) AND ($4::uuid IS NULL OR a.student_id=$4)
 AND ($5::uuid[] IS NULL OR a.student_id = ANY($5))`,
				q.CardCode, q.Status, optionalID(q.ID), optionalID(q.Student), q.Students, optionalID(q.Counter), value.Today(r.clock)).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var a application.AccountView
					if err := rows.Scan(&a.ID, &a.StudentID, &a.LedgerAccountID, &a.Status, &a.Version, &a.OpenedOn, &a.ClosedOn, &a.FrozenReason, &a.Balance, &a.CardID, &a.CardStatus, &a.CardVersion, &a.Pending, &a.PendingHidden); err != nil {
						return fmt.Errorf("read account: %w", err)
					}
					if err := exactAccountAmounts(a.Balance, a.Pending); err != nil {
						return err
					}
					result = append(result, a)
				}
				return rows.Err()
			})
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

// MovementDetails uses the original receipt for a reversing entry and the
// current journal's recorder. Migration journals have no deposit slip.
func (r *SavingsRepository) MovementDetails(ctx context.Context, m ledger.Movement) (value.ID, string, string, error) {
	var staff value.ID
	var receipt, channel string
	err := r.write(ctx, func(tx pgx.Tx) error {
		var deposits bool
		if err := tx.QueryRow(ctx, `SELECT recorded_by, to_regclass('finance.deposit_line') IS NOT NULL
 FROM ledger_journal WHERE id=$1`, m.JournalID).Scan(&staff, &deposits); err != nil {
			return fmt.Errorf("get journal recorder: %w", err)
		}
		if !deposits {
			return nil
		}
		journal := m.JournalID
		if m.ReversalOf != (value.ID{}) {
			journal = m.ReversalOf
		}
		err := tx.QueryRow(ctx, `SELECT l.receipt_number,d.channel FROM deposit_line l
 JOIN deposit d ON (d.unit_id,d.id)=(l.unit_id,l.deposit_id) WHERE l.journal_id=$1`, journal).Scan(&receipt, &channel)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("get deposit receipt: %w", err)
		}
		return nil
	})
	return staff, receipt, channel, err
}

func exactAccountAmounts(balance, pending value.Rupiah) error {
	if _, err := ledger.ExactSum(0, balance); err != nil {
		return err
	}
	_, err := ledger.ExactSum(0, pending)
	return err
}
