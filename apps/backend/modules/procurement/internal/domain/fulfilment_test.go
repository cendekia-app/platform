package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func officer() Actor { return Actor{Account: value.NewID(), Staff: value.NewID()} }

func check(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestPurchase(t *testing.T) {
	day, err := value.ParseDate("2026-12-24")
	check(t, err, nil)
	a, b, c := officer(), officer(), officer()
	limit := value.Rupiah(300)
	rules := PurchaseRules{Reference: "SK-1", CompareAbove: &limit, FoundationAbove: &limit}
	req := PurchaseRequest{Reason: "Kelas", Budget: "A", Lines: []PurchaseLine{{"Kertas", 2, 100}, {"Spidol", 1, 100}}}
	_, err = Submit(req, nil, a, day)
	check(t, err, ErrPolicy)
	p, err := Submit(req, &rules, a, day)
	check(t, err, nil)
	if p.NeedsComparison || p.NeedsFoundation || p.Total != 300 {
		t.Fatal("threshold reached, not crossed")
	}
	req.Lines[0].Quantity++
	p, err = Submit(req, &rules, a, day)
	check(t, err, nil)
	if !p.NeedsComparison || !p.NeedsFoundation || p.Total != 400 {
		t.Fatal("checks missing")
	}
	yes := PurchaseDecision{Approve: true}
	for _, by := range []Actor{a, {a.Account, b.Staff}, {b.Account, a.Staff}} {
		check(t, p.Decide(by, yes), ErrOwn)
	}
	check(t, p.Decide(b, PurchaseDecision{}), ErrInvalid)
	check(t, p.Decide(b, yes), nil)
	order := PurchaseOrder{Reference: "P-1", Reason: "Garansi", Quotes: []PurchaseQuote{{"ATK", 350}}}
	check(t, p.Award(order), ErrState)
	d := FoundationDecision{true, "Y-1"}
	check(t, p.RecordFoundation(a, d), ErrOwn)
	check(t, p.RecordFoundation(b, d), ErrOwn)
	check(t, p.RecordFoundation(c, d), nil)
	check(t, p.Award(order), ErrQuotes)
	order.Quotes = append(order.Quotes, PurchaseQuote{" atk ", 300})
	check(t, p.Award(order), ErrQuotes)
	order.Quotes[1].Supplier = "ABC"
	order.Quotes[0].Amount = 401
	check(t, p.Award(order), ErrTotal)
	order.Quotes[0].Amount = 350
	check(t, p.Award(order), nil)
	invoice := PurchaseInvoice{"I-1", 350}
	first := PurchaseDelivery{1, 1, 1, 1, "BA-1"}
	check(t, p.Receive(first), nil)
	check(t, p.Receive(PurchaseDelivery{1, 1, 0, 0, "BA-1"}), ErrEvidence)
	check(t, p.Receive(PurchaseDelivery{2, 1, 0, 0, "BA-1"}), nil)
	check(t, p.Bill(invoice), ErrState)
	check(t, p.Receive(PurchaseDelivery{1, 3, 0, 0, "BA-2"}), ErrDelivery)
	check(t, p.Receive(PurchaseDelivery{1, 2, 0, 0, "BA-2"}), nil)
	check(t, p.Bill(PurchaseInvoice{"I-1", 400}), ErrTotal)
	check(t, p.Bill(invoice), nil)
	check(t, p.Pay(PurchasePayment{"R-1", day.AddDays(1)}, day), ErrInvalid)
	check(t, p.Pay(PurchasePayment{"R-1", day}, day), nil)
	check(t, p.Correct(c, PurchaseCorrection{"Nomor salah"}), nil)
	check(t, p.Review(c, yes), ErrOwn)
	check(t, p.Review(b, PurchaseDecision{Reason: "Periksa ulang"}), nil)
	if p.Payment == nil || p.State != "paid" {
		t.Fatal("decline lost receipt")
	}
	check(t, p.Correct(c, PurchaseCorrection{"Nomor salah"}), nil)
	check(t, p.Review(b, yes), nil)
	if p.Payment != nil || p.State != "invoiced" || p.Corrections[1].Payment.Reference != "R-1" {
		t.Fatal("missing reversal")
	}
	tomorrow := day.AddDays(1)
	check(t, p.Pay(PurchasePayment{" r-1 ", tomorrow}, tomorrow), nil)
	if p.ReceiptClaim() != "" {
		t.Fatal("date correction should reuse the reserved number")
	}
	check(t, p.Correct(c, PurchaseCorrection{"Tanggal salah"}), nil)
	check(t, p.Review(b, yes), nil)
	for _, tc := range []struct {
		payment PurchasePayment
		want    string
	}{
		{PurchasePayment{"R-1", day}, "R-1"},
		{PurchasePayment{"R-1", tomorrow}, "R-1"},
		{PurchasePayment{"R-1", tomorrow.AddDays(1)}, ""},
		{PurchasePayment{" r-2 ", day}, "R-2"},
	} {
		candidate := p
		check(t, candidate.Pay(tc.payment, tomorrow.AddDays(1)), nil)
		if got := candidate.ReceiptClaim(); got != tc.want {
			t.Errorf("receipt claim %q, want %q", got, tc.want)
		}
	}
}
