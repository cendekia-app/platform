//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestCollectionInstructionIsolation verifies family permissions and cross-unit provider evidence.
func TestCollectionInstructionIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	for _, table := range []string{"collection_request", "collection_instruction", "gateway_notice", "gateway_capture"} {
		var blocked bool
		if err := d.Owner.QueryRow(ctx, `SELECT relrowsecurity AND relforcerowsecurity
 AND NOT has_table_privilege('cendekia_family',oid,'SELECT,INSERT,UPDATE,DELETE')
 AND NOT has_table_privilege('cendekia_app',oid,'UPDATE,DELETE') FROM pg_class WHERE oid=$1::regclass`, "finance."+table).Scan(&blocked); err != nil || !blocked {
			t.Fatalf("protection of %s: %v", table, err)
		}
	}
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.gateway_notice`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO finance.gateway_notice (id,binding_id,event_id,payment_id,instruction_id,amount,received_at,fingerprint,disputed) VALUES ($1,$1,$1,$1,$1,1000,now(),decode(repeat('01',32),'hex'),false)`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.gateway_notice (id,binding_id,event_id,payment_id,instruction_id,amount,received_at,fingerprint,disputed,unit_id) VALUES ($1,$1,$1,$1,$1,1000,now(),decode(repeat('01',32),'hex'),false,$2)`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}
