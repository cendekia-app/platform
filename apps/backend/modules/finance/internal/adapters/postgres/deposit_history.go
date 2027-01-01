package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// History pages headers before joining lines so a page never splits a deposit.
func (r *SavingsRepository) DepositPage(ctx context.Context, f application.DepositFilter) ([]domain.RecordedDeposit, error) {
	var out []domain.RecordedDeposit
	err := r.write(ctx, func(tx pgx.Tx) error {
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`WITH page AS (
 SELECT a.unit_id,a.id,a.posted_on,a.class_group_id,a.recorded_by,a.channel,a.note
 FROM deposit a WHERE `+accountReadUnit(ctx)+`
 AND ($1 OR a.class_group_id=ANY($2::uuid[]) OR a.recorded_by=$3::uuid)
 AND ($4::uuid IS NULL OR a.id=$4) AND ($5::uuid IS NULL OR a.class_group_id=$5)
 AND ($6::uuid IS NULL OR a.recorded_by=$6) AND ($7::text='' OR a.channel=$7)
 AND ($8::date IS NULL OR a.posted_on >= $8) AND ($9::date IS NULL OR a.posted_on <= $9)
 AND ($10::date IS NULL OR (a.posted_on,a.id)<($10,$11::uuid))
 AND NOT EXISTS (SELECT FROM deposit_line dl WHERE (dl.unit_id,dl.deposit_id)=(a.unit_id,a.id)
  AND (`+lineHiddenFromCounter("dl.id", "$13", "$14")+`
   OR EXISTS (SELECT FROM deposit_correction dc WHERE (dc.unit_id,dc.deposit_line_id)=(dl.unit_id,dl.id)
    AND dc.replacement_line_id IS NOT NULL AND `+lineHiddenFromCounter("dc.replacement_line_id", "$13", "$14")+`)))
 ORDER BY a.posted_on DESC,a.id DESC LIMIT $12
 )
 SELECT p.id,p.posted_on,coalesce(p.class_group_id,'00000000-0000-0000-0000-000000000000'::uuid),p.recorded_by,p.channel,coalesce(p.note,''),
 l.id,l.account_id,e.amount,l.journal_id,l.receipt_id,l.receipt_number,e.status,
 CASE WHEN e.status='corrected' THEN (SELECT coalesce(c.corrected_amount,0) FROM deposit_correction c
  WHERE (c.unit_id,c.deposit_line_id)=(l.unit_id,l.id) AND c.status='approved') END
 FROM page p JOIN deposit_line l ON (l.unit_id,l.deposit_id)=(p.unit_id,p.id)
 JOIN effective_deposit_line e ON (e.unit_id,e.id)=(l.unit_id,l.id)
 ORDER BY p.posted_on DESC,p.id DESC,l.position`,
				f.Scope.All, f.Scope.ClassGroups, f.Scope.HolderStaff, f.ID, f.Class, f.Staff, f.Channel, optionalDate(f.From), optionalDate(f.To), optionalDate(f.BeforeDay), f.BeforeID, f.Limit, optionalID(f.Counter), value.Today(r.clock)).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var d domain.RecordedDeposit
					var l domain.RecordedLine
					if err := rows.Scan(&d.ID, &d.On, &d.Class, &d.Staff, &d.Channel, &d.Note, &l.ID, &l.AccountID, &l.Amount, &l.Journal, &l.Receipt, &l.Number, &l.Status, &l.Corrected); err != nil {
						return fmt.Errorf("scan deposit: %w", err)
					}
					if len(out) == 0 || out[len(out)-1].ID != d.ID {
						out = append(out, d)
					}
					last := &out[len(out)-1]
					last.Lines = append(last.Lines, l)
				}
				return rows.Err()
			})
		})
	})
	return out, err
}
