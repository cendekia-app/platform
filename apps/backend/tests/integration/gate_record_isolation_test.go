//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/security"
)

// TestGateRecordIsolation proves another unit can neither read nor write security.gate_record.
func TestGateRecordIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, security.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	// asUnit runs stmt as the application role, writing to unit; it returns the
	// rows the unit then sees and the statement's error.
	asUnit := func(unit value.ID, stmt string, args ...any) (int, error) {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_id', $1, true)`, unit.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return 0, err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security.gate_record`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	const insert = `INSERT INTO security.gate_record(unit_id,id,version,entry_day,actor_id,action,request_key,digest,snapshot,expires_at,retry_until)
VALUES($2,$1,1,CURRENT_DATE,$1,'security.visit.create','key','digest','{}',now(),now())`
	if n, err := asUnit(unitA, insert, value.NewID(), unitA); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	keptApart(t, d, unitA, pgx.Identifier{"security", "gate_record"})
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, insert, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}
