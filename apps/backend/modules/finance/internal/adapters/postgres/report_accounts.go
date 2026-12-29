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

// One snapshot for opening amounts and movements. Student savings are credit-normal.
const reportAccountsSQL = `
SELECT a.id,a.student_id,a.status='active',o.opening,m.id,coalesce(m.posted_on,$1),coalesce(m.created_at,now()),m.source,coalesce(m.recorded_by,a.id),coalesce(m.amount,0)
FROM savings_account a
CROSS JOIN LATERAL (
 SELECT -coalesce(sum(p.amount),0)::bigint AS opening FROM ledger_posting p
 WHERE p.account_id=a.ledger_account_id AND p.posted_on<$1
) o
LEFT JOIN LATERAL (
 SELECT p.id,p.posted_on,p.created_at,j.source,j.recorded_by,-p.amount AS amount
 FROM ledger_posting p JOIN ledger_journal j ON (j.unit_id,j.id)=(p.unit_id,p.journal_id)
 WHERE p.account_id=a.ledger_account_id AND p.posted_on BETWEEN $1 AND $2
) m ON true
WHERE a.unit_id=(SELECT (tenancy.readable_units())[1]) AND a.opened_on<=$2 AND (a.closed_on IS NULL OR a.closed_on>=$1)
 AND ($3::uuid IS NULL OR a.id=$3) AND ($4::uuid[] IS NULL OR a.student_id=ANY($4))
ORDER BY a.id,m.posted_on,m.created_at,m.id`

func (r *SavingsRepository) ReportAccounts(ctx context.Context, p application.ReportPeriod, id value.ID, students []value.ID) ([]application.ReportAccount, error) {
	var out []application.ReportAccount
	err := r.read(ctx, func(tx pgx.Tx) error {
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(reportAccountsSQL, p.From, p.To, optionalID(id), students).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var a application.ReportAccount
					var line application.ReportPosting
					var pid *value.ID
					var source *string
					if err := rows.Scan(&a.ID, &a.Student, &a.Active, &a.Totals.Opening, &pid, &line.On, &line.At, &source, &line.Recorder, &line.Change); err != nil {
						return fmt.Errorf("report posting: %w", err)
					}
					if len(out) == 0 || out[len(out)-1].ID != a.ID {
						opening, err := ledger.ExactSum(0, a.Totals.Opening)
						if err != nil {
							return err
						}
						a.Totals.Closing = opening
						out = append(out, a)
					}
					if pid != nil {
						line.ID = *pid
						line.Source = ledger.Source(*source)
						if err := out[len(out)-1].Append(line); err != nil {
							return err
						}
					}
				}
				return rows.Err()
			})
		})
	})
	return out, err
}

// One snapshot, and the same accounts and days as reportAccountsSQL. OFFSET 0 keeps the lookup per account: joined
// freely, the planner reads the postings of every unit.
const reportTotalsSQL = `
WITH listed AS (
 SELECT a.ledger_account_id AS id FROM savings_account a
 WHERE a.unit_id=(SELECT (tenancy.readable_units())[1]) AND a.opened_on<=$2 AND (a.closed_on IS NULL OR a.closed_on>=$1)
), moved AS (
 SELECT j.source,-sum(p.amount)::bigint AS change
 FROM listed CROSS JOIN LATERAL (
  SELECT p.unit_id,p.journal_id,p.amount FROM ledger_posting p WHERE p.account_id=listed.id AND p.posted_on BETWEEN $1 AND $2 OFFSET 0
 ) p JOIN ledger_journal j ON (j.unit_id,j.id)=(p.unit_id,p.journal_id)
 GROUP BY j.source
)
SELECT (SELECT count(*) FROM listed),
 (SELECT -coalesce(sum(p.amount),0)::bigint FROM listed CROSS JOIN LATERAL (
  SELECT p.amount FROM ledger_posting p WHERE p.account_id=listed.id AND p.posted_on<$1 OFFSET 0
 ) p),
 moved.source,moved.change
FROM (SELECT) one LEFT JOIN moved ON true`

func (r *SavingsRepository) ReportTotals(ctx context.Context, p application.ReportPeriod) (application.ReportAmounts, int32, error) {
	var totals application.ReportAmounts
	var count int32
	err := r.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, reportTotalsSQL, p.From, p.To)
		if err != nil {
			return fmt.Errorf("report totals: %w", err)
		}
		var opening value.Rupiah
		var source *string
		var change *value.Rupiah
		if _, err := pgx.ForEachRow(rows, []any{&count, &opening, &source, &change}, func() error {
			if source == nil || change == nil {
				return nil
			}
			return totals.AddMovements(ledger.Source(*source), *change)
		}); err != nil {
			return fmt.Errorf("read report totals: %w", err)
		}
		return totals.Add(application.ReportAmounts{Opening: opening, Closing: opening})
	})
	return totals, count, err
}

func (r *SavingsRepository) DormantAccounts(ctx context.Context, today value.Date, days int32) ([]application.DormantRow, error) {
	var out []application.DormantRow
	err := r.read(ctx, func(tx pgx.Tx) error {
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`SELECT a.id,a.student_id,-coalesce(sum(p.amount),0)::bigint,max(p.posted_on),
 $1::date-coalesce(max(p.posted_on),a.opened_on)
 FROM savings_account a LEFT JOIN ledger_posting p ON (p.unit_id,p.account_id)=(a.unit_id,a.ledger_account_id) AND p.posted_on<=$1
 WHERE a.unit_id=(SELECT (tenancy.readable_units())[1]) AND a.status='active' AND a.opened_on<=$1
 GROUP BY a.id,a.student_id,a.opened_on
 HAVING max(p.posted_on) IS NULL OR max(p.posted_on)<=$1::date-$2::int
 ORDER BY max(p.posted_on) NULLS FIRST,a.id`, today, days).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var a application.DormantRow
					if err := rows.Scan(&a.ID, &a.Student, &a.Totals.Closing, &a.Last, &a.Days); err != nil {
						return fmt.Errorf("scan dormant: %w", err)
					}
					out = append(out, a)
				}
				return rows.Err()
			})
		})
	})
	return out, err
}

func (r *SavingsRepository) ReportClose(ctx context.Context, on value.Date, counter value.ID) (application.ReportClose, error) {
	var c application.ReportClose
	var hidden value.Rupiah
	today := value.Today(r.clock)
	err := r.read(ctx, func(tx pgx.Tx) error {
		return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`WITH locked AS (
 SELECT id,unit_id,business_date,expected_amount,counted_amount FROM day_close
 WHERE unit_id=(SELECT (tenancy.readable_units())[1]) AND status='locked' AND business_date<=$1
 ORDER BY business_date DESC LIMIT 1)
 SELECT c.id,c.business_date,c.expected_amount,c.counted_amount,l.id,l.kind,coalesce(l.holder_kind,''),coalesce(b.label,''),
 coalesce((SELECT sum(p.amount) FROM ledger_posting p WHERE (p.unit_id,p.account_id)=(l.unit_id,l.id) AND p.posted_on<=c.business_date),0)::bigint,
 (l.kind='custody_cash' AND l.holder_kind='staff' AND EXISTS (
  SELECT 1 FROM handover h
  WHERE h.unit_id=l.unit_id AND h.custody_account_id=l.id AND `+handoverMustCount("$2", "$3")+`
 ))
 FROM locked c LEFT JOIN ledger_account l ON l.unit_id=c.unit_id
 LEFT JOIN bank_account b ON (b.unit_id,b.ledger_account_id)=(l.unit_id,l.id)
 ORDER BY b.label,l.id`, on, optionalID(counter), today).Query(func(rows pgx.Rows) error {
				for rows.Next() {
					var id *value.ID
					var kind *string
					var holder string
					var account application.ReportBank
					var omit bool
					if err := rows.Scan(&c.ID, &c.Date, &c.Expected, &c.Counted, &id, &kind, &holder, &account.Name, &account.Balance, &omit); err != nil {
						return fmt.Errorf("locked account: %w", err)
					}
					if id != nil && kind != nil {
						if omit {
							var err error
							if hidden, err = ledger.ExactSum(hidden, account.Balance); err != nil {
								return err
							}
							continue
						}
						account.ID = *id
						if err := c.Add(ledger.Kind(*kind), holder, account); err != nil {
							return err
						}
					}
				}
				return rows.Err()
			})
		})
	})
	if err == nil && c.ID == (value.ID{}) {
		err = application.ErrNoClosedDay
	}
	if err == nil && hidden > 0 {
		// Each hidden staff custody balance is paired 1:1 with deposit_clearing in c.Suspense.
		if err = c.Add(ledger.KindDepositClearing, "", application.ReportBank{Balance: hidden}); err != nil {
			return c, err
		}
	}
	return c, err
}
