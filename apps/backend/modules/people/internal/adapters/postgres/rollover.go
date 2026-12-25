package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

// WriteIn runs fn on another module's transaction, holding the unit's student lock, and gives the transaction back with
// the schema it came with.
func (s *StudentStore) WriteIn(ctx context.Context, tx pgx.Tx, fn func(application.StudentWriter) error) error {
	var schema string
	if err := tx.QueryRow(ctx, "SELECT current_setting('search_path')").Scan(&schema); err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	scope, err := peopleImportScope(ctx, tx)
	if err != nil {
		return err
	}
	w := &writer{store: s, tx: tx, q: New(tx), unit: scope.Unit, subject: scope.Subject}
	if err := w.q.LockStudents(ctx, "people.student:"+scope.Unit.String()); err != nil {
		return fmt.Errorf("lock students: %w", err)
	}
	if err := fn(w); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('search_path',$1,true)", schema); err != nil {
		return fmt.Errorf("restore schema: %w", err)
	}
	return nil
}

// StudentsForRollover lists the unit's active students, or the named ones whatever their status, by name.
func (s *StudentStore) StudentsForRollover(ctx context.Context, tx pgx.Tx, ids []value.ID) ([]application.RolloverStudent, error) {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return nil, tenancy.ErrForbidden
	}
	rows, err := tx.Query(ctx, `SELECT id,full_name,coalesce(nis,''),status_since FROM people.student
 WHERE unit_id=$1 AND (CASE WHEN $2::uuid[] IS NULL THEN status='active' ELSE id=ANY($2) END) ORDER BY name_key,id`, scope.Unit, ids)
	if err != nil {
		return nil, fmt.Errorf("list rollover students: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[application.RolloverStudent])
	if err != nil {
		return nil, fmt.Errorf("collect rollover students: %w", err)
	}
	return out, nil
}
