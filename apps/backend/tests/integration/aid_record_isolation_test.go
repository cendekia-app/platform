//go:build integration

package integration

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs"
)

// TestAidRecordIsolation proves affairs.aid_record opens only to its own unit, and only in a transaction that the register
// opened (spec 0042 FR-018): neither another unit nor a foundation's read-only scope sees it.
func TestAidRecordIsolation(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, affairs.Module)
	app, err := pgxpool.New(t.Context(), d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()
	const insert = `INSERT INTO affairs.aid_record(id,unit_id,student_id,source,period,ground,proposed_on,decision,recorded_by,submission_key,request_hash)
 VALUES (gen_random_uuid(),$1,gen_random_uuid(),'kemendikdasmen','2027','KIP','2027-01-10','pending',gen_random_uuid(),'k','h')`
	const count = `SELECT count(*) FROM affairs.aid_record`

	check := func(t *testing.T, scope tenancy.Scope, register bool, want int) error {
		t.Helper()
		ctx := tenancy.With(t.Context(), scope)
		return db.InTenantTx(ctx, app, "check aid isolation", func(tx db.TenantTx) error {
			if register {
				if _, err := tx.Exec(ctx, `SELECT set_config('affairs.aid','on',true)`); err != nil {
					t.Fatal(err)
				}
			}
			var writable, readable, enabled bool
			if err := tx.QueryRow(ctx, `SELECT tenancy.current_unit() IS NOT NULL, $1::uuid = ANY(tenancy.readable_units()),
 coalesce(current_setting('affairs.aid',true)='on',false)`, unitA).Scan(&writable, &readable, &enabled); err != nil {
				t.Fatal(err)
			}
			if writable != scope.Write || readable != (scope.Unit != unitB) || enabled != register {
				t.Fatal("unexpected unit scope or register setting")
			}
			var n int
			if err := tx.QueryRow(ctx, count).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != want {
				t.Errorf("visible aid records: got %d, want %d", n, want)
			}
			if want == 1 {
				return nil
			}
			if _, err := tx.Exec(ctx, insert, unitA); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, count).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 1 {
				t.Errorf("writer sees %d records after insert, want 1", n)
			}
			return nil
		})
	}
	owner := tenancy.Scope{Unit: unitA, Write: true}
	if err := check(t, owner, true, 0); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name     string
		scope    tenancy.Scope
		register bool
	}{
		{"without register setting", owner, false},
		{"other unit", tenancy.Scope{Unit: unitB, Write: true}, true},
		{"read-only unit", tenancy.Scope{Unit: unitA}, true},
		{"foundation", tenancy.Scope{Foundation: value.NewID(), Units: []value.ID{unitB, unitA}}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var denied *pgconn.PgError
			if err := check(t, test.scope, test.register, 0); !errors.As(err, &denied) || denied.Code != "42501" {
				t.Fatal("expected RLS to deny insert with 42501")
			}
		})
	}
	if err := check(t, owner, true, 1); err != nil {
		t.Fatal(err)
	}
}
