package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Open handovers appear immediately. A dispute starts with its first count.
// Only treasurers can settle shortages or close days.
var savingsTasksSQL = `WITH tasks(kind,target,holder,on_date,amount,since) AS (
 SELECT CASE WHEN status='open' THEN 'handover_awaiting_count' ELSE 'handover_disputed' END,
 h.id,h.holder_staff_id,h.business_date,CASE WHEN status='disputed' AND NOT ` + handoverMustCount("$2", "$12") + ` THEN expected_amount END,
 CASE WHEN status='open' THEN h.created_at ELSE coalesce((SELECT min(counted_at) FROM handover_count WHERE handover_id=h.id),h.created_at) END
 FROM handover h WHERE $1 AND status IN ('open','disputed') AND holder_staff_id<>$2 AND ($3 OR holder_staff_id=ANY($4::uuid[]))
 UNION ALL
 SELECT 'shortage_open',id,holder_staff_id,business_date,outstanding,created_at FROM (` + differenceSelect + `) d
 WHERE $1 AND $3 AND status='open'
 UNION ALL
 SELECT 'day_unclosed',c.id,NULL,(due AT TIME ZONE 'Asia/Jakarta')::date,NULL,due
 FROM unnest($5::timestamptz[]) AS dates(due)
 LEFT JOIN day_close c ON c.business_date=(due AT TIME ZONE 'Asia/Jakarta')::date
 WHERE c.locked_at IS NULL
 UNION ALL
 SELECT 'purpose_change_awaiting_approval',id,NULL,(proposed_at AT TIME ZONE 'Asia/Jakarta')::date,NULL,proposed_at
 FROM deduction_purpose WHERE $9 AND $10 AND pending_action IS NOT NULL AND proposed_by<>$2
 UNION ALL
 SELECT 'purpose_payment_awaiting_approval',id,NULL,(requested_at AT TIME ZONE 'Asia/Jakarta')::date,amount,requested_at
 FROM purpose_payment WHERE $9 AND $10 AND status='pending_approval' AND requested_by<>$2
 UNION ALL
 SELECT 'deduction_awaiting_guardian',id,NULL,(requested_at AT TIME ZONE 'Asia/Jakarta')::date,amount,requested_at
 FROM debit_request WHERE $9 AND $3 AND kind='deduction' AND status='pending_approval' AND requested_by<>$2 AND expires_at>$11
 UNION ALL
 SELECT 'payout_awaiting_approval',id,NULL,pay_on,NULL,requested_at
 FROM payout_batch WHERE $13 AND $10 AND status='waiting' AND requested_by<>$2
 UNION ALL
 SELECT 'leaver_savings',NULL,NULL,min(a.left_on),sum(l.balance)::bigint,min(a.left_at)
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 WHERE $13 AND $3 AND a.left_on<=$12 AND a.status<>'closed' AND l.balance>0 HAVING count(*)>0
)
SELECT * FROM tasks WHERE (since,coalesce(target,'00000000-0000-0000-0000-000000000000'::uuid))>($6,$7)
ORDER BY since,target NULLS FIRST LIMIT $8`

// Load at most one page of unclosed dates. The effective cutoff for each
// date determines when its task appeared, even after a policy change.
func (s CashStore) closeDeadlines(ctx context.Context, q application.TaskFilter) ([]time.Time, error) {
	now := s.Repo.clock.Now()
	var dates []value.Date
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT DISTINCT j.posted_on FROM ledger_journal j
 WHERE j.posted_on BETWEEN $1 AND $2 AND NOT EXISTS
 (SELECT FROM day_close c WHERE c.unit_id=j.unit_id AND c.business_date=j.posted_on AND c.status='locked')
 ORDER BY j.posted_on LIMIT $3`, value.DayOf(q.After), value.DayOf(now), q.Limit+2).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var on value.Date
				if err := rows.Scan(&on); err != nil {
					return fmt.Errorf("scan pending date: %w", err)
				}
				dates = append(dates, on)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return nil, err
	}
	var deadlines []time.Time
	for _, on := range dates {
		cutoff := setting.TimeOfDay{Hour: 15}
		if s.Settings != nil {
			err := s.Settings.Policy(ctx, "finance.day_close_time", on, &cutoff)
			if err != nil {
				return nil, fmt.Errorf("read close time: %w", err)
			}
		}
		due := on.MidnightUTC().Add(time.Duration(cutoff.Hour-7)*time.Hour + time.Duration(cutoff.Minute)*time.Minute)
		if !now.Before(due) {
			deadlines = append(deadlines, due)
		}
	}
	return deadlines, nil
}

func (s CashStore) Tasks(ctx context.Context, a domain.CashActor, q application.TaskFilter) ([]application.SavingsTask, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	if !a.Treasurer && !a.Principal {
		return nil, domain.ErrForbidden
	}
	if s.Can != nil {
		if err := s.Can(ctx, "finance.task.read", a.Staff); err != nil {
			return nil, err
		}
	}
	custody, closeDay := s.custodyEnabled(ctx), s.dayCloseEnabled(ctx)
	for _, err := range []error{custody, closeDay} {
		if err != nil && !errors.Is(err, domain.ErrCustodyDisabled) {
			return nil, err
		}
	}
	var deadlines []time.Time
	if a.Treasurer && closeDay == nil {
		var err error
		deadlines, err = s.closeDeadlines(ctx, q)
		if err != nil {
			return nil, err
		}
	}
	return s.taskPage(ctx, a, q, custody == nil, deadlines)
}

func (s CashStore) taskPage(ctx context.Context, a domain.CashActor, q application.TaskFilter, custody bool, deadlines []time.Time) ([]application.SavingsTask, error) {
	flag := s.enabled(ctx, "finance.deduction")
	if flag != nil && !errors.Is(flag, domain.ErrCustodyDisabled) {
		return nil, flag
	}
	payout := s.enabled(ctx, payoutFlag)
	if payout != nil && !errors.Is(payout, domain.ErrCustodyDisabled) {
		return nil, payout
	}
	var out []application.SavingsTask
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(savingsTasksSQL, custody, a.Staff, a.Treasurer, q.Treasurers, deadlines, q.After, q.ID, q.Limit+1, flag == nil, a.Principal, s.Repo.clock.Now(), value.Today(s.Repo.clock), payout == nil).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var task application.SavingsTask
				if err := rows.Scan(&task.Kind, &task.Target, &task.Holder, &task.On, &task.Amount, &task.Since); err != nil {
					return fmt.Errorf("read savings task: %w", err)
				}
				out = append(out, task)
			}
			return rows.Err()
		})
	})
	return out, err
}
