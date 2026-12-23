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
	"sync"
	"time"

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

type cacheKey struct {
	key  string
	unit value.ID
}

type cacheEntry struct {
	found   bool
	enabled bool
	until   time.Time
}

// Store reads flags with up to a 60-second cache (NFR-001). It is safe for concurrent use.
type Store struct {
	pool  *pgxpool.Pool
	clock value.Clock
	mu    sync.RWMutex
	cache map[cacheKey]cacheEntry
}

// NewStore returns a Store that reads through pool, whose search_path must be Schema.
func NewStore(pool *pgxpool.Pool) *Store {
	return NewStoreWithClock(pool, value.SystemClock{})
}

// NewStoreWithClock returns a Store backed by the supplied clock for caching.
func NewStoreWithClock(pool *pgxpool.Pool, clock value.Clock) *Store {
	if clock == nil {
		clock = value.SystemClock{}
	}
	return &Store{pool: pool, clock: clock, cache: make(map[cacheKey]cacheEntry)}
}

// Enabled reports whether flag key is on for unit. A unit row wins over the
// global row; without either, def is returned. Kill switches use def = true,
// rollouts use def = false.
func (s *Store) Enabled(ctx context.Context, key string, unit value.ID, def bool) (bool, error) {
	ck := cacheKey{key: key, unit: unit}
	now := s.clock.Now()
	s.mu.RLock()
	entry, ok := s.cache[ck]
	s.mu.RUnlock()
	if ok && now.Before(entry.until) {
		if !entry.found {
			return def, nil
		}
		return entry.enabled, nil
	}
	var on bool
	found := true
	err := s.pool.QueryRow(ctx, `
		SELECT enabled FROM flag.feature_flags
		WHERE key = $1 AND (unit_id = $2 OR unit_id IS NULL)
		ORDER BY unit_id NULLS LAST
		LIMIT 1`, key, unit).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		found = false
	} else if err != nil {
		return false, fmt.Errorf("flag %s: %w", key, err)
	}
	s.mu.Lock()
	s.cache[ck] = cacheEntry{found: found, enabled: on, until: now.Add(time.Minute)}
	s.mu.Unlock()
	if !found {
		return def, nil
	}
	return on, nil
}

// EffectiveForUnit loads the effective value for every declared flag in defs
// (unit override, else global value, else declared default). It queries directly
// so callers always observe the latest state after console changes within NFR-001.
func (s *Store) EffectiveForUnit(ctx context.Context, unit value.ID, defs []Definition) (map[string]bool, error) {
	out := make(map[string]bool, len(defs))
	if len(defs) == 0 {
		return out, nil
	}
	keys := make([]string, len(defs))
	for i, d := range defs {
		keys[i] = d.Key
		out[d.Key] = d.Default
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (key) key, enabled
		FROM flag.feature_flags
		WHERE key = ANY($1::text[]) AND (unit_id = $2 OR unit_id IS NULL)
		ORDER BY key ASC, unit_id NULLS LAST`, keys, unit)
	if err != nil {
		return nil, fmt.Errorf("flag: list unit flags: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var on bool
		if err := rows.Scan(&key, &on); err != nil {
			return nil, fmt.Errorf("flag: scan unit flag: %w", err)
		}
		out[key] = on
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("flag: iterate unit flags: %w", err)
	}
	return out, nil
}
