//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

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

	in := func(settings map[string]string, run func(exec func(string, ...any) error, rows func() int)) {
		t.Helper()
		tx, err := app.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(t.Context()) }()
		for key, v := range settings {
			if _, err := tx.Exec(t.Context(), `SELECT set_config($1,$2,true)`, key, v); err != nil {
				t.Fatal(err)
			}
		}
		run(func(query string, args ...any) error {
			_, err := tx.Exec(t.Context(), query, args...)
			return err
		}, func() int {
			var n int
			if err := tx.QueryRow(t.Context(), count).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		})
		if err := tx.Commit(t.Context()); err != nil && err.Error() != "commit unexpectedly resulted in rollback" {
			t.Fatal(err)
		}
	}
	register := func(unit value.ID) map[string]string {
		return map[string]string{"app.unit_id": unit.String(), "affairs.aid": "on"}
	}

	in(register(unitA), func(exec func(string, ...any) error, rows func() int) {
		if err := exec(insert, unitA); err != nil || rows() != 1 {
			t.Fatalf("unit A writing its own record: %v", err)
		}
	})
	in(map[string]string{"app.unit_id": unitA.String()}, func(exec func(string, ...any) error, rows func() int) {
		if n := rows(); n != 0 {
			t.Errorf("%d records without the register's setting", n)
		}
		if err := exec(insert, unitA); err == nil {
			t.Error("a record was written without the register's setting")
		}
	})
	in(register(unitB), func(exec func(string, ...any) error, rows func() int) {
		if n := rows(); n != 0 {
			t.Errorf("unit B sees %d of unit A's records", n)
		}
		if err := exec(insert, unitA); err == nil {
			t.Error("unit B wrote a record into unit A")
		}
	})
	foundation := register(unitB)
	foundation["app.readable_units"] = "{" + unitA.String() + "}"
	in(foundation, func(_ func(string, ...any) error, rows func() int) {
		if n := rows(); n != 0 {
			t.Errorf("a foundation scope sees %d records", n)
		}
	})
}
