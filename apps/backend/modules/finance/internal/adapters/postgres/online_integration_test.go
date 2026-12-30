//go:build integration

package postgres_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestGatewayNoticeCommitFailure(t *testing.T) {
	t.Parallel()
	f, n, bill := onlineFixture(t)
	// Fail the first commit after all postings have been attempted. Sequence
	// increments survive rollback so the identical delivery can succeed next.
	if _, err := f.owner.Exec(f.ctx, `CREATE SEQUENCE finance.delivery_attempt;
 GRANT USAGE ON SEQUENCE finance.delivery_attempt TO cendekia_app;
 CREATE FUNCTION finance.reject_first_notice() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN
   IF nextval('finance.delivery_attempt')=1 THEN
     RAISE EXCEPTION 'notice unavailable' USING ERRCODE='P0001';
   END IF;
   RETURN NEW;
 END $$;
 CREATE CONSTRAINT TRIGGER reject_first_notice AFTER INSERT ON finance.gateway_notice
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION finance.reject_first_notice()`); err != nil {
		t.Fatal(err)
	}
	before := f.gatewayBooks(t)
	var failure *pgconn.PgError
	if err := f.repo.Capture(t.Context(), n, true); !errors.As(err, &failure) || failure.Message != "notice unavailable" {
		t.Fatal("expected notice commit failure", err)
	}
	if f.gatewayBooks(t) != before || f.invoice(t, bill).Balance != n.Quoted {
		t.Fatal("failed notice left a posting or changed the bill")
	}
	if err := f.repo.Capture(t.Context(), n, true); err != nil {
		t.Fatal(err)
	}
	if got := f.gatewayBooks(t); got.Notices != 1 || got.Captures != 1 || got.Receipts != 1 || f.invoice(t, bill).Balance != 0 {
		t.Fatal("retry did not record the payment", got)
	}
}

func TestOnlineBills(t *testing.T) {
	f := statementFixture(t)
	id := f.bill(t).InvoiceIDs[0]
	scope, _ := tenancy.From(f.ctx)
	scope.Write = false
	scope.Guardian = value.NewID()
	scope.Child = f.student
	scope.Subject = value.NewID().String()
	ctx := tenancy.With(t.Context(), scope)
	now := time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)
	m := a.Merchant{ID: value.NewID(), Foundation: value.NewID(), Unit: scope.Unit, Bank: f.statementBank(t), Name: "Sekolah Uji", Lifetime: time.Hour}
	r := f.repo
	page, err := r.Bills(ctx, "")
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != id {
		t.Fatal("read own bills", err)
	}
	in := a.CollectionRequest{InvoiceID: id, Version: page.Items[0].Version, Channel: "va"}
	create := func(key string) value.ID {
		t.Helper()
		order, err := r.Request(ctx, in, key)
		if err != nil {
			t.Fatal(err)
		}
		if err = r.Provision(ctx, m, order); err != nil {
			t.Fatal(err)
		}
		return order
	}
	order := create("first")
	if create("first") != order {
		t.Fatal("lost response")
	}
	in.Channel = "qris"
	if _, err = r.Request(ctx, in, "first"); !errors.Is(err, a.FeeError("idempotency-conflict")) {
		t.Fatal("reused key", err)
	}
	sibling := scope
	sibling.Child = value.NewID()
	foreign := tenancy.With(t.Context(), sibling)
	if _, err = r.Request(foreign, in, "forbidden"); !errors.Is(err, a.FeeNotFound) {
		t.Fatal("sibling request", err)
	}
	if _, _, err = r.Instruction(foreign, order); !errors.Is(err, a.FeeNotFound) {
		t.Fatal("sibling read", err)
	}
	if bills, err := r.Bills(foreign, ""); err != nil || len(bills.Items) != 0 {
		t.Fatal("sibling bills", err)
	}
	qr := create("qr")
	expired := create("expired")
	blocked := create("inactive")
	n := a.ProviderCredit{Merchant: m, Order: order, Quoted: 150003, Amount: 50000, Channel: "va", PaidAt: now, Payment: value.NewID(), Event: value.NewID()}
	wrong := n
	wrong.Quoted++
	if err = r.Capture(t.Context(), wrong, true); !errors.Is(err, a.InvalidSignature) {
		t.Fatal("wrong quote", err)
	}
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- r.Capture(t.Context(), n, true) }()
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	capture := func(c a.ProviderCredit, active bool) {
		t.Helper()
		if err := r.Capture(t.Context(), c, active); err != nil {
			t.Fatal(err)
		}
	}
	n.Event = value.NewID()
	capture(n, true)
	n.Amount++
	capture(n, true)
	out, binding, err := r.Instruction(ctx, order)
	if err != nil || out.Status != "partial" || out.Receipt == nil || out.Receipt.Amount != 50000 || binding != m.ID {
		t.Fatal("partial receipt", out.Status, err)
	}
	n.Payment, n.Event = value.NewID(), value.NewID()
	capture(n, true)
	stale, err := r.Request(ctx, in, "stale")
	if err != nil || !errors.Is(r.Provision(ctx, m, stale), a.FeeVersion) {
		t.Fatal("stale order", err)
	}
	n.Order, n.Channel, n.Amount = qr, "qris", 150003
	n.Payment, n.Event = value.NewID(), value.NewID()
	capture(n, true)
	n.Order, n.PaidAt = expired, now.Add(m.Lifetime)
	n.Payment, n.Event = value.NewID(), value.NewID()
	capture(n, true)
	n.Order, n.PaidAt = blocked, now
	n.Payment, n.Event = value.NewID(), value.NewID()
	capture(n, false)
	i := f.invoice(t, id)
	if i.Balance != 100003 {
		t.Fatal("extra allocation")
	}
	in.Version, in.Channel = i.Version, "va"
	n.Order, n.Channel, n.Amount, n.Quoted = create("final"), "va", 100020, i.Balance
	n.Payment, n.Event = value.NewID(), value.NewID()
	capture(n, true)
	if f.invoice(t, id).Balance != 0 {
		t.Fatal("excess not capped")
	}
	last, _, err := r.Instruction(ctx, n.Order)
	if err != nil || last.Status != "paid" || last.Receipt == nil || last.Receipt.Amount != 100003 {
		t.Fatal("last receipt", err)
	}
	c := f.checker
	c.Read, c.Operation, c.Permission, c.Input = true, "listGatewayPayments", "finance.gateway_payment.read", a.GatewayQuery{Limit: 50}
	raw, err := r.ExecuteFee(f.ctx, c)
	var audit a.GatewayPage
	if err != nil || json.Unmarshal(raw, &audit) != nil || len(audit.Items) != 6 {
		t.Fatal("review credits", err, len(audit.Items))
	}
	for j, want := range []string{"excess", "unavailable", "expired", "changed", "duplicate", "applied"} {
		if audit.Items[j].Reason != want {
			t.Fatal("reason", j, audit.Items[j].Reason)
		}
	}
	if !audit.Items[5].Disputed || audit.Items[0].Held != 17 {
		t.Fatal("dispute or excess missing")
	}
}

// The reserved receipt is on December's bill, but its last Rp20,000 needs November's bill.
// Two genuine VA payments can each fit on their own. Only one may become a receipt.
func TestOnlineCreditsLeaveRoomForHeldMoney(t *testing.T) {
	f := statementFixture(t)
	december, november, receipt := f.splitCorrection(t)
	scope, _ := tenancy.From(f.ctx)
	scope.Guardian, scope.Child, scope.Subject, scope.Write = value.NewID(), f.student, value.NewID().String(), false
	ctx := tenancy.With(t.Context(), scope)
	m := a.Merchant{ID: value.NewID(), Unit: scope.Unit, Foundation: value.NewID(), Bank: f.statementBank(t), Name: "Sekolah Uji", Lifetime: time.Hour}
	in := a.CollectionRequest{InvoiceID: november, Version: f.invoice(t, november).Version, Channel: "va"}
	credits := make([]a.ProviderCredit, 2)
	for j := range credits {
		order, err := f.repo.Request(ctx, in, value.NewID().String())
		if err != nil {
			t.Fatal(err)
		}
		if err = f.repo.Provision(ctx, m, order); err != nil {
			t.Fatal(err)
		}
		credits[j] = a.ProviderCredit{Merchant: m, Order: order, Payment: value.NewID(), Event: value.NewID(), Quoted: 150_003, Amount: 70_000, Channel: "va", PaidAt: time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)}
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, credit := range credits {
		go func() { <-start; done <- f.repo.Capture(t.Context(), credit, true) }()
	}
	close(start)
	for range credits {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	for _, credit := range credits {
		if err := f.repo.Capture(t.Context(), credit, true); err != nil {
			t.Fatal(err)
		}
	}
	var page a.GatewayPage
	c := f.checker
	c.Read = true
	f.call(t, c, "listGatewayPayments", value.ID{}, 0, a.GatewayQuery{Limit: 50}, &page, nil)
	if len(page.Items) != 2 {
		t.Fatalf("got %d captures, want two", len(page.Items))
	}
	var allocated, held int
	for _, line := range page.Items {
		switch {
		case line.Amount == 70_000 && line.Applied == 70_000 && line.ReceiptID != nil && line.Held == 0:
			allocated++
		case line.Amount == 70_000 && line.Applied == 0 && line.Held == 70_000 && line.Available == 70_000 && line.Reason == "unavailable" && line.ReceiptID == nil:
			held++
		}
	}
	if left := f.invoice(t, november).Balance; left != 80_003 || allocated != 1 || held != 1 {
		t.Fatalf("balance %d, receipts %d, held credits %d, want 80003, 1, 1", left, allocated, held)
	}
	replacement := cashPayment(december, 150_003)
	replacement.ReplacesPaymentID = &receipt
	replacement.Allocations[0].Amount = 130_003
	replacement.Allocations = append(replacement.Allocations, a.FeeAllocation{FeeInvoiceID: november, Amount: 20_000})
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, replacement, nil, nil)
	if f.invoice(t, november).Balance != 60_003 || f.invoice(t, december).Balance != 0 || f.unallocated(t) != 0 {
		t.Fatal("reserved receipt did not fit in full")
	}
}
