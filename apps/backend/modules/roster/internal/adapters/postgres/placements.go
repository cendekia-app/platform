package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func (s *GroupStore) ClassGroupOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	var id value.ID
	err := inTx(ctx, s.pool, func(q *Queries, _ value.ID) error {
		err := q.db.QueryRow(ctx, `SELECT class_group_id FROM placement_span
 WHERE unit_id=ANY((SELECT tenancy.readable_units())::uuid[]) AND student_id=$1 AND $2 BETWEEN effective_from AND through_day`, student, on).Scan(&id)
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

func (s *GroupStore) ClassGroupsOf(ctx context.Context, students []value.ID, on value.Date) (map[value.ID]value.ID, error) {
	groups := make(map[value.ID]value.ID, len(students))
	if len(students) == 0 {
		return groups, nil
	}
	err := inTx(ctx, s.pool, func(q *Queries, _ value.ID) error {
		rows, err := q.db.Query(ctx, `SELECT student_id,class_group_id FROM placement_span
 WHERE unit_id=ANY((SELECT tenancy.readable_units())::uuid[]) AND student_id=ANY($1) AND $2 BETWEEN effective_from AND through_day`, students, on)
		if err != nil {
			return fmt.Errorf("read student placements: %w", err)
		}
		var student, group value.ID
		if _, err := pgx.ForEachRow(rows, []any{&student, &group}, func() error {
			groups[student] = group
			return nil
		}); err != nil {
			return fmt.Errorf("collect student placements: %w", err)
		}
		return nil
	})
	return groups, err
}

func (s *GroupStore) StudentsIn(ctx context.Context, group value.ID, on value.Date) ([]value.ID, error) {
	var ids []value.ID
	err := inTx(ctx, s.pool, func(q *Queries, _ value.ID) error {
		rows, err := q.db.Query(ctx, `SELECT student_id FROM placement_span WHERE unit_id=ANY((SELECT tenancy.readable_units())::uuid[]) AND class_group_id=$1
 AND $2 BETWEEN effective_from AND through_day ORDER BY student_id`, group, on)
		if err != nil {
			return fmt.Errorf("read group members: %w", err)
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("collect group members: %w", err)
		}
		return nil
	})
	return ids, err
}

func occupied(ctx context.Context, q *Queries, id value.ID, today value.Date) (bool, error) {
	var found bool
	err := q.db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM placement_span WHERE unit_id=tenancy.current_unit()
 AND class_group_id=$1 AND through_day>=greatest($2,effective_from))`, id, today).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check class occupancy: %w", err)
	}
	return found, nil
}

func enrolledCounts(ctx context.Context, q *Queries, unit value.ID, today value.Date) (map[value.ID]int32, error) {
	rows, err := q.db.Query(ctx, `SELECT class_group_id,count(*) FROM placement_span WHERE unit_id=$1
 AND $2 BETWEEN effective_from AND through_day GROUP BY class_group_id`, unit, today)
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

// VisitSpans reads the same inclusive placement boundaries as ClassGroupOf in one query.
func (s *GroupStore) VisitSpans(ctx context.Context, from, to value.Date, visit func(value.ID, value.ID, value.ID, string, int16, value.Date, value.Date)) error {
	return inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		rows, err := q.db.Query(ctx, `SELECT p.student_id,c.id,g.id,c.name,g.position,p.effective_from,p.through_day
 FROM placement_span p JOIN class_group c ON (c.unit_id,c.id)=(p.unit_id,p.class_group_id)
 JOIN grade_level g ON (g.unit_id,g.id)=(c.unit_id,c.grade_level_id)
 WHERE p.unit_id=$3 AND p.effective_from <= $2 AND p.through_day >= $1
 ORDER BY g.position,c.name,c.id,p.effective_from`, from, to, unit)
		if err != nil {
			return fmt.Errorf("report placements: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var student, class, grade value.ID
			var name string
			var position int16
			var start, end value.Date
			if err := rows.Scan(&student, &class, &grade, &name, &position, &start, &end); err != nil {
				return fmt.Errorf("report placement: %w", err)
			}
			visit(student, class, grade, name, position, start, end)
		}
		return rows.Err()
	})
}
