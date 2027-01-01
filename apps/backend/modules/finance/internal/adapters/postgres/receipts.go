package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

var _ application.ReceiptStore = (*SavingsRepository)(nil)

// Receipts implements application.ReceiptStore from the immutable deposit lines. A receipt's class is its deposit's
// class, so the relation filter compares what was recorded, not where the student is now.
func (r *SavingsRepository) Receipts(ctx context.Context, f application.ReceiptFilter) ([]domain.ReceiptSlip, error) {
	if (f.ID != nil && *f.ID == (value.ID{})) || (f.Deposit != nil && *f.Deposit == (value.ID{})) || (f.Account != nil && *f.Account == (value.ID{})) {
		return nil, nil
	}
	var out []domain.ReceiptSlip
	err := r.write(ctx, func(tx pgx.Tx) error {
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`SELECT r.receipt_id, l.deposit_id, l.account_id, l.student_id, coalesce(d.class_group_id,'00000000-0000-0000-0000-000000000000'::uuid), r.receipt_number, d.channel,
 l.status, r.amount, r.balance_after,
 l.pending_amount,
 EXISTS (SELECT FROM effective_deposit_line e2
  WHERE e2.unit_id=l.unit_id AND e2.account_id=l.account_id AND e2.status='pending'
   AND `+lineHiddenFromCounter("e2.id", "$12", "$13")+`),
 r.issued_on, d.recorded_by, l.position,
 (SELECT e.status FROM effective_deposit_line e WHERE (e.unit_id,e.id)=(l.unit_id,l.id)),
 coalesce(l.student_name,''), coalesce(l.staff_name,''), coalesce(l.class_name,''), r.corrects
 FROM deposit_line l JOIN deposit d ON (d.unit_id, d.id) = (l.unit_id, l.deposit_id)
 CROSS JOIN LATERAL (
 SELECT l.receipt_id,l.receipt_number,l.amount,l.balance_after,d.posted_on AS issued_on,'' AS corrects
 UNION ALL
 SELECT c.receipt_id,c.receipt_number,c.net_amount,c.balance_after,c.issued_on,l.receipt_number
 FROM deposit_correction c WHERE (c.unit_id,c.deposit_line_id)=(l.unit_id,l.id)
 AND c.status='approved' AND $4::uuid IS NULL
 ) r
 WHERE `+strings.ReplaceAll(accountReadUnit(ctx), "a.unit_id", "l.unit_id")+`
 AND ($1 OR d.class_group_id = ANY($2::uuid[]))
 AND ($3::uuid IS NULL OR r.receipt_id = $3) AND ($4::uuid IS NULL OR l.deposit_id = $4) AND ($5::uuid IS NULL OR l.account_id = $5)
 AND ($6::date IS NULL OR r.issued_on >= $6) AND ($7::date IS NULL OR r.issued_on <= $7)
 AND ($8::uuid IS NULL OR CASE WHEN $4::uuid IS NULL THEN (r.issued_on, r.receipt_id) < ($14::date, $8)
  ELSE (l.position, r.receipt_id) > ($10::int, $8) END)
 AND ($11::uuid IS NULL OR (d.recorded_by = $11 AND d.channel = 'teller'))
 AND NOT `+lineHiddenFromCounter("l.id", "$12", "$13")+`
 AND NOT EXISTS (SELECT FROM deposit_correction dc WHERE (dc.unit_id,dc.deposit_line_id)=(l.unit_id,l.id)
  AND dc.replacement_line_id IS NOT NULL AND `+lineHiddenFromCounter("dc.replacement_line_id", "$12", "$13")+`)
 ORDER BY CASE WHEN $4::uuid IS NOT NULL THEN l.position END, CASE WHEN $4::uuid IS NULL THEN r.issued_on END DESC,
  CASE WHEN $4::uuid IS NULL THEN r.receipt_id END DESC, r.receipt_id
 LIMIT $9`,
				f.All, f.Classes, f.ID, f.Deposit, f.Account,
				optionalDate(f.From), optionalDate(f.To), optionalID(f.After), limitOr(f.Limit), f.AfterPosition, f.Teller,
				optionalID(f.Counter), value.Today(r.clock), optionalDate(f.AfterOn)).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var s domain.ReceiptSlip
					var on pgtype.Date
					if err := rows.Scan(&s.ID, &s.Deposit, &s.Account, &s.Student, &s.Class, &s.Number, &s.Channel, &s.Status,
						&s.Amount, &s.BalanceAfter, &s.Pending, &s.PendingHidden, &on, &s.Staff, &s.Position, &s.CurrentStatus, &s.StudentName, &s.StaffName, &s.ClassName, &s.Corrects); err != nil {
						return fmt.Errorf("read receipt: %w", err)
					}
					s.On = db.ReadDate(on)
					out = append(out, s)
				}
				if err := rows.Err(); err != nil {
					return fmt.Errorf("read receipts: %w", err)
				}
				return nil
			})
		})
	})
	return out, err
}

func optionalDate(d value.Date) any {
	if d.IsZero() {
		return nil
	}
	return db.RequiredDate(d)
}

// limitOr caps a page; an unset limit reads one full deposit (60 lines at most).
func limitOr(n int32) int32 {
	if n < 1 {
		return 60
	}
	return n
}

// MarkPrinted implements application.ReceiptStore: a receipt not yet in receipt_print is inserted (its first print);
// the ones already there are the copies.
func (r *SavingsRepository) MarkPrinted(ctx context.Context, ids []value.ID, subject string) (map[value.ID]bool, error) {
	before := map[value.ID]bool{}
	err := r.write(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `WITH first AS (
 INSERT INTO receipt_print (receipt_id, printed_by) SELECT unnest($1::uuid[]), $2 ON CONFLICT DO NOTHING RETURNING receipt_id)
 SELECT x FROM unnest($1::uuid[]) x WHERE x NOT IN (SELECT receipt_id FROM first)`, ids, subject)
		if err != nil {
			return fmt.Errorf("mark receipts printed: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id value.ID
			if err := rows.Scan(&id); err != nil {
				return fmt.Errorf("read printed receipt: %w", err)
			}
			before[id] = true
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read printed receipts: %w", err)
		}
		return nil
	})
	return before, err
}
