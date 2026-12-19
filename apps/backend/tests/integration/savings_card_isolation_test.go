//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestSavingsCardIsolation proves another unit can neither read nor write finance.savings_card.
func TestSavingsCardIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	var protected int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM pg_class
 WHERE relnamespace='finance'::regnamespace AND relname IN ('savings_account','savings_card','inbox')
 AND relrowsecurity AND relforcerowsecurity`).Scan(&protected); err != nil || protected != 3 {
		t.Fatalf("forced RLS on %d of 3 tables: %v", protected, err)
	}
	unitA, unitB := value.NewID(), value.NewID()
	account := value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.savings_account (id,unit_id,student_id) VALUES ($1,$2,$3)`, account, unitA, value.NewID()); err != nil {
		t.Fatal(err)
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
		var foreign bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM finance.inbox WHERE unit_id <> tenancy.current_unit())`).Scan(&foreign); err != nil || foreign {
			t.Fatalf("foreign inbox visible: %v, %v", foreign, err)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.savings_card`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	eventID := value.NewID()
	if _, err := asUnit(unitA, `INSERT INTO finance.inbox(event_id,handler) VALUES ($1,'finance.open_savings')`, eventID); err != nil {
		t.Fatal(err)
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.inbox(event_id,handler,unit_id) VALUES ($1,'finance.open_savings',$2)`, value.NewID(), unitA); err == nil {
		t.Fatal("foreign inbox write succeeded")
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.inbox(event_id,handler) VALUES ($1,'finance.open_savings')`, eventID); err != nil {
		t.Fatal(err)
	}
	if n, err := asUnit(unitA, `INSERT INTO finance.savings_card (id,account_id,code,issued_at,issue_key) VALUES ($1,$2,'ABCDEFGHIJKLMNOPQRSTUVWXYZ',now(),'a')`, value.NewID(), account); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.savings_card (id, unit_id,account_id,code,issued_at,issue_key,status,blocked_at,blocked_reason) VALUES ($1,$2,$3,'ZYXWVUTSRQPONMLKJIHGFEDCBA',now(),'b','blocked',now(),'lost')`, value.NewID(), unitA, account); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}
