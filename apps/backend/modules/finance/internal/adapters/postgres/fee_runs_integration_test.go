//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// perChunk is how many pupils one request bills.
const perChunk = 50

func (f *feeFixture) previewRun(t *testing.T, students []value.ID) (a.FeeBillPreview, a.FeeBillIssue) {
	t.Helper()
	var p a.FeeBillPreview
	in := a.FeeBillSelection{FeePlanID: f.plan, ScopeMode: "students", StudentIDs: students, Occurrence: "2026-12"}
	f.call(t, f.maker, "previewFeeBillRun", value.ID{}, 0, in, &p, nil)
	return p, a.FeeBillIssue{FeePlanID: f.plan, PreviewID: p.PreviewID, PreviewDigest: p.PreviewDigest, Occurrence: in.Occurrence}
}

func pupilsOf(count int) []value.ID {
	out := make([]value.ID, count)
	for i := range out {
		out[i] = value.NewID()
	}
	return out
}

// billed counts the bills, the pupils billed and the receivable posted for them.
func (f *feeFixture) billed(t *testing.T) (bills, students int, receivable int64) {
	t.Helper()
	if e := f.owner.QueryRow(t.Context(), `SELECT count(*),count(DISTINCT student_id),(SELECT coalesce(sum(p.amount),0) FROM finance.ledger_posting p JOIN finance.ledger_account a ON a.id=p.account_id WHERE a.kind='student_fee_receivable') FROM finance.fee_invoice`).Scan(&bills, &students, &receivable); e != nil {
		t.Fatal(e)
	}
	return bills, students, receivable
}

func TestFeeBillRunIssuesAWholeSchoolInChunks(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	students := pupilsOf(985)
	started := time.Now()
	p, issue := f.previewRun(t, students)
	if p.ChunkCount != 20 || p.TotalEligibleCount != 985 || len(p.Rows) != 985 || p.OpenRun != nil {
		t.Fatalf("preview: %d chunks, %d pupils", p.ChunkCount, p.TotalEligibleCount)
	}
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	if run.Status != "paused" || run.IssuedCount != perChunk || run.CompletedChunks != 1 || run.TotalChunks != 20 {
		t.Fatalf("first chunk: %+v", run.Status)
	}
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, nil, a.FeeError("bill-run-active"))
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version+1, a.FeeBillRunResume{}, nil, a.FeeVersion)
	for run.Status == "paused" {
		c := f.maker
		c.Key = value.NewID().String()
		before := run.Version
		f.call(t, c, "resumeFeeBillRun", run.ID, before, a.FeeBillRunResume{}, &run, nil)
		var again a.FeeBillRun
		f.call(t, c, "resumeFeeBillRun", run.ID, before, a.FeeBillRunResume{}, &again, nil)
		if again.IssuedCount != run.IssuedCount {
			t.Fatal("a repeated request issued another chunk")
		}
	}
	t.Logf("985 pupils previewed and billed in %s", time.Since(started).Round(time.Millisecond))
	bills, pupils, receivable := f.billed(t)
	if run.Status != "completed" || run.IssuedCount != 985 || run.CompletedChunks != 20 || len(run.InvoiceIDs) != 985 || bills != 985 || pupils != 985 {
		t.Fatalf("run %s issued %d in %d chunks; %d bills for %d pupils", run.Status, run.IssuedCount, run.CompletedChunks, bills, pupils)
	}
	if want := int64(985 * 150003); receivable != want || int64(run.BilledAmount) != want {
		t.Fatalf("billed %d and posted %d, want %d", run.BilledAmount, receivable, want)
	}
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, a.FeeBillRunResume{}, nil, a.FeeConflict)
}

func TestFeeBillRunAsksForAFreshPreviewWhenThingsChanged(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	students := pupilsOf(2*perChunk + 1)
	_, issue := f.previewRun(t, students)
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)

	// A relief approved after the preview changes what one waiting pupil owes.
	bp := int32(2500)
	var waiting value.ID
	if e := f.owner.QueryRow(t.Context(), `SELECT student_ids[1] FROM finance.fee_bill_run_chunk WHERE run_id=$1 AND status='pending' ORDER BY chunk_index LIMIT 1`, run.ID).Scan(&waiting); e != nil {
		t.Fatal(e)
	}
	var r a.FeeRelief
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, a.FeeReliefCreate{FeePlanID: f.plan, StudentID: waiting, FromOccurrence: "2026-12", ThroughOccurrence: "2026-12", Terms: a.FeeReliefTerms{Mode: "rate", BasisPoints: &bp}, EvidenceReference: "REF", Reason: "sibling"}, &r, nil)
	f.call(t, f.checker, "decideFeeRelief", r.ID, 1, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, &r, nil)
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, a.FeeBillRunResume{}, nil, stale)
	// Another treasurer reviewed nothing, so the first one's preview does not count for them.
	f.call(t, f.checker, "resumeFeeBillRun", run.ID, run.Version, a.FeeBillRunResume{}, nil, stale)
	if bills, _, _ := f.billed(t); bills != perChunk {
		t.Fatalf("a refused chunk left %d bills, want %d", bills, perChunk)
	}

	p, fresh := f.previewRun(t, students)
	if p.OpenRun == nil || p.OpenRun.ID != run.ID || p.OpenRun.Version != run.Version || p.AlreadyBilledCount != perChunk || p.TotalEligibleCount != perChunk+1 || p.ChunkCount != 2 {
		t.Fatalf("fresh preview does not lead back to the run: %d billed, %d left", p.AlreadyBilledCount, p.TotalEligibleCount)
	}
	resume := a.FeeBillRunResume{PreviewID: &fresh.PreviewID}
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, resume, nil, a.FeeInvalid)
	resume.PreviewDigest = &fresh.PreviewDigest
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, resume, &run, nil)
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, a.FeeBillRunResume{}, &run, nil)
	bills, pupils, receivable := f.billed(t)
	want := int64((2*perChunk+1)*150003) - int64(p.TotalEligibleCount)*150003 + int64(p.TotalNetAmount)
	if run.Status != "completed" || run.IssuedCount != 2*perChunk+1 || run.TotalEligibleCount != 2*perChunk+1 || run.SkippedCount != 0 || run.CompletedChunks != 3 || bills != 2*perChunk+1 || pupils != 2*perChunk+1 || receivable != want || int64(run.BilledAmount) != want {
		t.Fatalf("run %s: %d issued, %d skipped, %d chunks, billed %d; %d bills, %d pupils, posted %d, want %d", run.Status, run.IssuedCount, run.SkippedCount, run.CompletedChunks, run.BilledAmount, bills, pupils, receivable, want)
	}
}

// When nobody is left to bill, a fresh preview closes the run, so it never blocks the period for good.
func TestFeeBillRunClosesWhenNobodyIsLeft(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	students := pupilsOf(perChunk + 1)
	_, issue := f.previewRun(t, students)
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	var first []value.ID
	if e := f.owner.QueryRow(t.Context(), `SELECT array_agg(student_id) FROM finance.fee_invoice`).Scan(&first); e != nil {
		t.Fatal(e)
	}
	p, fresh := f.previewRun(t, first)
	if p.Ready {
		t.Fatal("pupils billed already are offered again")
	}
	f.call(t, f.maker, "resumeFeeBillRun", run.ID, run.Version, a.FeeBillRunResume{PreviewID: &fresh.PreviewID, PreviewDigest: &fresh.PreviewDigest}, &run, nil)
	if run.Status != "completed" || run.IssuedCount != perChunk || run.TotalChunks != 1 {
		t.Fatalf("run %s after %d bills in %d chunks", run.Status, run.IssuedCount, run.TotalChunks)
	}
}
