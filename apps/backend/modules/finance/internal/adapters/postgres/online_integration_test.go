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
	m := a.Merchant{ID: value.NewID(), Unit: scope.Unit, Bank: f.statementBank(t), Name: "Sekolah Uji", Lifetime: time.Hour}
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
