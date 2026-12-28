//go:build integration

package postgres_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func onlineFixture(t *testing.T) (*feeFixture, a.ProviderCredit, value.ID) {
	t.Helper()
	f := statementFixture(t)
	bill := f.bill(t).InvoiceIDs[0]
	scope, _ := tenancy.From(f.ctx)
	scope.Guardian, scope.Child, scope.Subject, scope.Write = value.NewID(), f.student, value.NewID().String(), false
	ctx := tenancy.With(t.Context(), scope)
	m := a.Merchant{ID: value.NewID(), Unit: scope.Unit, Foundation: value.NewID(), Bank: f.statementBank(t), Name: "Sekolah Uji", Lifetime: time.Hour}
	in := a.CollectionRequest{InvoiceID: bill, Version: f.invoice(t, bill).Version, Channel: "va"}
	id, err := f.repo.Request(ctx, in, "order")
	if err != nil {
		t.Fatal(err)
	}
	if err = f.repo.Provision(ctx, m, id); err != nil {
		t.Fatal(err)
	}
	return f, a.ProviderCredit{Merchant: m, Order: id, Payment: value.NewID(), Event: value.NewID(), Quoted: 150003, Amount: 170003, Channel: "va", PaidAt: time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)}, bill
}

func TestMerchantBankCannotPayTwice(t *testing.T) {
	f, n, bill := onlineFixture(t)
	in := statementInput(n.Merchant.Bank, "TEST-1203", 150003)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, in, nil, nil)
	l := f.queue(t, "pending")
	if len(l) != 1 || l[0].Status != "gateway" || l[0].Suggested != nil {
		t.Error("offered a gateway credit to the desk")
	}
	check := a.FeeStatementConfirmation{FeeInvoiceID: bill, Reference: in.Lines[0].Reference, Checked: true}
	f.call(t, f.maker, "confirmFeeStatementLine", l[0].ID, f.invoice(t, bill).Version, check, nil, a.FeeError("bank-for-settlement"))
	if f.invoice(t, bill).Balance != 150003 {
		t.Fatal("used the provider transfer")
	}
}

func excessFixture(t *testing.T) (*feeFixture, a.ProviderCredit, value.ID) {
	t.Helper()
	f, n, _ := onlineFixture(t)
	if err := f.repo.Capture(t.Context(), n, true); err != nil {
		t.Fatal(err)
	}
	var id value.ID
	if err := f.owner.QueryRow(f.ctx, "SELECT id FROM finance.gateway_capture WHERE payment_id=$1", n.Payment).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return f, n, id
}

func TestReserveExcess(t *testing.T) {
	f, n, id := excessFixture(t)
	in := a.CollectionRefundCreate{CaptureID: id, Reason: "excess", Amount: 15000}
	const create = "createCollectionRefund"
	const decide = "decideCollectionRefund"
	key := f.maker
	key.Key = "return"
	var hold, again a.CollectionRefund
	f.call(t, key, create, value.ID{}, 0, in, &hold, nil)
	f.call(t, key, create, value.ID{}, 0, in, &again, nil)
	if hold.ID != again.ID || hold.Available != 5000 || hold.Status != "pending" || hold.Version != 1 || hold.CanDecide {
		t.Fatal("lost hold")
	}
	in.Amount++
	f.call(t, key, create, value.ID{}, 0, in, nil, a.FeeError("idempotency-conflict"))
	f.call(t, f.maker, create, value.ID{}, 0, in, nil, a.FeeError("refund-unavailable"))
	approve := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	for _, maker := range []a.FeeCommand{f.maker, {Staff: f.maker.Staff, Subject: f.checker.Subject}, {Subject: f.maker.Subject, Staff: f.checker.Staff}} {
		f.call(t, maker, decide, hold.ID, 1, approve, nil, a.FeeError("refund-maker"))
	}
	f.call(t, f.checker, decide, hold.ID, 2, approve, nil, a.FeeVersion)
	f.call(t, f.checker, decide, value.NewID(), 1, approve, nil, a.FeeNotFound)
	reject := a.FeeDecision{Decision: "reject", DecisionReason: "duplicate"}
	f.call(t, f.checker, decide, hold.ID, 1, reject, &again, nil)
	if again.Available != 20000 || again.Status != "rejected" {
		t.Fatal("rejection did not release funds")
	}
	f.call(t, f.checker, decide, hold.ID, 1, approve, nil, a.FeeVersion)
	f.call(t, f.maker, create, value.ID{}, 0, in, &hold, nil)
	f.call(t, f.checker, decide, hold.ID, 1, approve, &again, nil)
	reader := f.checker
	reader.Read = true
	var pending a.CollectionRefundPage
	f.call(t, reader, "listCollectionRefunds", value.ID{}, 0, a.CollectionRefundQuery{GatewayHistoryQuery: a.GatewayHistoryQuery{Limit: 1}, Pending: true}, &pending, nil)
	if len(pending.Items) != 0 {
		t.Fatal("decided requests still in approval queue")
	}
	if again.Available != 4999 || again.Status != "approved" || again.Version != 2 {
		t.Fatal("approval released money")
	}
	n.Amount++
	if err := f.repo.Capture(t.Context(), n, true); err != nil {
		t.Fatal(err)
	}
	in.Amount = 1
	f.call(t, f.maker, create, value.ID{}, 0, in, nil, a.FeeError("refund-unavailable"))
}

func TestConcurrentRefunds(t *testing.T) {
	f, _, id := excessFixture(t)
	c := f.maker
	c.Operation, c.Permission = "createCollectionRefund", "finance.collection_refund.create"
	c.Input = a.CollectionRefundCreate{CaptureID: id, Amount: 10001, Reason: "excess"}
	done := make(chan error, 2)
	for range 2 {
		go func(c a.FeeCommand) {
			c.Key = value.NewID().String()
			_, err := f.repo.ExecuteFee(f.ctx, c)
			done <- err
		}(c)
	}
	x, y := <-done, <-done
	if x == nil {
		x, y = y, x
	}
	if !errors.Is(x, a.FeeError("refund-unavailable")) || y != nil {
		t.Fatal(x, y)
	}
	c = f.checker
	c.Read = true
	c.Operation, c.Permission, c.Input = "listCollectionRefunds", "finance.collection_refund.read", a.CollectionRefundQuery{GatewayHistoryQuery: a.GatewayHistoryQuery{Limit: 10}, Pending: true}
	var page a.CollectionRefundPage
	raw, err := f.repo.ExecuteFee(f.ctx, c)
	if err != nil || json.Unmarshal(raw, &page) != nil || len(page.Items) != 1 || !page.Items[0].CanDecide || page.Items[0].Available != 9999 {
		t.Fatal("review", err)
	}
}

func TestEducationQRISSettlement(t *testing.T) {
	f := statementFixture(t)
	id := f.bill(t).InvoiceIDs[0]
	bank := f.statementBank(t)
	adjustment := value.Rupiah(3)
	f.approve(t, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &adjustment, Reason: "billing_error", EvidenceReference: "FIX3"})
	scope, _ := tenancy.From(f.ctx)
	scope.Guardian, scope.Child, scope.Subject, scope.Write = value.NewID(), f.student, value.NewID().String(), false
	ctx := tenancy.With(t.Context(), scope)
	m := a.Merchant{ID: value.NewID(), Unit: scope.Unit, Foundation: value.NewID(), Bank: bank, Name: "Sekolah Uji", Lifetime: time.Hour}
	in := a.CollectionRequest{InvoiceID: id, Version: f.invoice(t, id).Version, Channel: "qris"}
	order, err := f.repo.Request(ctx, in, "education")
	if err != nil {
		t.Fatal(err)
	}
	if err = f.repo.Provision(ctx, m, order); err != nil {
		t.Fatal(err)
	}
	n := a.ProviderCredit{Merchant: m, Order: order, Payment: value.NewID(), Event: value.NewID(), Quoted: 150_000, Amount: 150_000, Channel: "qris", PaidAt: time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)}
	if err = f.repo.Capture(t.Context(), n, true); err != nil {
		t.Fatal(err)
	}
	report := providerEvidence(n)
	batch := &report.Batches[0]
	batch.Payments[0].Cost = 900
	batch.Net = 149_100
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(m.Bank, batch.Reference, batch.Net), nil, nil)
	if f.retryReport(t, report, "education").Exceptions != 0 || len(f.queue(t, "claimed")) != 1 || f.invoice(t, id).Balance != 0 {
		t.Fatal("expected full invoice paid, one matched bank credit")
	}
	for kind, want := range map[string]int64{"fee_clearing": 0, "fee_gateway_expense": 900, "fee_bank": 149_100} {
		var got int64
		if err = f.owner.QueryRow(f.ctx, "SELECT balance FROM finance.ledger_account WHERE kind=$1", kind).Scan(&got); err != nil || got != want {
			t.Fatalf("%s balance %d want %d: %v", kind, got, want, err)
		}
	}
}
