//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeFixture) approve(t *testing.T, in a.FeeCorrectionCreate) a.FeeCorrection {
	t.Helper()
	var r a.FeeCorrection
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, in, &r, nil)
	decision := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	same := f.checker
	same.Staff = f.maker.Staff
	f.call(t, same, "decideFeeCorrection", r.ID, 1, decision, nil, a.FeeMaker)
	f.call(t, f.checker, "decideFeeCorrection", r.ID, 1, decision, &r, nil)
	if r.Status != "approved" || r.ReceiptID == nil {
		t.Fatal("missing correction")
	}
	return r
}
func TestFeeCorrectionReplacement(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	in := cashPayment(id, 50000)
	var payment a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &payment, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: payment.ID, Reason: "wrong_allocation", EvidenceReference: "REF1"})
	if f.invoice(t, id).Balance != 150003 {
		t.Fatal("allocation not restored")
	}
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeConflict)
	in.ReplacesPaymentID = &payment.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, nil)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeConflict)
	amount := value.Rupiah(100003)
	f.approve(t, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &amount, Reason: "authorised_relief", EvidenceReference: "REF2"})
	i := f.invoice(t, id)
	if i.Balance != 0 || i.CreditAmount != amount || i.PaidAmount != 50000 {
		t.Fatal("credit balance")
	}
}

// A paid bill was too high. The credit may not leave the pupil owing less than the money that waits to be recorded again.
func TestFeeCreditLeavesRoomForHeldMoney(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	in := cashPayment(id, 150_003)
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "billing_error", EvidenceReference: "REF1"})
	over := value.Rupiah(20_000)
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &over, Reason: "billing_error", EvidenceReference: "REF2"}, nil, a.FeeCreditLeavesMoney)
	in.ReplacesPaymentID = &p.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, nil)
	if i := f.invoice(t, id); i.Balance != 0 {
		t.Fatalf("balance %d", i.Balance)
	}
}
