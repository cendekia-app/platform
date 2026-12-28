package boarding

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// VisitDays returns dates alone after the same live keeper check as AsKeeper.
// The keeper policy on health_visit independently checks that assignment.
func VisitDays(ctx context.Context, tx db.TenantTx, staff, student value.ID, zone string, first, last value.Date) ([]value.Date, error) {
	n, err := tx.Run(ctx, "check health post keeper", `SELECT set_config('boarding.keeper',staff_id::text,true) FROM boarding.health_keeper
 WHERE unit_id=tenancy.current_unit() AND staff_id=$1 AND until IS NULL`, staff)
	if err != nil || n == 0 {
		return nil, err
	}
	return db.List(ctx, tx, "read health post visit dates", `SELECT (visited_at AT TIME ZONE $2)::date FROM boarding.health_visit
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND voided_at IS NULL AND (visited_at AT TIME ZONE $2)::date BETWEEN $3 AND $4`, []any{student, zone, first, last}, pgx.RowTo[value.Date])
}
