//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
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
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeePaymentHeld)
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

func (f *feeFixture) novemberBill(t *testing.T, pupil value.ID) value.ID {
	t.Helper()
	due := "2026-12-15"
	in := a.FeeBillSelection{FeePlanID: f.plan, ScopeMode: "students", StudentIDs: []value.ID{pupil}, Occurrence: "2026-11", DueOn: &due}
	var p a.FeeBillPreview
	f.call(t, f.maker, "previewFeeBillRun", value.ID{}, 0, in, &p, nil)
	var r a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, a.FeeBillIssue{FeePlanID: f.plan, PreviewID: p.PreviewID, PreviewDigest: p.PreviewDigest, Occurrence: in.Occurrence}, &r, nil)
	if len(r.InvoiceIDs) != 1 {
		t.Fatalf("issued %d bills, want one", len(r.InvoiceIDs))
	}
	return r.InvoiceIDs[0]
}

// The December credit leaves Rp20,000 of the reversed payment to put on November's bill.
func (f *feeFixture) splitCorrection(t *testing.T) (december, november, payment value.ID) {
	t.Helper()
	f.repo.Desk = testCounter{}
	december = f.bill(t).InvoiceIDs[0]
	november = f.novemberBill(t, f.student)
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(december, 150_003), &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "billing_error", EvidenceReference: "REF1"})
	credit := value.Rupiah(20_000)
	f.approve(t, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: december, Amount: &credit, Reason: "billing_error", EvidenceReference: "REF2"})
	return december, november, p.ID
}

func TestFeePaymentLeavesRoomForHeldMoney(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	december, november, payment := f.splitCorrection(t)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(november, 150_003), nil, a.FeeCreditLeavesMoney)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(november, 130_003), nil, nil)
	replacement := cashPayment(december, 150_003)
	replacement.ReplacesPaymentID = &payment
	replacement.Allocations[0].Amount = 130_003
	replacement.Allocations = append(replacement.Allocations, a.FeeAllocation{FeeInvoiceID: november, Amount: 20_000})
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, replacement, nil, nil)
	if d, n := f.invoice(t, december), f.invoice(t, november); d.Balance != 0 || n.Balance != 0 {
		t.Fatalf("balances after replacement = %d and %d, want both zero", d.Balance, n.Balance)
	}
}

func TestFeeTwoDesksLeaveRoomForHeldMoney(t *testing.T) {
	f := newFees(t)
	_, november, _ := f.splitCorrection(t)
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, c := range []a.FeeCommand{f.maker, f.checker} {
		go func() {
			c.Operation, c.Permission = "recordFeePayment", "finance.fee_payment.record"
			c.Key, c.Input = value.NewID().String(), cashPayment(november, 70_000)
			<-start
			_, err := f.repo.ExecuteFee(f.ctx, c)
			done <- err
		}()
	}
	close(start)
	first, second := <-done, <-done
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, a.FeeCreditLeavesMoney) || f.invoice(t, november).Balance != 80_003 {
		t.Fatalf("payments returned %v and %v, want one success and one held-money refusal", first, second)
	}
}

func TestFeeSessionAndReplacementKeepAnotherReceiptReserved(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	_, november, _ := f.splitCorrection(t)
	sibling := value.NewID()
	other := f.novemberBill(t, sibling)
	in := a.FeePaymentSessionCreate{Channel: "cash", ReceivedOn: "2026-12-10", TotalAmount: 150_000, Pupils: []a.FeePaymentSessionPupil{
		{StudentID: sibling, Amount: 10_000, Allocations: cashPayment(other, 10_000).Allocations},
		{StudentID: f.student, Amount: 140_000, Allocations: cashPayment(november, 140_000).Allocations},
	}}
	f.call(t, f.maker, "recordFeePaymentSession", value.ID{}, 0, in, nil, a.FeeCreditLeavesMoney)
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(other, 140_000), &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "wrong_allocation", EvidenceReference: "REF3"})
	replacement := cashPayment(november, 140_000)
	replacement.ReplacesPaymentID = &p.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, replacement, nil, a.FeeCreditLeavesMoney)
	if got := f.invoice(t, other).Balance; got != 150_003 {
		t.Fatalf("sibling balance = %d, want 150003", got)
	}
}

// A reversal of a closed day is posted on the open one, and no report of an earlier day changes (0019 AC-014 and AC-016).
func TestFeeReversalAfterTheDayClosed(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50_000), &p, nil)
	scope, _ := tenancy.From(f.ctx)
	if _, e := f.owner.Exec(t.Context(), `INSERT INTO finance.ledger_period(unit_id,locked_through) VALUES($1,'2026-12-10') ON CONFLICT(unit_id) DO UPDATE SET locked_through=EXCLUDED.locked_through`, scope.Unit); e != nil {
		t.Fatal(e)
	}
	later := f.on(14)
	later.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "wrong_allocation", EvidenceReference: "REF1"})
	var posted string
	var number string
	if e := f.owner.QueryRow(t.Context(), `SELECT x.posted_on::text,(SELECT number FROM finance.fee_receipt WHERE id=$1) FROM finance.fee_adjustment x`, p.ReceiptID).Scan(&posted, &number); e != nil || posted != "2026-12-14" || number != "F-1" {
		t.Errorf("reversed on %s, the old receipt is %s: %v", posted, number, e)
	}
	aging := func(on string) (out a.FeeAging) {
		t.Helper()
		c := later.maker
		c.Read = true
		later.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{AsOf: on}, &out, nil)
		return out
	}
	if before, after := aging("2026-12-10"), aging("2026-12-14"); before.Total != 100_003 || after.Total != 150_003 {
		t.Errorf("open on the day itself %d and after the reversal %d", before.Total, after.Total)
	}
}

// Taking back a gift touches the books of gifts only (0019 AC-014).
func TestFeeGiftReversalLeavesTheBillsAlone(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	basis := f.repo.Basis.(feeBasis)
	basis.rule.AcceptVoluntary = true
	f.repo.Basis = basis
	id := f.bill(t).InvoiceIDs[0]
	var gift a.FeeReceipt
	f.call(t, f.maker, "recordFeeContribution", value.ID{}, 0, a.FeeContributionCreate{Channel: "cash", Amount: 20_000, ReceivedOn: "2026-12-10"}, &gift, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "contribution_reversal", TargetID: *gift.ContributionID, Reason: "duplicate_record", EvidenceReference: "REF1"})
	if i := f.invoice(t, id); i.Balance != 150_003 || i.CreditAmount != 0 {
		t.Errorf("the bill has %d open and %d credited", i.Balance, i.CreditAmount)
	}
	var gifts, others int64
	if e := f.owner.QueryRow(t.Context(), `SELECT coalesce(sum(abs(balance)) FILTER (WHERE kind LIKE 'contribution%'),0),coalesce(sum(abs(balance)) FILTER (WHERE kind NOT LIKE 'contribution%' AND kind NOT IN ('student_fee_receivable','fee_income')),0) FROM finance.ledger_account`).Scan(&gifts, &others); e != nil || gifts != 0 || others != 0 {
		t.Errorf("gifts hold %d and other accounts %d: %v", gifts, others, e)
	}
}

func TestFeeCorrectionRefusals(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50_000), &p, nil)
	undo := a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "wrong_allocation", EvidenceReference: "REF1"}
	bare := undo
	bare.EvidenceReference = ""
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, bare, nil, a.FeeConflict)
	over := value.Rupiah(100_004)
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &over, Reason: "billing_error", EvidenceReference: "REF2"}, nil, a.FeeAllocationInvalid)

	approve, reject := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, a.FeeDecision{Decision: "reject", DecisionReason: "evidence_incomplete"}
	var credit, wrong a.FeeCorrection
	all := value.Rupiah(100_003)
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &all, Reason: "billing_error", EvidenceReference: "REF3"}, &credit, nil)
	// The bill was paid further before the principal decided.
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 10_000), nil, nil)
	before := f.books(t)
	f.call(t, f.checker, "decideFeeCorrection", credit.ID, 1, approve, nil, a.FeeAllocationInvalid)
	f.call(t, f.checker, "decideFeeCorrection", credit.ID, 9, approve, nil, a.FeeVersion)
	if after := f.books(t); after != before {
		t.Errorf("refused decisions left %+v, want %+v", after, before)
	}
	f.call(t, f.checker, "decideFeeCorrection", credit.ID, 1, reject, &credit, nil)
	if after := f.books(t); credit.Status != "rejected" || after.Journals != before.Journals || after.Receipts != before.Receipts {
		t.Errorf("a refusal is %s and left %+v after %+v", credit.Status, after, before)
	}
	f.call(t, f.checker, "decideFeeCorrection", credit.ID, credit.Version, approve, nil, a.FeeConflict)

	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, undo, &wrong, nil)
	f.call(t, f.checker, "decideFeeCorrection", wrong.ID, 1, approve, nil, nil)
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, undo, nil, a.FeeConflict)
}
