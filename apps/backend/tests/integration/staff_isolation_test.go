//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// TestStaffIsolation proves a unit sees staff only through its own assignments, cannot write into another unit, and
// can reach other units' staff of its foundation only through match_staff, which returns no detail (FR-054, BR-006).
func TestStaffIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, people.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	mi, mts, other, foundation, otherFoundation := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
	staff := value.NewID()

	// asUnit runs fn as the application role scoped to unit and foundation, and commits.
	asUnit := func(unit, found value.ID, fn func(tx pgx.Tx) error) error {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_id', $1, true), set_config('app.unit_ids', $1, true),
 set_config('app.tenant_foundation_id', $2, true)`, unit.String(), found.String()); err != nil {
			t.Fatal(err)
		}
		if err := fn(tx); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	count := func(unit, found value.ID, table string) (n int) {
		t.Helper()
		if err := asUnit(unit, found, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM people.`+table).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// The MI registers a staff member with a NUPTK and an assignment.
	if err := asUnit(mi, foundation, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO people.staff (id, full_name, name_key, gender, nuptk) VALUES ($1,'Rina Susanti','rina susanti','female','1234567890123456')`, staff); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO people.staff_assignment (id, staff_id, position, starts_on) VALUES ($1,$2,'teacher','2026-07-01')`, value.NewID(), staff)
		return err
	}); err != nil {
		t.Fatalf("MI registering its own staff: %v", err)
	}
	if count(mi, foundation, "staff") != 1 || count(mi, foundation, "staff_assignment") != 1 {
		t.Fatal("the MI cannot read its own staff")
	}
	// Without an assignment the MTs sees nothing, and a unit of another foundation never does.
	if n := count(mts, foundation, "staff"); n != 0 {
		t.Fatalf("the MTs sees %d staff of the MI", n)
	}
	if n := count(other, otherFoundation, "staff"); n != 0 {
		t.Fatalf("another foundation sees %d staff", n)
	}

	// match_staff crosses units inside the foundation, returns only an ID, the name and the assignment flag, and
	// stops at the foundation boundary.
	matched := func(unit, found value.ID, nuptk string) (rows int, assigned bool) {
		t.Helper()
		if err := asUnit(unit, found, func(tx pgx.Tx) error {
			r, err := tx.Query(ctx, `SELECT assigned FROM people.match_staff(NULL, NULL, $1, NULL)`, nuptk)
			if err != nil {
				return err
			}
			for r.Next() {
				rows++
				if err := r.Scan(&assigned); err != nil {
					return err
				}
			}
			return r.Err()
		}); err != nil {
			t.Fatal(err)
		}
		return rows, assigned
	}
	if rows, assigned := matched(mts, foundation, "1234567890123456"); rows != 1 || assigned {
		t.Fatalf("MTs match: %d rows, assigned %v, want 1 unassigned", rows, assigned)
	}
	if rows, assigned := matched(mi, foundation, "1234567890123456"); rows != 1 || !assigned {
		t.Fatalf("MI match: %d rows, assigned %v, want 1 assigned", rows, assigned)
	}
	if rows, _ := matched(other, otherFoundation, "1234567890123456"); rows != 0 {
		t.Fatalf("another foundation matched %d staff", rows)
	}

	// The MTs cannot write into the MI, delete, or change an assignment's unit.
	if err := asUnit(mts, foundation, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO people.staff_assignment (id, unit_id, staff_id, position, starts_on) VALUES ($1,$2,$3,'treasurer','2026-07-01')`, value.NewID(), mi, staff)
		return err
	}); err == nil {
		t.Fatal("the MTs wrote an assignment into the MI")
	}
	if err := asUnit(mts, foundation, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO people.staff_assignment (id, staff_id, position, starts_on) VALUES ($1,$2,'teacher','2026-07-01')`, value.NewID(), staff)
		return err
	}); err != nil {
		t.Fatalf("the MTs adding its own assignment: %v", err)
	}
	for _, stmt := range []string{`DELETE FROM people.staff_assignment`, `DELETE FROM people.staff`, `UPDATE people.staff_assignment SET unit_id = gen_random_uuid()`} {
		if err := asUnit(mi, foundation, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, stmt); return err }); err == nil {
			t.Fatalf("%q succeeded", stmt)
		}
	}
	// A match token is private to the unit that asked.
	if err := asUnit(mi, foundation, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO people.staff_match (id, subject, staff_id, token_digest, expires_at) VALUES ($1,'op',$2,sha256('t'::bytea),now()+interval '15 min')`, value.NewID(), staff)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n := count(mts, foundation, "staff_match"); n != 0 {
		t.Fatalf("the MTs sees %d match tokens of the MI", n)
	}
}
