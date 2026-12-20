package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (s Debits) DebitTasks(ctx context.Context, a domain.CashActor, limit int32, cursor string) ([]domain.DebitTask, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	after, err := cursorID(cursor)
	if err != nil {
		return nil, err
	}
	var items []domain.DebitTask
	err = s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `WITH tasks AS (
 SELECT 'purpose_change_awaiting_approval' AS kind,id,proposed_at AS since,null::bigint AS amount FROM deduction_purpose WHERE $1 AND pending_action IS NOT NULL AND proposed_by<>$3
 UNION ALL SELECT 'purpose_payment_awaiting_approval',id,requested_at,amount FROM purpose_payment WHERE $1 AND status='pending_approval' AND requested_by<>$3
 UNION ALL SELECT 'deduction_awaiting_guardian',id,requested_at,amount FROM debit_request WHERE $2 AND kind='deduction' AND status='pending_approval' AND expires_at>$4
 ) SELECT kind,id,since,amount FROM tasks WHERE $5::uuid IS NULL OR (since,id)>(SELECT since,id FROM tasks WHERE id=$5)
 ORDER BY since,id LIMIT $6`, a.Principal, a.Treasurer, a.Staff, s.Repo.clock.Now(), after, limit+1)
		if err != nil {
			return fmt.Errorf("load debit tasks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var item domain.DebitTask
			if err := rows.Scan(&item.Kind, &item.ID, &item.Since, &item.Amount); err != nil {
				return fmt.Errorf("scan debit task: %w", err)
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	return items, err
}
