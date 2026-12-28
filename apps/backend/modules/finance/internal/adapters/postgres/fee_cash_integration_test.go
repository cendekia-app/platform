//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// office is a counter where one person is the principal and everybody else sees their own cash or, as treasurer, all of it.
type office struct {
	testCounter
	teller, principal value.ID
}

func (o office) OwnOnly(_ context.Context, _ pgx.Tx, staff value.ID) (bool, error) {
	return staff == o.teller, nil
}
func (office) StaffNames(_ context.Context, ids []value.ID) (map[value.ID]string, error) {
	out := map[value.ID]string{}
	for _, id := range ids {
		out[id] = "Petugas Uji"
	}
	return out, nil
}
func (o office) DecidesDifferences(_ context.Context, staff value.ID) (bool, error) {
	return staff == o.principal, nil
}

func (f *feeFixture) held(t *testing.T, who a.FeeCommand, kind string) *value.Rupiah {
	t.Helper()
	var list a.FeeCashList
	who.Read = true
	f.call(t, who, "listFeeCash", value.ID{}, 0, nil, &list, nil)
	for _, p := range list.Items {
		if p.Stream == "fees" && p.Kind == kind {
			return p.Balance
		}
	}
	zero := value.Rupiah(-1)
	return &zero
}

func TestFeeCashReachesTheBank(t *testing.T) {
	f := newFees(t)
	teller, treasurer := f.maker, f.checker
	principal := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
	f.repo.Desk = office{teller: teller.Staff, principal: principal.Staff}
	invoice := f.bill(t).InvoiceIDs[0]
	submit := a.FeeHandoverCreate{Stream: "fees"}
	const reason = "Satu lembar uang tidak ada"

	f.call(t, teller, "submitFeeHandover", value.ID{}, 0, submit, nil, a.FeeCashEmpty)
	f.call(t, teller, "recordFeePayment", value.ID{}, 0, cashPayment(invoice, 100_000), nil, nil)
	var h a.FeeHandover
	f.call(t, teller, "submitFeeHandover", value.ID{}, 0, submit, &h, nil)
	if h.ExpectedAmount == nil || *h.ExpectedAmount != 100_000 || h.HolderName != "Petugas Uji" {
		t.Fatalf("submitted %+v", h)
	}
	f.call(t, teller, "submitFeeHandover", value.ID{}, 0, submit, nil, a.FeeHandoverOpen)
	if f.held(t, treasurer, "staff") != nil {
		t.Fatal("the counter saw the recorded amount")
	}
	f.call(t, teller, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 100_000}, nil, a.FeeMaker)

	// Money taken while the count runs stays with the teller.
	f.call(t, teller, "recordFeePayment", value.ID{}, 0, cashPayment(invoice, 20_000), nil, nil)
	var counted a.FeeHandover
	f.call(t, treasurer, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 95_000}, &counted, nil)
	if counted.Status != "disputed" || counted.ExpectedAmount != nil {
		t.Fatalf("a short count: %+v", counted)
	}
	if got := f.held(t, treasurer, "safe"); *got > 0 {
		t.Fatalf("a difference moved %d", *got)
	}
	f.call(t, treasurer, "resolveFeeHandover", h.ID, 2, a.FeeHandoverResolve{Outcome: "accept_counted", Note: reason}, nil, a.FeeMaker)
	f.call(t, principal, "resolveFeeHandover", h.ID, 2, a.FeeHandoverResolve{Outcome: "accept_counted", Note: reason}, &h, nil)
	if h.Status != "settled_short" || *h.ExpectedAmount != 100_000 || h.ClosedAt == nil {
		t.Fatalf("resolved %+v", h)
	}
	if safe, desk := f.held(t, treasurer, "safe"), f.held(t, teller, "staff"); *safe != 95_000 || *desk != 25_000 {
		t.Fatalf("safe %d desk %d", *safe, *desk)
	}
	if f.held(t, treasurer, "staff") != nil {
		t.Fatal("the next counter saw leftover cash")
	}
	if got := f.held(t, teller, "safe"); *got != -1 {
		t.Fatal("a teller saw the safe")
	}

	bank := value.NewID()
	slip := a.FeeDepositCreate{Stream: "fees", BankAccountID: bank, Amount: 90_000, Reference: "SLIP-1"}
	f.call(t, treasurer, "recordFeeDeposit", value.ID{}, 0, slip, nil, nil)
	slip.Amount = 5_000
	f.call(t, treasurer, "recordFeeDeposit", value.ID{}, 0, slip, nil, a.FeeError("bank-credit-duplicate"))
	slip.Reference, slip.Amount = "SLIP-2", 5_001
	f.call(t, treasurer, "recordFeeDeposit", value.ID{}, 0, slip, nil, a.FeeCustodyUnavailable)
	slip.Reference, slip.Amount = "slip-1", 1
	f.call(t, treasurer, "recordFeeDeposit", value.ID{}, 0, slip, nil, a.FeeError("bank-credit-duplicate"))
	slip.Stream, slip.Amount = "contributions", 1
	f.call(t, treasurer, "recordFeeDeposit", value.ID{}, 0, slip, nil, a.FeeCustodyUnavailable)
	if safe, in := f.held(t, treasurer, "safe"), f.held(t, treasurer, "bank"); *safe != 5_000 || *in != 90_000 {
		t.Fatalf("safe %d bank %d", *safe, *in)
	}
	var page a.FeeDepositPage
	list := treasurer
	list.Read = true
	f.call(t, list, "listFeeDeposits", value.ID{}, 0, a.FeeDepositQuery{Limit: 10}, &page, nil)
	if len(page.Items) != 1 || page.Items[0].Amount != 90_000 {
		t.Fatalf("deposits %+v", page.Items)
	}
}

func TestFeeHandoverCountedTwiceAtOnce(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff}
	invoice := f.bill(t).InvoiceIDs[0]
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(invoice, 50_000), nil, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	done := make(chan error, 2)
	for range 2 {
		go func() {
			c := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID(), Operation: "countFeeHandover", Permission: "finance.fee_handover.count",
				Key: value.NewID().String(), Target: h.ID, Version: 1, Input: a.FeeHandoverCount{CountedAmount: 50_000}}
			_, err := f.repo.ExecuteFee(f.ctx, c)
			done <- err
		}()
	}
	first, second := <-done, <-done
	if (first == nil) == (second == nil) {
		t.Fatalf("both counts answered alike: %v, %v", first, second)
	}
	if safe := f.held(t, f.checker, "safe"); *safe != 50_000 {
		t.Fatalf("safe %d", *safe)
	}
}
