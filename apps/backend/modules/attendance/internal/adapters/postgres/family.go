package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// ChildDays reads the child of a family scope. Outside such a scope the function has no child and returns nothing.
func (s Store) ChildDays(ctx context.Context) ([]d.ChildDay, error) {
	var days []d.ChildDay
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT school_day,status,late FROM attendance.family_days()`)
		if err != nil {
			return fmt.Errorf("query days: %w", err)
		}
		if days, err = pgx.CollectRows(rows, pgx.RowToStructByPos[d.ChildDay]); err != nil {
			return fmt.Errorf("scan days: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read a child's days: %w", err)
	}
	return days, nil
}
