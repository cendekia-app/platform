//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// TestIdentifierCheckIsolation proves another unit can neither read nor write people.identifier_check.
func TestIdentifierCheckIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, people.Module)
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
		if len(args) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO people.identifier_candidate(id,entity_kind,entity_id,namespace,version,recorded_by) VALUES ($1,'student',$1,'nisn',1,$1)`, args[0]); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return 0, err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM people.identifier_check`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO people.identifier_check (id, candidate_id, issuer_source, outcome, checked_on, verified_by) VALUES ($1, $1, 'verval_pd', 'confirmed', DATE '2027-01-01', $1)`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO people.identifier_check (id, candidate_id, issuer_source, outcome, checked_on, verified_by, unit_id) VALUES ($1, $1, 'verval_pd', 'confirmed', DATE '2027-01-01', $1, $2)`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}
