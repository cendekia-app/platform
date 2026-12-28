//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestCollectionInstructionIsolation verifies family permissions and cross-unit provider evidence.
func TestCollectionInstructionIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	l := ledgerDBOn(t, d)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	for _, table := range []string{"collection_request", "collection_instruction", "gateway_notice", "gateway_capture", "collection_refund", "collection_decision", "gateway_refund", "gateway_batch", "gateway_batch_item", "gateway_settlement", "gateway_exception", "gateway_reconciliation"} {
		var blocked bool
		if err := d.Owner.QueryRow(ctx, `SELECT relrowsecurity AND relforcerowsecurity
 AND NOT has_table_privilege('cendekia_family',oid,'SELECT,INSERT,UPDATE,DELETE')
 AND NOT has_table_privilege('cendekia_app',oid,'UPDATE,DELETE') FROM pg_class WHERE oid=$1::regclass`, "finance."+table).Scan(&blocked); err != nil || !blocked {
			t.Fatalf("protection of %s: %v", table, err)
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
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM finance.gateway_notice`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	notice := value.NewID()
	if n, err := asUnit(unitA, `INSERT INTO finance.gateway_notice (id,binding_id,event_id,payment_id,instruction_id,amount,received_at,fingerprint,disputed) VALUES ($1,$1,$1,$1,$1,1000,now(),decode(repeat('01',32),'hex'),false)`, notice); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, `SELECT 1`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, `INSERT INTO finance.gateway_notice (id,binding_id,event_id,payment_id,instruction_id,amount,received_at,fingerprint,disputed,unit_id) VALUES ($1,$1,$1,$1,$1,1000,now(),decode(repeat('01',32),'hex'),false,$2)`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
	clearing := l.ensure(t, unitA, ledger.AccountSpec{Kind: ledger.KindFeeClearing, Holder: ledger.HolderUnit})
	suspense := l.ensure(t, unitA, ledger.AccountSpec{Kind: ledger.KindGatewaySuspense, Holder: ledger.HolderUnit})
	capture := value.NewID()
	journal, err := l.post(t, unitA, ledger.Journal{Source: ledger.SourceGatewayCapture, SourceRef: capture, On: l.today, RecordedBy: notice,
		Postings: []ledger.Posting{{Account: clearing, Amount: 1000}, {Account: suspense, Amount: -1000}}})
	if err != nil {
		t.Fatal(err)
	}
	// A stale request for a bill that has since been waived. All the money waits in suspense.
	if err = l.in(t, unitA, func(ctx context.Context, tx pgx.Tx) error {
		for _, stmt := range []string{
			`INSERT INTO fee_plan(id,school_year_id,fee_code,kind,title,amount,scope,schedule,authors,maker_subject,maker_staff,status,authority_record_id,authority_revision)
 VALUES ($1,$1,'spp','spp','SPP',1000,'{}','{}',ARRAY[$1::uuid],$1,$1,'draft',$1,1)`,
			`INSERT INTO fee_invoice(id,student_id,school_year_id,plan_id,fee_code,kind,title,occurrence,eligible_on,issued_on,posted_on,due_on,early_issued,
 gross_amount,relief_amount,authority_record_id,authority_revision)
 VALUES ($1,$1,$1,$1,'spp','spp','SPP','2027-01',current_date,current_date,current_date,current_date,false,1000,1000,$1,1)`,
			`INSERT INTO collection_request(id,guardian_id,student_id,request_key,invoice_id,bill_version,channel) VALUES ($1,$1,$1,'first',$1,1,'va')`,
			`INSERT INTO collection_instruction(id,binding_id,bank_account_id,merchant,amount,expires_at) VALUES ($1,$1,$1,'MT1',1000,now()+interval '1 hour')`,
		} {
			if _, e := tx.Exec(ctx, stmt, notice); e != nil {
				return e
			}
		}
		_, e := tx.Exec(ctx, `INSERT INTO gateway_capture(id,instruction_id,binding_id,payment_id,notice_id,journal_id,gross,applied,reason)
 VALUES ($1,$2,$2,$2,$2,$3,1000,0,'changed')`, capture, notice, journal)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if err = l.in(t, unitA, func(ctx context.Context, tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `INSERT INTO collection_refund(id,capture_id,amount,reason,maker_staff,maker_subject)
 VALUES($1,$2,750,'unallocated',$1,$1)`, notice, capture); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO collection_decision(id,maker_staff,maker_subject,checker_staff,checker_subject,approved,reason)
 VALUES($1,$1,$1,$2,$2,true,'evidence_confirmed')`, notice, value.NewID())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if err = l.in(t, unitA, func(ctx context.Context, tx pgx.Tx) error {
		for _, stmt := range []string{
			`INSERT INTO fee_statement_line(id,bank_account_id,credit_digest,reference_suffix,received_on,amount,importer_subject)
 VALUES($1,$1,decode(repeat('01',32),'hex'),'1234',current_date,250,$1)`,
			`INSERT INTO gateway_batch(id,binding_id,batch_id,bank_account_id,credit_digest,reported_on,gross,cost,withheld,net,details)
 VALUES ($1,$1,$1,$1,decode(repeat('01',32),'hex'),current_date,1000,0,750,250,'{}')`,
			`INSERT INTO gateway_exception(id,binding_id,provider_id,reported_on,issue,fingerprint)
 VALUES($1,$1,$1,current_date,'payment',decode(repeat('01',32),'hex'))`,
		} {
			if _, err := tx.Exec(ctx, stmt, notice); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO gateway_refund(id,binding_id,refund_id,confirmed_on,completed,journal_id)
 VALUES ($1,$1,$1,current_date,true,$2)`, notice, journal); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO gateway_batch_item(id,batch_id,request_id) VALUES ($1,$1,$1)`, notice); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO gateway_reconciliation(id,through_on,proof) VALUES ($1,current_date,jsonb_build_object('id',$1::uuid,'throughOn',current_date,'status','incomplete','source','nightly','issues','[]'::jsonb))`, notice); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO gateway_settlement(id,line_id,journal_id) VALUES ($1,$1,$2)`, notice, journal)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	keptApart(t, d, unitA,
		pgx.Identifier{"finance", "gateway_refund"}, pgx.Identifier{"finance", "gateway_batch"}, pgx.Identifier{"finance", "gateway_batch_item"}, pgx.Identifier{"finance", "gateway_settlement"}, pgx.Identifier{"finance", "gateway_exception"}, pgx.Identifier{"finance", "gateway_reconciliation"},
		pgx.Identifier{"finance", "collection_refund"}, pgx.Identifier{"finance", "collection_decision"},
		pgx.Identifier{"finance", "collection_request"},
		pgx.Identifier{"finance", "collection_instruction"},
		pgx.Identifier{"finance", "gateway_notice"},
		pgx.Identifier{"finance", "gateway_capture"},
	)
}

func TestGatewaySettlementAccounts(t *testing.T) {
	t.Parallel()
	l := ledgerDBOn(t, pg.NewDatabase(t))
	u := value.NewID()
	unit := func(k ledger.Kind) value.ID {
		return l.ensure(t, u, ledger.AccountSpec{Kind: k, Holder: ledger.HolderUnit})
	}
	bank := l.ensure(t, u, ledger.AccountSpec{Kind: ledger.KindFeeBank, Holder: ledger.HolderBankAccount, HolderID: value.NewID()})
	suspense, clearing, payable, cost := unit(ledger.KindGatewaySuspense), unit(ledger.KindFeeClearing), unit(ledger.KindRefundPayable), unit(ledger.KindGatewayExpense)
	post := func(source ledger.Source, ps ...ledger.Posting) error {
		_, err := l.post(t, u, ledger.Journal{Source: source, RecordedBy: value.NewID(), SourceRef: value.NewID(), On: l.today, Postings: ps})
		return err
	}
	leg := func(id value.ID, amount value.Rupiah) ledger.Posting {
		return ledger.Posting{Account: id, Amount: amount}
	}
	if err := post(ledger.SourceGatewayCapture, leg(clearing, 150000), leg(suspense, -150000)); err != nil {
		t.Fatal(err)
	}
	if err := post(ledger.SourceGatewayRefund, leg(suspense, 25000), leg(payable, -25000)); err != nil {
		t.Fatal(err)
	}
	if err := post(ledger.SourceGatewaySettlement, leg(bank, 124100), leg(cost, 900), leg(payable, 25000), leg(clearing, -150000)); err != nil {
		t.Fatal(err)
	}
	if err := post(ledger.SourceGatewaySettlement, leg(bank, 1), leg(clearing, -1)); err == nil {
		t.Fatal("negative clearing")
	}
	if err := post(ledger.SourceGatewaySettlement, leg(payable, 1), leg(bank, -1)); err == nil {
		t.Fatal("negative payable")
	}
}

func TestSettlementRolloutAndLapse(t *testing.T) {
	t.Parallel()
	const requests = "/finance/collection-refunds"
	const retry = "/finance/gateway-reconciliations/retry"
	const ask = `{"captureId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","reason":"excess","amount":20000}`
	const report = `{"day":"2026-12-10"}`
	reads := []string{requests, "/finance/gateway-payments", "/finance/gateway-settlements", "/finance/gateway-reconciliations"}
	off := newSavingsWorld(t)
	for _, path := range reads {
		off.must(off.call(off.subjects["treasurer"], "GET", path, ""), 403)
	}
	off.must(off.call(off.subjects["treasurer"], "POST", requests, ask), 403)
	off.must(off.call(off.subjects["treasurer"], "POST", retry, report), 403)

	w := newSavingsWorld(t)
	w.exec("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('finance.online_payments',$1,true),('finance.fees',$1,true)", w.unit)
	staff := w.subjects["treasurer"]
	principal := w.principal("kepala")
	for _, path := range reads {
		w.must(w.call(staff, "GET", path, ""), 200)
		w.must(w.call(principal, "GET", path, ""), 200)
		w.must(w.call(w.subjects["homeroom_a"], "GET", path, ""), 403)
	}
	w.must(w.call(principal, "POST", requests, ask), 403)
	w.must(w.call(principal, "POST", retry, report), 403)
	w.clock.now = w.clock.now.AddDate(1, 0, 0)
	for _, path := range reads {
		w.must(w.call(staff, "GET", path, ""), 200)
	}
	for path, body := range map[string]string{requests: ask, retry: report} {
		denied := w.call(staff, "POST", path, body)
		if denied.Code != 403 || !strings.Contains(denied.Body.String(), "module-read-only") {
			t.Fatalf("lapsed write to %s returned %d", path, denied.Code)
		}
	}
}
