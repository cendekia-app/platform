package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// Names reads the names of a foundation and its units in console scope.
func (r *ConsoleRepository) Names(ctx context.Context, foundation value.ID) (domain.FoundationNames, error) {
	out := domain.FoundationNames{Units: map[value.ID]string{}}
	err := db.InConsoleBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue("SELECT name FROM org.foundation WHERE id = $1", foundation).QueryRow(func(row pgx.Row) error { return row.Scan(&out.Name) })
		b.Queue("SELECT u.id, u.name FROM org.unit u JOIN org.institution i ON i.id = u.institution_id WHERE i.foundation_id = $1", foundation).Query(func(rows pgx.Rows) error {
			var id value.ID
			var name string
			_, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error { out.Units[id] = name; return nil })
			return err //nolint:wrapcheck // Names says what was read.
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, domain.ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("read foundation names: %w", err)
	}
	return out, nil
}
