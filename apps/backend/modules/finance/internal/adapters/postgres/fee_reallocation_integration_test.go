//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// unallocated is what the unit holds between a wrong and a right bill.
func (f *feeFixture) unallocated(t *testing.T) int64 {
	t.Helper()
	var n int64
	if e := f.owner.QueryRow(t.Context(), "SELECT coalesce(sum(balance),0) FROM finance.ledger_account WHERE kind=$1", string(ledger.KindFeeUnallocated)).Scan(&n); e != nil {
		t.Fatal(e)
	}
	return n
}

// handedOver takes a cash payment and brings it to the safe the same day.
func (f *feeFixture) handedOver(t *testing.T, invoice value.ID, amount value.Rupiah) a.FeePayment {
	t.Helper()
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(invoice, amount), &p, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, f.checker, "countFeeHandover", h.ID, h.Version, a.FeeHandoverCount{CountedAmount: amount}, &h, nil)
	if h.Status != "settled" {
		t.Fatal(h.Status)
	}
	return p
}

// A payment on the wrong bill is put right after its cash went to the safe, and a treasurer finishes it when the
// teller is away. No cash moves, and the corrected payment can be corrected again.
func TestFeeReallocationAfterHandover(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff, principal: f.checker.Staff}
	id := f.bill(t).InvoiceIDs[0]
	wrong := a.FeeCorrectionCreate{Kind: "payment_reversal", Reason: "wrong_allocation", EvidenceReference: "REF1"}
	in := cashPayment(id, 50_000)
	at := func(step string, held int64, paid value.Rupiah) {
		t.Helper()
		desk, safe := *f.held(t, f.checker, "staff"), *f.held(t, f.checker, "safe")
		if desk > 0 || safe != 50_000 || f.unallocated(t) != held || f.invoice(t, id).PaidAmount != paid {
			t.Fatalf("%s: desk %d, safe %d, held %d, paid %d", step, desk, safe, f.unallocated(t), f.invoice(t, id).PaidAmount)
		}
	}
	waiting := func(want int) {
		t.Helper()
		var page a.FeeCorrectionPage
		who := f.checker
		who.Read = true
		f.call(t, who, "listFeeCorrections", value.ID{}, 0, a.FeeCorrectionQuery{Status: "awaiting_replacement", Limit: 50}, &page, nil)
		if len(page.Items) != want {
			t.Fatalf("%d corrections wait, want %d", len(page.Items), want)
		}
		for _, c := range page.Items {
			var r a.FeeReceipt
			f.call(t, who, "getFeeReceipt", *c.ReplaceReceiptID, 0, a.FeeReceiptQuery{Limit: 1}, &r, nil)
			if !r.AwaitsReplacement || !r.Reversed || r.Amount != 50_000 {
				t.Fatalf("%+v", r)
			}
		}
	}
	p := f.handedOver(t, id, 50_000)
	for range 2 {
		waiting(0)
		wrong.TargetID = p.ID
		f.approve(t, wrong)
		waiting(1)
		at("taken back", 50_000, 0)
		in.ReplacesPaymentID = &p.ID
		in.Amount, in.Allocations[0].Amount = 40_000, 40_000
		f.call(t, f.checker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeConflict)
		in.Amount, in.Allocations[0].Amount = 50_000, 50_000
		f.call(t, f.checker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
		at("recorded again", 0, 50_000)
	}
}

// A teller sees only their own payments, so they cannot finish a colleague's.
func TestFeeReallocationOfAColleague(t *testing.T) {
	f := newFees(t)
	colleague := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
	f.repo.Desk = office{teller: colleague.Staff, principal: f.checker.Staff}
	id := f.bill(t).InvoiceIDs[0]
	var p a.FeePayment
	in := cashPayment(id, 50_000)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "wrong_allocation", EvidenceReference: "REF1"})
	in.ReplacesPaymentID = &p.ID
	f.call(t, colleague, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeForbidden)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, nil)
}

// A record without money can only go while the desk still answers for the amount.
func TestFeeDuplicateAfterHandover(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff, principal: f.checker.Staff}
	p := f.handedOver(t, f.bill(t).InvoiceIDs[0], 50_000)
	var r a.FeeCorrection
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "duplicate_record", EvidenceReference: "REF1"}, &r, nil)
	f.call(t, f.checker, "decideFeeCorrection", r.ID, 1, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, nil, a.FeeCashMoved)
}

// An approved debt from the old books is paid at the desk like any bill, and its reference names one debt however it is typed.
func TestFeeOpeningArrearIsPaid(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	f.allowOpening(true)
	_, b := f.proposeArrears(t, nil, arrear(f.student, "L-1", 300_000))
	f.call(t, f.checker, "decideOpeningArrears", b.ID, 1, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, nil, nil)
	var id value.ID
	if e := f.owner.QueryRow(t.Context(), "SELECT id FROM finance.fee_invoice WHERE kind='opening_arrear'").Scan(&id); e != nil {
		t.Fatal(e)
	}
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 200_000), nil, nil)
	if i := f.invoice(t, id); i.Balance != 100_000 || i.PaidAmount != 200_000 {
		t.Fatalf("%+v", i)
	}
	var again a.FeeOpeningPreview
	f.call(t, f.maker, "previewOpeningArrears", value.ID{}, 0, a.FeeOpeningPreviewCreate{CutoffOn: "2026-11-30", Rows: []a.FeeOpeningArrearRowInput{arrear(f.student, "l-1", 300_000)}}, &again, nil)
	if again.Ready {
		t.Fatal("one debt was accepted twice")
	}
}

// Stopping a relief needs no rule: it stays possible after the foundation signs a newer one.
func TestFeeReliefStopsUnderANewRule(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	var r a.FeeRelief
	yes := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, a.FeeReliefCreate{FeePlanID: f.plan, StudentID: f.student, FromOccurrence: "2027-01", ThroughOccurrence: "2027-06", Reason: "sibling", EvidenceReference: "REF", Terms: a.FeeReliefTerms{Mode: "waiver"}}, &r, nil)
	f.call(t, f.checker, "decideFeeRelief", r.ID, r.Version, yes, &r, nil)
	basis := f.repo.Basis.(feeBasis)
	basis.rule.Revision++
	f.repo.Basis = basis
	f.call(t, f.maker, "proposeFeeReliefRevocation", r.ID, r.Version, a.FeeReliefRevokeCreate{EffectiveFromOccurrence: "2027-02", Reason: "eligibility_ended", EvidenceReference: "REF"}, &r, nil)
	f.call(t, f.checker, "decideFeeReliefRevocation", r.ID, r.Version, yes, &r, nil)
	if r.Status != "partially_revoked" {
		t.Fatal(r.Status)
	}
}

// A transfer keeps its bank credit: whoever records it again needs no statement and cannot bring another one.
func TestFeeReallocationOfATransfer(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: value.NewID(), principal: f.checker.Staff}
	id, bank, ref, yes := f.bill(t).InvoiceIDs[0], value.NewID(), "TRX1", true
	in := cashPayment(id, 50_000)
	in.Channel, in.BankAccountID, in.BankCreditReference, in.EvidenceReference, in.BankCreditChecked = "bank_transfer", &bank, &ref, &ref, &yes
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "billing_error", EvidenceReference: "REF1"})
	in.ReplacesPaymentID = &p.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, a.FeeAllocationInvalid)
	again := cashPayment(id, 50_000)
	again.Channel, again.ReplacesPaymentID = "bank_transfer", &p.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, again, nil, nil)
	var credits int
	if e := f.owner.QueryRow(t.Context(), "SELECT count(DISTINCT bank_credit_id) FROM finance.fee_payment WHERE channel='bank_transfer'").Scan(&credits); e != nil || credits != 1 {
		t.Fatalf("%d bank credits: %v", credits, e)
	}
}

// Cash handed over yesterday is still counted after a later day was closed; it is booked on the open day.
func TestFeeHandoverCountedAfterDayClose(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff, principal: f.checker.Staff}
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(f.bill(t).InvoiceIDs[0], 50_000), nil, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	scope, _ := tenancy.From(f.ctx)
	if _, err := f.owner.Exec(f.ctx, `INSERT INTO finance.ledger_period(unit_id,locked_through,updated_at) VALUES($1,'2026-12-10',now())
 ON CONFLICT (unit_id) DO UPDATE SET locked_through=excluded.locked_through`, scope.Unit); err != nil {
		t.Fatal(err)
	}
	f.call(t, f.checker, "countFeeHandover", h.ID, h.Version, a.FeeHandoverCount{CountedAmount: 50_000}, &h, nil)
	var on string
	if err := f.owner.QueryRow(f.ctx, `SELECT j.posted_on::text FROM finance.ledger_journal j JOIN finance.fee_handover h ON h.journal_id=j.id WHERE h.id=$1`, h.ID).Scan(&on); err != nil {
		t.Fatal(err)
	}
	if safe := *f.held(t, f.checker, "safe"); h.Status != "settled" || safe != 50_000 || on != "2026-12-11" {
		t.Fatalf("%s, safe %d, booked on %s", h.Status, safe, on)
	}
}

// Cash that waits to be counted stays on the desk until the count: taking the payment back would leave a handover nobody
// can finish. Cash taken after the handover may still go back.
func TestFeeReversalDuringHandover(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff, principal: f.checker.Staff}
	id := f.bill(t).InvoiceIDs[0]
	var first, later a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50_000), &first, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 20_000), &later, nil)
	var r a.FeeCorrection
	approve := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: first.ID, Reason: "duplicate_record", EvidenceReference: "REF1"}, &r, nil)
	f.call(t, f.checker, "decideFeeCorrection", r.ID, 1, approve, nil, a.FeeCashMoved)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: later.ID, Reason: "duplicate_record", EvidenceReference: "REF2"})
	f.call(t, f.checker, "countFeeHandover", h.ID, h.Version, a.FeeHandoverCount{CountedAmount: 50_000}, &h, nil)
	if desk, safe := *f.held(t, f.checker, "staff"), *f.held(t, f.checker, "safe"); h.Status != "settled" || desk > 0 || safe != 50_000 {
		t.Fatalf("%s, desk %d, safe %d", h.Status, desk, safe)
	}
}

// A paid bill was too high. The credit may not leave the pupil owing less than the money that waits to be recorded again.
func TestFeeCreditLeavesRoomForHeldMoney(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff, principal: f.checker.Staff}
	id := f.bill(t).InvoiceIDs[0]
	in := cashPayment(id, 150_003)
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, &p, nil)
	f.approve(t, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "billing_error", EvidenceReference: "REF1"})
	over := value.Rupiah(20_000)
	f.call(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: id, Amount: &over, Reason: "billing_error", EvidenceReference: "REF2"}, nil, a.FeeCreditLeavesMoney)
	in.ReplacesPaymentID = &p.ID
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, in, nil, nil)
	if i := f.invoice(t, id); i.Balance != 0 || f.unallocated(t) != 0 {
		t.Fatalf("balance %d, held %d", i.Balance, f.unallocated(t))
	}
}
