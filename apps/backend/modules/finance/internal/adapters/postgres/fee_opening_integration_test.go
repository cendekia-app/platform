//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeFixture) allowOpening(allowed bool) {
	basis := f.repo.Basis.(feeBasis)
	basis.rule.OpeningApproved = allowed
	f.repo.Basis = basis
}

func arrear(student value.ID, reference string, amount value.Rupiah) a.FeeOpeningArrearRowInput {
	return a.FeeOpeningArrearRowInput{StudentID: student, SchoolYearID: value.NewID(), UnderlyingKind: "spp", Label: "SPP November 2026", LegacyReference: reference, OriginalDueOn: "2026-11-10", Amount: amount}
}

func (f *feeFixture) proposeArrears(t *testing.T, want error, rows ...a.FeeOpeningArrearRowInput) (a.FeeOpeningPreview, a.FeeOpeningBatch) {
	t.Helper()
	var p a.FeeOpeningPreview
	f.call(t, f.maker, "previewOpeningArrears", value.ID{}, 0, a.FeeOpeningPreviewCreate{CutoffOn: "2026-11-30", Rows: rows}, &p, nil)
	var b a.FeeOpeningBatch
	in := a.FeeOpeningBatchCreate{CutoffOn: "2026-11-30", EvidenceReference: "BUKU-LAMA", PreviewID: p.PreviewID, PreviewDigest: p.PreviewDigest, Rows: rows}
	if want == nil {
		changed := in
		changed.Rows = append([]a.FeeOpeningArrearRowInput{}, rows...)
		changed.Rows[0].Amount++
		f.call(t, f.maker, "proposeOpeningArrears", value.ID{}, 0, changed, nil, stale)
	}
	f.call(t, f.maker, "proposeOpeningArrears", value.ID{}, 0, in, &b, want)
	return p, b
}

func TestFeeOpeningArrears(t *testing.T) {
	f := newFees(t)
	rows := []a.FeeOpeningArrearRowInput{arrear(f.student, "L-1", 300_000), arrear(f.student, "L-2", 150_000), arrear(value.NewID(), "L-1", 50_000)}
	preview := a.FeeOpeningPreviewCreate{CutoffOn: "2026-11-30", Rows: rows}
	f.call(t, f.maker, "previewOpeningArrears", value.ID{}, 0, preview, nil, a.FeeCustodyUnavailable)
	f.allowOpening(true)
	preview.CutoffOn = "2026-12-31"
	f.call(t, f.maker, "previewOpeningArrears", value.ID{}, 0, preview, nil, a.FeeInvalid)

	p, b := f.proposeArrears(t, nil, rows...)
	if !p.Ready || p.TotalAmount != 500_000 || b.Status != "proposed" || b.RowCount != 3 || b.TotalAmount != 500_000 || b.PostedOn != nil {
		t.Fatalf("proposal: %+v", b)
	}
	approve := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	f.call(t, f.maker, "decideOpeningArrears", b.ID, 1, approve, nil, a.FeeMaker)
	colleague := f.checker
	colleague.Staff = f.maker.Staff
	f.call(t, colleague, "decideOpeningArrears", b.ID, 1, approve, nil, a.FeeMaker)
	f.call(t, f.checker, "decideOpeningArrears", b.ID, 2, approve, nil, a.FeeVersion)
	f.allowOpening(false)
	f.call(t, f.checker, "decideOpeningArrears", b.ID, 1, approve, nil, a.FeeCustodyUnavailable)
	f.allowOpening(true)
	c := f.checker
	c.Key = "approve"
	f.call(t, c, "decideOpeningArrears", b.ID, 1, approve, &b, nil)
	f.call(t, c, "decideOpeningArrears", b.ID, 1, approve, &b, nil)
	if b.Status != "approved" || b.PostedOn == nil || b.Version != 2 {
		t.Fatalf("decision: %+v", b)
	}
	f.call(t, f.checker, "decideOpeningArrears", b.ID, 2, approve, nil, a.FeeConflict)

	// The debt sits against the opening balance; this year's fee income stays untouched.
	var receivable, opening, income, bills, balance int64
	if e := f.owner.QueryRow(t.Context(), `SELECT coalesce(sum(p.amount) FILTER (WHERE a.kind='student_fee_receivable'),0),coalesce(sum(p.amount) FILTER (WHERE a.kind='opening_balance'),0),coalesce(sum(p.amount) FILTER (WHERE a.kind='fee_income'),0),
 (SELECT count(*) FROM finance.fee_invoice WHERE kind='opening_arrear' AND due_on='2026-11-10'),(SELECT sum(balance) FROM finance.fee_invoice_balance) FROM finance.ledger_posting p JOIN finance.ledger_account a ON a.id=p.account_id`).Scan(&receivable, &opening, &income, &bills, &balance); e != nil {
		t.Fatal(e)
	}
	if receivable != 500_000 || opening != -500_000 || income != 0 || bills != 3 || balance != 500_000 {
		t.Fatalf("receivable %d, opening %d, income %d, %d bills owing %d", receivable, opening, income, bills, balance)
	}
	var page a.FeeOpeningBatchPage
	f.call(t, f.maker, "listOpeningArrearBatches", value.ID{}, 0, a.FeeOpeningBatchQuery{Limit: 50, Status: "approved"}, &page, nil)
	if len(page.Items) != 1 || page.Items[0].ID != b.ID || len(page.Items[0].Rows) != 3 || page.Items[0].Rows[0].Amount != 300_000 || page.Items[0].Rows[0].LegacyReference != "L-1" {
		t.Fatalf("list: %+v", page)
	}
}

func TestFeeOpeningArrearRefusals(t *testing.T) {
	f := newFees(t)
	f.allowOpening(true)
	twice := arrear(f.student, "L-1", 300_000)
	f.proposeArrears(t, a.FeeError("opening-arrear-duplicate"), twice, twice)
	late := arrear(f.student, "L-9", 300_000)
	late.OriginalDueOn = "2026-12-05"
	f.proposeArrears(t, a.FeeInvalid, late)
	other := arrear(f.student, "L-8", 300_000)
	other.UnderlyingKind = "admission"
	f.call(t, f.maker, "previewOpeningArrears", value.ID{}, 0, a.FeeOpeningPreviewCreate{CutoffOn: "2026-11-30", Rows: []a.FeeOpeningArrearRowInput{other}}, nil, a.FeeUnauthorised)

	// Two batches may wait with the same old reference, but only one can be approved. A rejected batch posts nothing.
	_, first := f.proposeArrears(t, nil, twice)
	_, second := f.proposeArrears(t, nil, twice)
	_, third := f.proposeArrears(t, nil, arrear(f.student, "L-3", 1_000))
	approve := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	f.call(t, f.checker, "decideOpeningArrears", first.ID, 1, approve, nil, nil)
	f.call(t, f.checker, "decideOpeningArrears", second.ID, 1, approve, nil, a.FeeError("opening-arrear-duplicate"))
	f.call(t, f.checker, "decideOpeningArrears", third.ID, 1, a.FeeDecision{Decision: "reject", DecisionReason: "evidence_insufficient"}, &third, nil)
	if bills, _, receivable := f.billed(t); third.Status != "rejected" || bills != 1 || receivable != 300_000 {
		t.Fatalf("%s: %d bills, %d receivable", third.Status, bills, receivable)
	}
}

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
	f.allowOpening(false)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 200_000), nil, a.FeeCustodyUnavailable)
	f.allowOpening(true)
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
