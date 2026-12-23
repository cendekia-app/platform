package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (s *EnrolmentStore) PlacedStudents(ctx context.Context, semester value.ID, on value.Date) (ids []value.ID, err error) {
	err = inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		rows, e := q.db.Query(ctx, `SELECT DISTINCT e.student_id FROM enrolment e JOIN placement_span p ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 WHERE e.unit_id=$1 AND e.semester_id=$2 AND e.status='active' AND $3 BETWEEN p.effective_from AND p.through_day`, unit, semester, on)
		if e != nil {
			return fmt.Errorf("read current placements: %w", e)
		}
		ids, e = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if e != nil {
			return fmt.Errorf("collect current placements: %w", e)
		}
		return nil
	})
	return
}
