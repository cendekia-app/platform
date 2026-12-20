//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// TestPlacementIsolation proves another unit can neither read nor write roster.placement.
func TestPlacementIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, roster.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	_, group, enrol := seedPlacementParents(t, d.Owner, unitA)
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM roster.placement`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO roster.placement (id,enrolment_id,class_group_id,effective_from,recorded_by) VALUES ($1,$2,$3,'2027-02-01','operator')`, value.NewID(), enrol, group); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO roster.placement (id, unit_id,enrolment_id,class_group_id,effective_from,recorded_by,revision) VALUES ($1, $2,$3,$4,'2027-03-01','operator',2)`, value.NewID(), unitA, enrol, group); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
	for _, stmt := range []string{"UPDATE roster.placement SET recorded_by='edit'", "DELETE FROM roster.placement"} {
		if _, err := asUnit(unitA, stmt); err == nil {
			t.Fatal("placement was mutable")
		}
	}
}
func seedPlacementParents(t *testing.T, owner *pgxpool.Pool, unit value.ID) (value.ID, value.ID, value.ID) {
	t.Helper()
	year, sem, grade, group, enrol := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30')", year, unit)
	exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30')", sem, unit, year)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, unit)
	exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A')", group, unit, year, grade)
	exec("INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id) VALUES ($1,$2,$3,$4)", enrol, unit, value.NewID(), sem)
	return sem, group, enrol
}
