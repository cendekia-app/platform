//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

// TestRubricIsolation proves another unit can neither read nor write a table of rubrics.
func TestRubricIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, grading.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB, work, student := value.NewID(), value.NewID(), value.NewID(), value.NewID()

	// asUnit runs stmt as the application role of unit and returns how many rows of table that unit then sees.
	asUnit := func(unit value.ID, table, stmt string, args ...any) (int, error) {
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM grading.`+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	for _, row := range []struct {
		table, insert string
		args          []any
	}{
		{"rubric", `INSERT INTO grading.rubric(unit_id,id,author_id,title,criteria,submission_key) VALUES($1,$2,$2,'A','[{}]','k')`, []any{value.NewID()}},
		{"rubric_use", `INSERT INTO grading.rubric_use(unit_id,kind,work_id,part_id,criteria) VALUES($1,'assignment',$2,$2,'[]')`, []any{work}},
		{"rubric_mark", `INSERT INTO grading.rubric_mark(unit_id,kind,work_id,part_id,student_id) VALUES($1,'assignment',$2,$2,$3)`, []any{work, student}},
	} {
		if n, err := asUnit(unitA, row.table, row.insert, append([]any{unitA}, row.args...)...); err != nil || n != 1 {
			t.Fatalf("%s: unit A writing its own row: %d rows, %v", row.table, n, err)
		}
		if n, err := asUnit(unitB, row.table, `SELECT 1`); err != nil || n != 0 {
			t.Fatalf("%s: unit B sees %d of unit A's rows (%v), want 0", row.table, n, err)
		}
		if _, err := asUnit(unitB, row.table, row.insert, append([]any{unitA}, row.args...)...); err == nil {
			t.Fatalf("%s: unit B wrote a row into unit A", row.table)
		}
	}
}
