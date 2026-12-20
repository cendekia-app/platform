//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestPurposePayment(t *testing.T) {
	x := cashSetup(t)
	safe := credit(t, x)
	p := purpose(t, x)
	s := debitStore(x)
	g := &guardianDesk{guardian: value.NewID(), person: value.NewID()}
	s.People = g
	d := request(t, x, s, p.ID, 5000)
	if _, _, err := s.Decide(x.ctx, x.holder, domain.DeskDecision{ID: d.ID, Guardian: g.guardian, Kind: "deduction", Key: "decision", Approve: true, Version: 1}, ""); err != nil {
		t.Fatal(err)
	}
	create := domain.PaymentCommand{Action: "create", Body: domain.CreatePurposePaymentRequest{PurposeID: p.ID, PaidFromAccountID: safe, Amount: 6000, Recipient: "Toko Buku", Reference: "INV-1"}, Key: "invoice"}
	payment, _, err := s.Payment(x.ctx, x.counter, create)
	if err != nil {
		t.Fatal(err)
	}
	decision := domain.PaymentCommand{Action: "approve", ID: payment.ID, Version: 1, Key: "pay"}
	if _, _, err = s.Payment(x.ctx, x.counter, decision); !errors.Is(err, domain.Refusal("same-person-refused")) {
		t.Fatal(err)
	}
	if _, _, err = s.Payment(x.ctx, x.holder, decision); !errors.Is(err, domain.Refusal("exceeds-payable")) {
		t.Fatal(err)
	}
	reject := domain.PaymentCommand{Action: "reject", ID: payment.ID, Version: 1, Reason: "Jumlah melebihi tagihan"}
	if payment, _, err = s.Payment(x.ctx, x.holder, reject); err != nil || payment.Status != "rejected" {
		t.Fatal(payment, err)
	}
	create.Body.Amount = 5000
	scope, _ := tenancy.From(x.ctx)
	bank := value.NewID()
	if _, err = x.owner.Exec(x.ctx, `INSERT INTO finance.ledger_account(id,unit_id,kind,holder_kind,holder_id,normal_side) VALUES ($1,$2,'bank','bank_account',$3,'debit')`, bank, scope.Unit, value.NewID()); err != nil {
		t.Fatal(err)
	}
	create.Body.PaidFromAccountID = bank
	create.Key = "bank"
	payment, _, err = s.Payment(x.ctx, x.counter, create)
	if err != nil {
		t.Fatal(err)
	}
	decision.ID = payment.ID
	if _, _, err = s.Payment(x.ctx, x.holder, decision); !errors.Is(err, domain.Refusal("insufficient-cash")) {
		t.Fatal(err)
	}
	create.Body.PaidFromAccountID = safe
	create.Key = "invoice2"
	payment, _, err = s.Payment(x.ctx, x.counter, create)
	if err != nil {
		t.Fatal(err)
	}
	decision.ID = payment.ID
	payment, _, err = s.Payment(x.ctx, x.holder, decision)
	if err != nil || payment.Status != "paid" || payment.PostingDate == nil {
		t.Fatal(payment, err)
	}
	page, err := s.Payments(x.ctx, "paid", p.ID.String(), 10, "")
	if err != nil || len(page.Items) != 1 {
		t.Fatal(page, err)
	}
	purposes, err := s.Purposes(x.ctx, x.counter, nil, 10, "")
	if err != nil || *purposes.Items[0].PayableBalance != 0 {
		t.Fatal(purposes, err)
	}
	assertCashIsolation(t, x, "purpose_payment")
}
