package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// ST-06.6 owns the two placement tables. Until its migration, no placement
// can block archival, but student lookups must report unavailability.
func placementsAvailable(ctx context.Context, q *Queries) (bool, error) {
	var available bool
	err := q.db.QueryRow(ctx, "SELECT to_regclass('placement') IS NOT NULL OR to_regclass('enrolment') IS NOT NULL").Scan(&available)
	if err != nil {
		return false, fmt.Errorf("check placement schema: %w", err)
	}
	return available, nil
}

func (s *GroupStore) ClassGroupOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	var id value.ID
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		ready, err := placementsAvailable(ctx, q)
		if err != nil {
			return err
		}
		if !ready {
			return application.ErrUnavailable
		}
		err = q.db.QueryRow(ctx, `SELECT p.class_group_id FROM enrolment e
 JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 JOIN placement p ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 WHERE e.unit_id=$1 AND e.student_id=$2 AND $3 BETWEEN s.starts_on AND s.ends_on
 AND (e.status='active' OR e.ended_on>$3) AND p.effective_from<=$3
 ORDER BY p.effective_from DESC LIMIT 1`, unit, student, on).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("student placement: %w", err)
		}
		return nil
	})
	return id, err
}

func occupied(ctx context.Context, q *Queries, id value.ID, today value.Date) (bool, error) {
	ready, err := placementsAvailable(ctx, q)
	if err != nil || !ready {
		return false, err
	}
	var found bool
	err = q.db.QueryRow(ctx, `SELECT EXISTS (
 SELECT FROM placement p JOIN enrolment e ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 WHERE p.class_group_id=$1 AND p.unit_id=tenancy.current_unit()
 AND s.ends_on>=greatest($2,p.effective_from)
 AND (e.status='active' OR e.ended_on>greatest($2,p.effective_from))
 AND NOT EXISTS (SELECT FROM placement n WHERE n.enrolment_id=p.enrolment_id
 AND n.effective_from>p.effective_from AND n.effective_from<=$2))`, id, today).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check class occupancy: %w", err)
	}
	return found, nil
}

// Count only the latest effective placement in an enrolment active today.
func enrolledCounts(ctx context.Context, q *Queries, unit value.ID, today value.Date) (map[value.ID]int32, error) {
	ready, err := placementsAvailable(ctx, q)
	if err != nil || !ready {
		return nil, err
	}
	rows, err := q.db.Query(ctx, `SELECT class_group_id,count(*) FROM (
 SELECT DISTINCT ON (e.id) p.class_group_id FROM enrolment e
 JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 JOIN placement p ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 WHERE e.unit_id=$1 AND $2 BETWEEN s.starts_on AND s.ends_on
 AND (e.status='active' OR e.ended_on>$2) AND p.effective_from<=$2
 ORDER BY e.id,p.effective_from DESC) current_placements GROUP BY class_group_id`, unit, today)
	if err != nil {
		return nil, fmt.Errorf("read enrolled counts: %w", err)
	}
	defer rows.Close()
	counts := map[value.ID]int32{}
	for rows.Next() {
		var id value.ID
		var n int32
		if err := rows.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("scan enrolled count: %w", err)
		}
		counts[id] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read enrolled counts: %w", err)
	}
	return counts, nil
}
