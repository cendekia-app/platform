//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestFeeStatementLineIsolation proves another unit can neither read nor write finance.fee_statement_line.
func TestFeeStatementLineIsolation(t *testing.T) {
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

	for _, table := range []string{"finance.fee_statement_line", "finance.fee_statement_claim"} {
		var allowed bool
		if err := d.Owner.QueryRow(ctx, "SELECT has_table_privilege('cendekia_family',$1,'SELECT,INSERT,UPDATE,DELETE')", table).Scan(&allowed); err != nil || allowed {
			t.Fatalf("family access to %s: %t, %v", table, allowed, err)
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.fee_statement_line`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, `INSERT INTO finance.fee_statement_line (id,bank_account_id,credit_digest,reference_suffix,received_on,amount,importer_subject) VALUES ($1,$1,decode(repeat('01',32),'hex'),'A123',current_date,1200,$1)`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.fee_statement_line (id,bank_account_id,credit_digest,reference_suffix,received_on,amount,importer_subject,unit_id) VALUES ($1,$1,decode(repeat('01',32),'hex'),'A123',current_date,1200,$1,$2)`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
	if _, err := asUnit(unitA, `WITH credit AS (
   INSERT INTO finance.fee_bank_credit(id,bank_account_id,credit_digest,verified_amount,verified_on,evidence_reference,verifier_subject,claim_owner)
   SELECT $1,bank_account_id,credit_digest,amount,received_on,'A123',importer_subject,'fees' FROM finance.fee_statement_line RETURNING id
 ) INSERT INTO finance.fee_statement_claim(id,line_id,bank_credit_id,disagrees)
 SELECT $2,l.id,c.id,false FROM finance.fee_statement_line l CROSS JOIN credit c`, value.NewID(), value.NewID()); err != nil {
		t.Fatal(err)
	}
	keptApart(t, d, unitA,
		pgx.Identifier{"finance", "fee_statement_line"},
		pgx.Identifier{"finance", "fee_statement_claim"},
	)
}

func TestStatementRolloutAndLapse(t *testing.T) {
	t.Parallel()
	const list = "/finance/fee-statement-lines"
	// Flags cache on the system clock. Use separate schools for the two rollout states.
	off := newSavingsWorld(t)
	off.must(off.call(off.subjects["treasurer"], "GET", list, ""), 403)
	w := newSavingsWorld(t)
	staff := w.subjects["treasurer"]
	w.exec("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('finance.bank_statements',$1,true),('finance.fees',$1,true)", w.unit)
	w.must(w.call(staff, "GET", list, ""), 200)
	w.must(w.call(w.subjects["homeroom_a"], "GET", list, ""), 403)
	w.clock.now = w.clock.now.AddDate(1, 0, 0) // past the seeded agreement's end
	w.must(w.call(staff, "GET", list, ""), 200)
	body := `{"bankAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","lines":[{"accountLast4":"4821","receivedOn":"2027-02-12","reference":"BANK0123","amount":20000}]}`
	denied := w.call(staff, "POST", "/finance/fee-statements", body)
	if denied.Code != 403 || !strings.Contains(denied.Body.String(), "module-read-only") {
		t.Fatalf("lapsed statement write: %d", denied.Code)
	}
}
