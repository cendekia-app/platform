//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const feeAuditDown = a.FeeError("audit-unavailable")

// closedTrail refuses the entry of a write.
func closedTrail() feeAudit { return feeAudit{cashAudit{err: errors.New("audit is down")}} }

// unreadTrail refuses the entry of a read.
type unreadTrail struct{ feeAudit }

func (unreadTrail) RecordRead(context.Context, audit.Read) error { return errors.New("audit is down") }

// feeBooks counts everything that a fee command may leave behind.
type feeBooks struct{ Invoices, Journals, Receipts, Commands, Adjustments, Events int }

func (f *feeFixture) books(t *testing.T) (out feeBooks) {
	t.Helper()
	if e := f.owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM finance.fee_invoice),(SELECT count(*) FROM finance.ledger_journal),(SELECT count(*) FROM finance.fee_receipt),
 (SELECT count(*) FROM finance.fee_command),(SELECT count(*) FROM finance.fee_adjustment),(SELECT count(*) FROM finance.outbox)`).Scan(&out.Invoices, &out.Journals, &out.Receipts, &out.Commands, &out.Adjustments, &out.Events); e != nil {
		t.Fatal(e)
	}
	return out
}

// failsThenWorks runs a command while the audit log is down and once more, under the same key, when it is back (0019 AC-021).
func (f *feeFixture) failsThenWorks(t *testing.T, c a.FeeCommand, op string, id value.ID, version int32, in, out any) {
	t.Helper()
	c.Key = value.NewID().String()
	before := f.books(t)
	f.repo.Audit = closedTrail()
	f.call(t, c, op, id, version, in, nil, feeAuditDown)
	f.repo.Audit = feeAudit{}
	if after := f.books(t); after != before {
		t.Errorf("a failed %s left %+v, want %+v", op, after, before)
	}
	f.call(t, c, op, id, version, in, out, nil)
}

func TestFeeCommandsLeaveNothingWhenTheAuditFails(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	basis := f.repo.Basis.(feeBasis)
	basis.rule.AcceptVoluntary = true
	f.repo.Basis = basis
	f.publish(t)
	_, issue := f.previewRun(t, []value.ID{f.student})
	var run a.FeeBillRun
	f.failsThenWorks(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run)
	var p a.FeePayment
	f.failsThenWorks(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(run.InvoiceIDs[0], 50_000), &p)
	var gift a.FeeReceipt
	f.failsThenWorks(t, f.maker, "recordFeeContribution", value.ID{}, 0, a.FeeContributionCreate{Channel: "cash", Amount: 20_000, ReceivedOn: "2026-12-10"}, &gift)
	if gift.Number != "F-2" {
		t.Errorf("the second receipt is %s, so a refused one took a number", gift.Number)
	}
	var wrong a.FeeCorrection
	f.failsThenWorks(t, f.maker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{Kind: "payment_reversal", TargetID: p.ID, Reason: "wrong_allocation", EvidenceReference: "REF1"}, &wrong)
	f.failsThenWorks(t, f.checker, "decideFeeCorrection", wrong.ID, 1, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, nil)
	if i := f.invoice(t, run.InvoiceIDs[0]); i.Balance != 150_003 {
		t.Errorf("the reversed payment leaves %d open", i.Balance)
	}
}

// fickleRoster stops answering after a number of pupils.
type fickleRoster struct {
	feeBasis
	left *int
}

func (b fickleRoster) Child(ctx context.Context, tx pgx.Tx, id, year value.ID, on value.Date) (pgfees.FeePupil, error) {
	if *b.left--; *b.left < 0 {
		return pgfees.FeePupil{}, a.FeeDependency
	}
	return b.feeBasis.Child(ctx, tx, id, year, on)
}

func TestFeeBillRunStopsWholeWhenTheRosterFails(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.publish(t)
	_, issue := f.previewRun(t, pupilsOf(3))
	steady, before, left := f.repo.Basis.(feeBasis), f.books(t), 2
	f.repo.Basis = fickleRoster{steady, &left}
	c := f.maker
	c.Key = "bills"
	f.call(t, c, "issueFeeBillRun", value.ID{}, 0, issue, nil, a.FeeDependency)
	if after := f.books(t); after != before {
		t.Errorf("half a run left %+v, want %+v", after, before)
	}
	f.repo.Basis = steady
	f.call(t, c, "issueFeeBillRun", value.ID{}, 0, issue, nil, nil)
	if bills, pupils, posted := f.billed(t); bills != 3 || pupils != 3 || posted != 3*150_003 {
		t.Errorf("%d bills for %d pupils, posted %d", bills, pupils, posted)
	}
	// The same key asks for something else.
	issue.Occurrence = "2026-11"
	f.call(t, c, "issueFeeBillRun", value.ID{}, 0, issue, nil, a.FeeError("idempotency-conflict"))
}

// together sends every command at the same moment and counts the ones that worked.
func (f *feeFixture) together(t *testing.T, refusal error, commands ...a.FeeCommand) (worked int) {
	t.Helper()
	start, done := make(chan struct{}), make(chan error, len(commands))
	for _, c := range commands {
		c.Key = value.NewID().String()
		go func() {
			<-start
			_, e := f.repo.ExecuteFee(f.ctx, c)
			done <- e
		}()
	}
	close(start)
	for range commands {
		if e := <-done; e == nil {
			worked++
		} else if !errors.Is(e, refusal) {
			t.Errorf("refused with %v, want %v", e, refusal)
		}
	}
	return worked
}

// Two treasurers each checked a run that holds the same pupil (0019 AC-008).
func TestFeeTwoBillRunsAtOnceBillAPupilOnce(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.publish(t)
	runs := make([]a.FeeCommand, 2)
	for i, c := range []a.FeeCommand{f.maker, f.checker} {
		var p a.FeeBillPreview
		in := a.FeeBillSelection{FeePlanID: f.plan, ScopeMode: "students", StudentIDs: []value.ID{f.student, value.NewID()}, Occurrence: "2026-12"}
		f.call(t, c, "previewFeeBillRun", value.ID{}, 0, in, &p, nil)
		c.Operation, c.Permission = "issueFeeBillRun", "finance.fee_bill_run.issue"
		c.Input = a.FeeBillIssue{FeePlanID: f.plan, PreviewID: p.PreviewID, PreviewDigest: p.PreviewDigest, Occurrence: in.Occurrence}
		runs[i] = c
	}
	if n := f.together(t, stale, runs...); n != 1 {
		t.Errorf("%d runs worked, want one", n)
	}
	if bills, pupils, posted := f.billed(t); bills != 2 || pupils != 2 || posted != 2*150_003 {
		t.Errorf("%d bills for %d pupils, posted %d", bills, pupils, posted)
	}
}

// One transfer is recorded as a payment and as a gift at the same moment (0019 AC-012).
func TestFeeBankCreditIsUsedOnce(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	basis := f.repo.Basis.(feeBasis)
	basis.rule.AcceptVoluntary = true
	f.repo.Basis = basis
	id := f.bill(t).InvoiceIDs[0]
	bank, ref, slip, checked := value.NewID(), "BR777", "SLIP7", true
	pay := cashPayment(id, 25_000)
	pay.Channel, pay.BankAccountID, pay.BankCreditReference, pay.EvidenceReference, pay.BankCreditChecked = "bank_transfer", &bank, &ref, &slip, &checked
	desk, gift := f.maker, f.checker
	desk.Operation, desk.Permission, desk.Input = "recordFeePayment", "finance.fee_payment.record", pay
	gift.Operation, gift.Permission = "recordFeeContribution", "finance.fee_contribution.record"
	gift.Input = a.FeeContributionCreate{Channel: "bank_transfer", Amount: 25_000, ReceivedOn: "2026-12-10", BankAccountID: &bank, BankCreditReference: &ref, EvidenceReference: &slip, BankCreditChecked: &checked}
	before := f.books(t)
	if n := f.together(t, a.FeeError("bank-credit-duplicate"), desk, gift); n != 1 {
		t.Errorf("%d records use one transfer", n)
	}
	if after := f.books(t); after.Receipts != before.Receipts+1 || after.Journals != before.Journals+1 {
		t.Errorf("one transfer left %+v after %+v", after, before)
	}
}

// A guardian's receipt holds no evidence, and nothing at all when the read cannot be logged (0019 AC-020).
func TestFeeGuardianReceiptHoldsNoEvidence(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.charge(t, 6_000_000)
	bank, ref, slip, checked := value.NewID(), "BR888", "SLIP8", true
	pay := cashPayment(id, 6_000_000)
	pay.Channel, pay.BankAccountID, pay.BankCreditReference, pay.EvidenceReference, pay.BankCreditChecked = "bank_transfer", &bank, &ref, &slip, &checked
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, pay, &p, nil)
	parent := value.NewID()
	f.repo.Links = verifiedFamily{parent: {f.student: "Murid Uji"}}
	read := a.FeeCommand{Operation: "getGuardianFeeReceipt", Permission: "finance.guardian_fee_receipt.read", Read: true, Subject: parent, Target: p.ReceiptID}
	raw, e := f.repo.ExecuteFee(f.ctx, read)
	var receipt a.FeeReceipt
	if e != nil || json.Unmarshal(raw, &receipt) != nil || receipt.Amount != 6_000_000 || !receipt.StampReviewRequired {
		t.Fatalf("receipt of %d, stamp %v: %v", receipt.Amount, receipt.StampReviewRequired, e)
	}
	for _, secret := range []string{ref, slip, bank.String()} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Errorf("the guardian reads %s", secret)
		}
	}
	var events string
	if e = f.owner.QueryRow(t.Context(), "SELECT coalesce(string_agg(payload::text,' '),'') FROM finance.outbox").Scan(&events); e != nil || strings.Contains(events, ref) || strings.Contains(events, slip) {
		t.Errorf("an event names the evidence: %v", e)
	}
	f.repo.Audit = unreadTrail{}
	for _, op := range []string{"getGuardianFeeReceipt", "listGuardianFeeReceipts", "listGuardianFeeInvoices"} {
		read.Operation = op
		if raw, e = f.repo.ExecuteFee(f.ctx, read); !errors.Is(e, feeAuditDown) || raw != nil {
			t.Errorf("%s answers %d bytes and %v without a log", op, len(raw), e)
		}
	}
}
