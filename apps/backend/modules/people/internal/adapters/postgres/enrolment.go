package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

// StudentDays reads the status history: a status holds from its effective day until the day before the next one.
func (s *StudentStore) StudentDays(ctx context.Context, ranges []application.DayRange) ([]int64, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return nil, tenancy.ErrForbidden
	}
	from, to := make([]value.Date, len(ranges)), make([]value.Date, len(ranges))
	for i, r := range ranges {
		from[i], to[i] = r.From, r.To
	}
	var days []int64
	err := db.InTenantBatch(ctx, s.pool, func(b *pgx.Batch) {
		b.Queue(`WITH spell AS (
 SELECT to_status, effective_on AS starts, lead(effective_on) OVER (PARTITION BY student_id ORDER BY effective_on, created_at, id) AS ends
 FROM student_status_entry WHERE unit_id = $3)
SELECT coalesce(sum(least(coalesce(s.ends, r.last + 1), r.last + 1) - greatest(s.starts, r.first)) FILTER (WHERE s.starts IS NOT NULL), 0)::bigint
FROM unnest($1::date[], $2::date[]) WITH ORDINALITY r(first, last, position)
LEFT JOIN spell s ON s.to_status = 'active' AND s.starts <= r.last AND (s.ends IS NULL OR s.ends > r.first)
GROUP BY r.position ORDER BY r.position`, from, to, scope.Unit).Query(func(rows pgx.Rows) error {
			var err error
			days, err = pgx.CollectRows(rows, pgx.RowTo[int64])
			return err //nolint:wrapcheck // StudentDays says what was read.
		})
	})
	if err != nil {
		return nil, fmt.Errorf("count student days: %w", err)
	}
	return days, nil
}

// Headcount counts pupils who study now and people with a position on the day. Someone with two positions counts once.
func (s *StudentStore) Headcount(ctx context.Context, on value.Date) (application.Heads, error) {
	var out application.Heads
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return out, tenancy.ErrForbidden
	}
	err := db.InTenantBatch(ctx, s.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT (SELECT count(*) FROM student WHERE unit_id = $1 AND status = 'active'),
 (SELECT count(DISTINCT staff_id) FROM staff_assignment WHERE unit_id = $1 AND starts_on <= $2 AND (ends_on IS NULL OR ends_on >= $2))`,
			scope.Unit, on).QueryRow(func(row pgx.Row) error {
			return row.Scan(&out.Students, &out.Staff) //nolint:wrapcheck // Headcount says what was read.
		})
	})
	if err != nil {
		return out, fmt.Errorf("count people: %w", err)
	}
	return out, nil
}
