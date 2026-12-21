package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// The half-open week is bounded by local midnights, including for timestamps.
const signalsSQL = `WITH signals(staff,kind,amount) AS (
 SELECT coalesce(d.requested_by,j.recorded_by),'reverse',sum(p.amount)::bigint FROM ledger_journal j
 JOIN ledger_posting p ON (p.unit_id,p.journal_id)=(j.unit_id,j.id)
 LEFT JOIN deposit_correction d ON d.reversal_journal_id=j.id
 WHERE j.reversal_of IS NOT NULL AND p.amount>0 AND j.recorded_at>=$1 AND j.recorded_at<$2 GROUP BY j.id,d.requested_by,j.recorded_by
 UNION ALL SELECT requested_by,'correct',coalesce(corrected_amount,0)-original_amount FROM deposit_correction
 WHERE status='approved' AND decided_at>=$1 AND decided_at<$2
 UNION ALL SELECT h.holder_staff_id,'holder',0 FROM handover h JOIN handover_count c ON h.id=c.handover_id
 WHERE c.expected_amount<>c.counted_amount AND c.counted_at>=$1 AND c.counted_at<$2 GROUP BY h.id,h.holder_staff_id
 UNION ALL SELECT counted_by,'counter',0 FROM handover_count WHERE expected_amount<>counted_amount AND counted_at>=$1 AND counted_at<$2 GROUP BY handover_id,counted_by
 UNION ALL SELECT holder_staff_id,'late',0 FROM handover WHERE business_date>=$3 AND business_date<$4
 AND (closed_at IS NULL OR (closed_at AT TIME ZONE 'Asia/Jakarta')::date>business_date)
 UNION ALL SELECT coalesce(holder_staff_id,created_by),kind,amount FROM cash_difference WHERE business_date>=$3 AND business_date<$4
 UNION ALL SELECT desk_staff_id,'pin',0 FROM pin_failure WHERE at>=$1 AND at<$2
 UNION ALL SELECT requested_by,'declined',0 FROM debit_request WHERE kind='deduction' AND status IN ('declined','expired')
 AND coalesce(decided_at,expires_at)>=$1 AND coalesce(decided_at,expires_at)<$2
)
SELECT staff,count(*) FILTER(WHERE kind='reverse'),coalesce(sum(amount) FILTER(WHERE kind='reverse'),0)::bigint,
 count(*) FILTER(WHERE kind='correct'),coalesce(sum(amount) FILTER(WHERE kind='correct' AND amount>0),0)::bigint,
 -coalesce(sum(amount) FILTER(WHERE kind='correct' AND amount<0),0)::bigint,
 count(*) FILTER(WHERE kind='holder'),count(*) FILTER(WHERE kind='counter'),count(*) FILTER(WHERE kind='late'),
 count(*) FILTER(WHERE kind='shortage'),coalesce(sum(amount) FILTER(WHERE kind='shortage'),0)::bigint,
 count(*) FILTER(WHERE kind='surplus'),coalesce(sum(amount) FILTER(WHERE kind='surplus'),0)::bigint,
 count(*) FILTER(WHERE kind='pin'),count(*) FILTER(WHERE kind='declined') FROM signals GROUP BY staff ORDER BY staff`

func (r *SavingsRepository) Weeks(ctx context.Context, id value.ID) ([]application.Week, error) {
	var out []application.Week
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,week_start,created_at,jsonb_array_length(staff),CASE WHEN $1::uuid IS NOT NULL THEN staff END FROM weekly_report
 WHERE $1 IS NULL OR id=$1 ORDER BY week_start DESC`, optionalID(id)).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var w application.Week
				if err := rows.Scan(&w.ID, &w.Start, &w.Created, &w.Count, &w.Staff); err != nil {
					return fmt.Errorf("weekly report: %w", err)
				}
				out = append(out, w)
			}
			return rows.Err()
		})
	})
	return out, err
}

func (r *SavingsRepository) Snapshot(ctx context.Context, start value.Date, peopleService people.Service) error {
	staff := make([]application.WeeklySignal, 0)
	midnight := start.MidnightUTC().Add(-7 * time.Hour)
	var exists bool
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue("SELECT EXISTS(SELECT 1 FROM weekly_report WHERE week_start=$1)", start).QueryRow(func(row pgx.Row) error { return row.Scan(&exists) })
	})
	if err != nil || exists {
		return err
	}
	err = db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(signalsSQL, midnight, midnight.Add(168*time.Hour), start, start.AddDays(7)).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var s application.WeeklySignal
				if err := rows.Scan(&s.Staff, &s.Reversals, &s.Reversed, &s.Corrections, &s.Up, &s.Down, &s.Holder, &s.Counter, &s.Late, &s.Shortages, &s.Short, &s.Surpluses, &s.Over, &s.Failures, &s.Declined); err != nil {
					return fmt.Errorf("weekly signal: %w", err)
				}
				staff = append(staff, s)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return err
	}
	for i, s := range staff {
		info, err := peopleService.Staff(ctx, s.Staff, start.AddDays(6))
		if err != nil {
			return fmt.Errorf("weekly staff: %w", err)
		}
		staff[i].Name = info.FullName
	}
	scope, _ := tenancy.From(ctx)
	id := value.NewID()
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "INSERT INTO weekly_report(id,week_start,staff,created_at) VALUES($1,$2,$3,$4) ON CONFLICT(unit_id,week_start) DO NOTHING", id, start, staff, r.clock.Now())
		if err != nil {
			return fmt.Errorf("weekly snapshot: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return r.publish(ctx, tx, domain.WeeklyReportReady, domain.WeeklyReportReadyV1{SchemaVersion: 1, UnitID: scope.Unit, WeeklyReportID: id, WeekStart: start, StaffWithSignals: int32(min(len(staff), math.MaxInt32))})
	})
	if err != nil {
		return fmt.Errorf("weekly report transaction: %w", err)
	}
	return nil
}

func (r *SavingsRepository) SweepReports(ctx context.Context, peopleService people.Service, entitlements entitlement.Service) error {
	rows, err := r.pool.Query(ctx, "SELECT unit FROM ledger_reconcile_units() AS unit")
	if err != nil {
		return fmt.Errorf("report units: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("read report units: %w", err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	var failures []error
	now := r.clock.Now()
	for _, id := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: id, Subject: event.RelaySubject, Write: true})
		err = db.InTenantBatch(scoped, r.pool, func(b *pgx.Batch) {
			b.Queue(`UPDATE report_export SET delivery=NULL, deleted_at=$2, archive=CASE WHEN evidence_reference IS NOT NULL THEN delivery ELSE archive END
 WHERE delivery IS NOT NULL AND finished_at<=$1`, now.Add(-7*24*time.Hour), now)
			b.Queue(`UPDATE report_export SET status='failed',finished_at=$1 WHERE status='running' AND created_at<$2`, now, now.Add(-time.Hour))
		})
		if err != nil {
			failures = append(failures, err)
		}
		if err = entitlements.Check(scoped, "finance", true); err == nil {
			err = r.Snapshot(scoped, application.LatestWeek(now), peopleService)
		}
		if err != nil && !errors.Is(err, entitlement.ErrModuleNotActive) && !errors.Is(err, entitlement.ErrModuleReadOnly) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
