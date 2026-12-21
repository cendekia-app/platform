//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// TestGuardianEvidenceIsolation proves another unit can neither read nor write people.guardian_evidence.
func TestGuardianEvidenceIsolation(t *testing.T) {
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
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return 0, err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM people.guardian_evidence`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO people.guardian_evidence (id) VALUES ($1)`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO people.guardian_evidence (id, unit_id) VALUES ($1, $2)`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}

func TestTransferDestinationIsolation(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, people.Module)
	f, src, dst, outside := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, src, dst)
	seedOrgUnits(t, d.Owner, value.NewID(), outside)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: src, Foundation: f, Subject: "operator", Write: true})
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[value.ID]bool{src: false, dst: true, outside: false, value.NewID(): false} {
		var valid bool
		if err := tx.QueryRow(ctx, "SELECT org.transfer_destination($1)", id).Scan(&valid); err != nil || valid != want {
			t.Fatalf("destination valid %v, want %v: %v", valid, want, err)
		}
	}
	rows, err := tx.Query(ctx, "SELECT id FROM org.transfer_units()")
	if err != nil {
		t.Fatal(err)
	}
	if ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID]); err != nil || len(ids) != 1 || ids[0] != dst {
		t.Fatalf("transfer units %v, want only the sibling unit: %v", ids, err)
	}
	for _, table := range []string{"guardian", "guardian_link", "guardian_match", "guardian_evidence", "guardian_authority", "guardian_pin", "guardian_pin_attempt", "transfer_offer"} {
		var forced bool
		if err := tx.QueryRow(ctx, "SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid=$1::regclass", "people."+table).Scan(&forced); err != nil || !forced {
			t.Fatalf("RLS %s: %v", table, err)
		}
	}
	for _, table := range []string{"guardian_authority", "guardian_pin_attempt", "guardian_evidence"} {
		var mutable bool
		if err := tx.QueryRow(ctx, "SELECT has_table_privilege($1,'UPDATE,DELETE')", "people."+table).Scan(&mutable); err != nil || mutable {
			t.Fatalf("append only %s: %v", table, err)
		}
	}
}
