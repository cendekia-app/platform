//go:build integration

package integration

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
)

// TestCorrectionRequestIsolation proves another unit can neither read nor write attendance.correction_request.
func TestCorrectionRequestIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, attendance.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()
	const row = `INSERT INTO attendance.correction_request (id,register_id,class_group_id,school_day,semester_id,base_revision,kind,reason,basis,marks,maker_id,request_key,fingerprint,created_at)
 VALUES ($1,gen_random_uuid(),gen_random_uuid(),'2027-02-12',gen_random_uuid(),1,'void','roster_change',repeat('a',64),NULL,gen_random_uuid(),'k',repeat('b',64),now())`
	foreign := strings.Replace(strings.Replace(row, "(id,", "(unit_id,id,", 1), "VALUES ($1,", "VALUES ($2,$1,", 1)

	// asUnit runs stmt as the application role, writing to unit; it returns the
	// rows the unit then sees and the statement's error.
	asUnit := func(unit value.ID, stmt string, args ...any) (int, error) {
		t.Helper()
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true})
		var n int
		err := db.InTenantTx(scoped, app, "check request isolation", func(tx db.TenantTx) error {
			if _, err := tx.Exec(scoped, stmt, args...); err != nil {
				return err
			}
			return tx.QueryRow(scoped, `SELECT count(*) FROM attendance.correction_request`).Scan(&n)
		})
		return n, err
	}

	if n, err := asUnit(unitA, row, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	var denied *pgconn.PgError
	if _, err := asUnit(unitB, foreign, value.NewID(), unitA); !errors.As(err, &denied) || denied.Code != "42501" {
		t.Fatalf("expected RLS to reject unit B's write into unit A: %v", err)
	}
}
