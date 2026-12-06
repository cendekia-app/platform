// Package flag reads feature flags and module kill switches from the
// feature_flags table, globally and per unit. Flags change with an SQL
// update, without a deploy and without a third-party vendor.
package flag

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Schema is the database schema that holds the feature_flags table.
const Schema = "flag"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the goose migrations of the flag schema.
func Migrations() fs.FS {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// Store reads flags. It is safe for concurrent use.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns a Store that reads through pool, whose search_path must be
// Schema.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Enabled reports whether flag key is on for unit. A unit row
// wins over the global row; without either, def is returned. Kill switches use
// def = true, rollouts use def = false.
func (s *Store) Enabled(ctx context.Context, key string, unit value.ID, def bool) (bool, error) {
	var on bool
	err := s.pool.QueryRow(ctx, `
		SELECT enabled FROM feature_flags
		WHERE key = $1 AND (unit_id = $2 OR unit_id IS NULL)
		ORDER BY unit_id NULLS LAST
		LIMIT 1`, key, unit).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		return def, nil
	}
	if err != nil {
		return false, fmt.Errorf("flag %s: %w", key, err)
	}
	return on, nil
}
