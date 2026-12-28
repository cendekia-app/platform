//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
)

// TestGateDeviceIsolation proves another unit can neither read nor write attendance.gate_device.
func TestGateDeviceIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, attendance.Module)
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM attendance.gate_device`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO attendance.gate_device (id,label,kind,cloud_id,submission_key,fingerprint,digest,created_at) VALUES ($1,'desk','kiosk','','key',decode(repeat('cc',32),'hex'),decode(repeat('aa',32),'hex'),now())`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO attendance.gate_device (id, unit_id,label,kind,cloud_id,submission_key,fingerprint,digest,created_at) VALUES ($1, $2,'desk','kiosk','','key',decode(repeat('cc',32),'hex'),decode(repeat('bb',32),'hex'),now())`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
	if n, err := asUnit(unitB, `INSERT INTO attendance.gate_device(id,label,kind,cloud_id,submission_key,fingerprint,digest,created_at) VALUES ($1,'other','kiosk','','key',decode(repeat('cc',32),'hex'),decode(repeat('bb',32),'hex'),now())`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("create second reader: %v", err)
	}
	for _, tc := range []struct {
		query  string
		count  int
		denied bool
	}{
		{"SELECT count(id) FROM attendance.gate_device", 1, false},
		{"SELECT count(id) FROM attendance.gate_device WHERE unit_id=current_setting('app.unit_id')::uuid", 0, false},
		{"SELECT count(digest) FROM attendance.gate_device", 0, true},
		{"SELECT count(id) FROM attendance.gate_tap", 0, true},
		{"SELECT count(unit_id) FROM attendance.gate_policy", 0, true},
	} {
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, `SELECT set_config('app.unit_id',$1,true),set_config('app.gate_digest',repeat('aa',32),true),set_config('role','cendekia_gate',true)`, unitB.String()); err != nil {
			t.Fatal(err)
		}
		var n int
		err = tx.QueryRow(ctx, tc.query).Scan(&n)
		_ = tx.Rollback(ctx)
		if tc.denied {
			if err == nil || !strings.Contains(err.Error(), "42501") {
				t.Errorf("gate role should lack permission for %s", tc.query)
			}
		} else if err != nil || n != tc.count {
			t.Errorf("digest lookup found %d readers, want %d: %v", n, tc.count, err)
		}
	}
}
