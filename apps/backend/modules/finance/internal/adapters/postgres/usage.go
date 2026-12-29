package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Use business dates for the books and Jakarta instants for events without a posting date.
// Reversals void the old line. A replacement is its own line, while an adjustment changes
// the amount of the credited line. Handover corrections are already in effective_deposit_line.
// A reversal opens a school day only when the entry it takes back would have.
const usageSQL = `WITH
 closes AS (SELECT * FROM day_close WHERE business_date >= $1 AND business_date < $2),
 days AS (
   SELECT business_date FROM closes
   UNION SELECT j.posted_on FROM ledger_journal j LEFT JOIN ledger_journal undone ON undone.id=j.reversal_of
     CROSS JOIN LATERAL (SELECT coalesce(undone.source,j.source) AS source) origin
     WHERE j.posted_on >= $1 AND j.posted_on < $2
     AND NOT starts_with(origin.source,'finance.fee_') AND NOT starts_with(origin.source,'finance.gateway_')
     AND origin.source <> 'finance.migration'
 ),
 deposits AS (SELECT * FROM deposit WHERE posted_on >= $1 AND posted_on < $2),
 amounts AS (
   SELECT CASE WHEN l.status='corrected' THEN coalesce(c.corrected_amount,0) ELSE l.amount END AS amount
   FROM deposits d JOIN effective_deposit_line l ON (l.unit_id,l.deposit_id)=(d.unit_id,d.id)
   LEFT JOIN LATERAL (
     SELECT corrected_amount FROM deposit_correction
     WHERE unit_id=l.unit_id AND deposit_line_id=l.id AND status='approved'
     ORDER BY decided_at DESC,id DESC LIMIT 1
   ) c ON l.status='corrected'
   WHERE l.status <> 'voided'
 ),
 actors AS (
   SELECT recorded_by FROM deposits d WHERE EXISTS (
     SELECT FROM deposit_line l JOIN ledger_journal j ON j.id=l.journal_id
     WHERE (l.unit_id,l.deposit_id)=(d.unit_id,d.id) AND j.source <> 'finance.deposit_correction')
   UNION SELECT created_by FROM handover WHERE created_at >= $3 AND created_at < $4
   UNION SELECT counted_by FROM handover_count WHERE counted_at >= $3 AND counted_at < $4
   UNION SELECT created_by FROM closes
   UNION SELECT locked_by FROM closes WHERE locked_by IS NOT NULL
   UNION SELECT counted_by FROM day_close_count WHERE counted_at >= $3 AND counted_at < $4
   UNION SELECT requested_by FROM debit_request WHERE requested_at >= $3 AND requested_at < $4
 )
 SELECT ARRAY(SELECT * FROM days ORDER BY 1), ARRAY(SELECT * FROM actors),
   (SELECT count(*) FROM amounts WHERE amount>0),
   (SELECT coalesce(sum(amount),0)::bigint FROM amounts),
   (SELECT count(*) FROM closes WHERE status='locked'),
   (SELECT coalesce(sum(difference_count),0) FROM ledger_reconciliation WHERE started_at >= $3 AND started_at < $4)
   + (SELECT count(*) FROM closes d WHERE d.counted_amount<>d.expected_amount AND NOT EXISTS (
       -- A close posts directly to the ledger. A lock or note alone is not evidence.
       SELECT FROM ledger_journal j JOIN ledger_posting p ON p.journal_id=j.id
       JOIN ledger_account a ON a.id=p.account_id
       WHERE j.id=d.difference_journal_id AND j.source='finance.day_close_difference'
         AND j.source_ref=d.id AND j.posted_on=d.business_date
         AND p.amount=d.expected_amount-d.counted_amount
         AND ((p.amount>0 AND a.kind='staff_receivable' AND a.holder_id=d.locked_by)
           OR (p.amount<0 AND a.kind='suspense'))
         AND NOT EXISTS (SELECT FROM ledger_journal reversed WHERE reversed.reversal_of=j.id)
   ))`

const saveUsageSQL = `INSERT INTO pilot_usage_week
 (week_start,open_days,treasurers_total,treasurers_active,homeroom_total,homeroom_active,
  deposits_count,deposits_total,daily_closes,unexplained_differences,computed_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
 ON CONFLICT (unit_id,week_start) DO UPDATE SET
 open_days=excluded.open_days,treasurers_total=excluded.treasurers_total,treasurers_active=excluded.treasurers_active,
 homeroom_total=excluded.homeroom_total,homeroom_active=excluded.homeroom_active,
 deposits_count=excluded.deposits_count,deposits_total=excluded.deposits_total,daily_closes=excluded.daily_closes,
 unexplained_differences=excluded.unexplained_differences,computed_at=excluded.computed_at
 WHERE pilot_usage_week.computed_at<=excluded.computed_at`

// RefreshUsage reads all finance facts in one statement. Staff IDs never go into the upsert.
func (r *SavingsRepository) RefreshUsage(ctx context.Context, start value.Date, now time.Time, treasurers []value.ID, teachers func(context.Context, []value.Date) ([]value.ID, error)) error {
	var days []value.Date
	var actors []value.ID
	var deposits, closes, differences int32
	var total value.Rupiah
	midnight := start.MidnightUTC().Add(-7 * time.Hour)
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(usageSQL, start, start.AddDays(7), midnight, midnight.Add(7*24*time.Hour)).QueryRow(func(row pgx.Row) error {
			return db.Doing("read weekly figures", row.Scan(&days, &actors, &deposits, &total, &closes, &differences))
		})
	})
	if err != nil {
		return fmt.Errorf("read savings activity: %w", err)
	}
	homerooms, err := teachers(ctx, days)
	if err != nil {
		return fmt.Errorf("read homerooms: %w", err)
	}
	active := make(map[value.ID]bool, len(actors))
	for _, id := range actors {
		active[id] = true
	}
	count := func(ids []value.ID) (int, int) {
		seen := make(map[value.ID]bool, len(ids))
		n := 0
		for _, id := range ids {
			if !seen[id] && active[id] {
				n++
			}
			seen[id] = true
		}
		return len(seen), n
	}
	tt, ta := count(treasurers)
	ht, ha := count(homerooms)
	err = db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(saveUsageSQL, start, len(days), tt, ta, ht, ha, deposits, total, closes, differences, now)
	})
	return db.Doing("save savings activity", err)
}
