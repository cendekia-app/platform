//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// waitForLock returns once a session of the database waits for another one.
func waitForLock(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	for range 400 {
		var waits bool
		if err := db.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock')`).Scan(&waits); err != nil {
			t.Fatal(err)
		}
		if waits {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("nobody waited")
}
