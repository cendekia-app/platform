//go:build integration

package postgres_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type testCounter struct{}

func (testCounter) Pocket(_ context.Context, _ pgx.Tx, staff value.ID, stream, channel string, bank *value.ID) (ledger.AccountSpec, error) {
	cash, account := ledger.KindFeeCash, ledger.KindFeeBank
	if stream == "contribution" {
		cash, account = ledger.KindContributionCash, ledger.KindContributionBank
	}
	if bank != nil {
		return ledger.AccountSpec{Kind: account, Holder: ledger.HolderBankAccount, HolderID: *bank}, nil
	}
	return ledger.AccountSpec{Kind: cash, Holder: ledger.HolderStaff, HolderID: staff}, nil
}
func (testCounter) BankDigest(_ context.Context, _ pgx.Tx, bank value.ID, ref string) ([]byte, error) {
	h := hmac.New(sha256.New, bank[:])
	h.Write([]byte(strings.ToUpper(strings.TrimSpace(ref))))
	return h.Sum(nil), nil
}
func (testCounter) NextNumber(ctx context.Context, tx pgx.Tx, _ string, _ value.Date) (string, error) {
	var number string
	e := tx.QueryRow(ctx, "SELECT 'F-'||(count(*)+1)::text FROM fee_receipt").Scan(&number)
	return number, e
}
func (testCounter) OwnOnly(context.Context, pgx.Tx, value.ID) (bool, error) { return true, nil }
func (testCounter) ReceiptHeader(context.Context, pgx.Tx, value.ID, *value.ID) (a.FeeReceipt, error) {
	name := "Murid Uji"
	return a.FeeReceipt{UnitName: "Sekolah Uji", IssuedBy: "Petugas", StudentDisplay: &name}, nil
}
func cashPayment(id value.ID, n value.Rupiah) a.FeePaymentCreate {
	return a.FeePaymentCreate{Amount: n, Channel: "cash", ReceivedOn: "2026-12-10", Allocations: []a.FeeAllocation{{FeeInvoiceID: id, Amount: n}}}
}
func TestFeeTwoDesks(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, c := range []a.FeeCommand{f.maker, f.checker} {
		go func() {
			<-start
			c.Operation = "recordFeePayment"
			c.Permission = "finance.fee_payment.record"
			c.Key = value.NewID().String()
			c.Input = cashPayment(id, 150003)
			_, e := f.repo.ExecuteFee(f.ctx, c)
			done <- e
		}()
	}
	close(start)
	var success, refused int
	for range 2 {
		e := <-done
		switch {
		case e == nil:
			success++
		case errors.Is(e, a.FeeAllocationInvalid):
			refused++
		default:
			t.Errorf("payment: %v", e)
		}
	}
	i := f.invoice(t, id)
	if success != 1 || refused != 1 || i.Balance != 0 || i.PaidAmount != 150003 {
		t.Fatal(success, refused, i.Balance, i.PaidAmount)
	}
}

// One payment over two bills is one journal and one receipt with both lines (0019 AC-009).
func TestFeeOnePaymentOverTwoBills(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	december := f.bill(t).InvoiceIDs[0]
	november := f.novemberBill(t, f.student)
	before := f.books(t)
	in := cashPayment(december, 90_000)
	in.Allocations = []a.FeeAllocation{{FeeInvoiceID: december, Amount: 40_000}, {FeeInvoiceID: november, Amount: 50_000}}
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	if after := f.books(t); after.Journals != before.Journals+1 || after.Receipts != before.Receipts+1 {
		t.Errorf("one payment left %+v after %+v", after, before)
	}
	raw, e := f.repo.ExecuteFee(f.ctx, a.FeeCommand{Operation: "getFeeReceipt", Permission: "finance.fee_receipt.read", Target: p.ReceiptID, Read: true, Staff: f.maker.Staff, Subject: f.maker.Subject})
	var receipt a.FeeReceipt
	if e != nil || json.Unmarshal(raw, &receipt) != nil {
		t.Fatal("receipt", e)
	}
	if receipt.Amount != 90_000 || len(receipt.Lines) != 2 || receipt.Lines[0].Amount+receipt.Lines[1].Amount != 90_000 {
		t.Errorf("the receipt of %d has lines %+v", receipt.Amount, receipt.Lines)
	}
	if d, n := f.invoice(t, december), f.invoice(t, november); d.Balance != 110_003 || n.Balance != 100_003 {
		t.Errorf("left open %d and %d", d.Balance, n.Balance)
	}
}

func TestFeeBankProof(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	in := cashPayment(id, 100)
	bank, ref, evidence, checked := value.NewID(), "BR123", "SLIP1", false
	in.Channel = "bank_transfer"
	in.BankAccountID = &bank
	in.BankCreditReference = &ref
	in.EvidenceReference = &evidence
	in.BankCreditChecked = &checked
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeError("bank-credit-unverified"))
	checked = true
	var payment a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &payment, nil)
	if payment.ReceiptID == (value.ID{}) {
		t.Fatal("missing receipt")
	}
	ref = "br123"
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeError("bank-credit-duplicate"))
	if f.invoice(t, id).Balance != 149903 {
		t.Fatal("duplicate")
	}
}

type blindBasis struct{ feeBasis }

func (blindBasis) MaySeeFeeBalances(context.Context, pgx.Tx, value.ID, value.ID) (bool, error) {
	return false, nil
}
func TestFeeReceiptBlindReplay(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	in := cashPayment(id, 120000)
	c := f.maker
	c.Key = "desk"
	var p a.FeePayment
	f.call(t, c, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	read := a.FeeCommand{Operation: "getFeeReceipt", Permission: "finance.fee_receipt.read", Target: p.ReceiptID, Read: true, Staff: c.Staff, Subject: c.Subject}
	raw, e := f.repo.ExecuteFee(f.ctx, read)
	var receipt a.FeeReceipt
	if e != nil || json.Unmarshal(raw, &receipt) != nil || receipt.Number != "F-1" || receipt.Amount != 120000 || !strings.Contains(string(a.FeePDF(receipt)), "F-1") {
		t.Fatal("numbered receipt", e)
	}
	read.Staff = f.checker.Staff
	if _, e = f.repo.ExecuteFee(f.ctx, read); !errors.Is(e, a.FeeNotFound) {
		t.Fatal("other teller", e)
	}
	read.Staff = c.Staff
	f.repo.Basis = blindBasis{f.repo.Basis.(feeBasis)}
	if _, e = f.repo.ExecuteFee(f.ctx, read); !errors.Is(e, a.FeeForbidden) {
		t.Fatal("blind receipt", e)
	}
	f.call(t, c, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeForbidden)
}
