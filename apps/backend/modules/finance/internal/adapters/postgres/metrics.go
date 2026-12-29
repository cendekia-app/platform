package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// UsageWeeks never switches into a tenant. The directory supplies the allowed unit IDs.
func (r *SavingsRepository) UsageWeeks(ctx context.Context, foundation value.ID, units []value.ID, from, to value.Date) ([]application.UnitWeek, error) {
	if !tenancy.IsConsole(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, domain.ErrForbidden
	}
	if r.Console.Pool == nil || r.Audit == nil {
		return nil, domain.ErrUnavailable
	}
	weeks := []application.UnitWeek{}
	err := db.InConsoleTx(ctx, r.Console.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT unit_id,week_start,open_days,treasurers_total,treasurers_active,
   homeroom_total,homeroom_active,deposits_count,deposits_total,daily_closes,unexplained_differences
   FROM finance.pilot_usage_week WHERE unit_id=ANY($1::uuid[]) AND week_start>=$2 AND week_start<$3
   ORDER BY week_start DESC,unit_id LIMIT $4`, units, from, to, application.MaxUsageWeeks+1)
		if err != nil {
			return fmt.Errorf("query usage weeks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var w application.UnitWeek
			var date value.Date
			if err := rows.Scan(&w.UnitID, &date, &w.OpenDays, &w.TreasurersTotal, &w.TreasurersActive, &w.HomeroomTotal, &w.HomeroomActive, &w.DepositsCount, &w.DepositsTotal, &w.DailyCloses, &w.UnexplainedDifferences); err != nil {
				return fmt.Errorf("scan usage week: %w", err)
			}
			if w.DepositsTotal > 9007199254740991 {
				return ledger.ErrAmountOutOfRange
			}
			if len(weeks) == application.MaxUsageWeeks {
				return domain.ErrUnavailable
			}
			w.WeekStart = date.String()
			weeks = append(weeks, w)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("collect usage weeks: %w", err)
		}
		return db.Doing("audit usage read", r.Audit.Record(ctx, tx, audit.Entry{Action: "finance.pilot_metrics.read", TargetType: "finance.pilot_metrics", TargetID: foundation, Note: fmt.Sprintf("from=%s to=%s", from, to)}))
	})
	return weeks, db.Doing("console usage", err)
}
