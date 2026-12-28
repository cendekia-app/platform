//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// relieve proposes a relief for one pupil and has the principal approve it.
func (f *feeFixture) relieve(t *testing.T, student value.ID, from string, basisPoints int32, approved bool) a.FeeRelief {
	t.Helper()
	var r a.FeeRelief
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, a.FeeReliefCreate{FeePlanID: f.plan, StudentID: student, FromOccurrence: from, ThroughOccurrence: "2027-06", Terms: a.FeeReliefTerms{Mode: "rate", BasisPoints: &basisPoints}, EvidenceReference: "KIP-9", Reason: "sibling"}, &r, nil)
	if approved {
		f.call(t, f.checker, "decideFeeRelief", r.ID, 1, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, &r, nil)
	}
	return r
}

// Only an approved relief lowers a bill, and only from its first month (0019 AC-005 and AC-006).
func TestFeeBillsFollowApprovedRelief(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.publish(t)
	pupils := pupilsOf(4)
	part, full, waiting, later := pupils[0], pupils[1], pupils[2], pupils[3]
	f.relieve(t, part, "2026-12", 2500, true)
	f.relieve(t, full, "2026-12", 10_000, true)
	f.relieve(t, waiting, "2026-12", 10_000, false)
	f.relieve(t, later, "2027-01", 10_000, true)
	_, issue := f.previewRun(t, pupils)
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	want := map[value.ID]value.Rupiah{part: 112_502, full: 0, waiting: 150_003, later: 150_003}
	total := value.Rupiah(0)
	for _, id := range run.InvoiceIDs {
		i := f.invoice(t, id)
		if off := want[i.StudentID] - i.Balance; off < -1 || off > 1 || i.GrossAmount != 150_003 || i.ReliefAmount != 150_003-i.Balance {
			t.Errorf("a bill of %d less %d leaves %d, want %d", i.GrossAmount, i.ReliefAmount, i.Balance, want[i.StudentID])
		}
		if i.StudentID == full && i.Status != "waived" {
			t.Errorf("a bill without anything to pay is %s", i.Status)
		}
		total += i.Balance
	}
	if _, _, posted := f.billed(t); len(run.InvoiceIDs) != 4 || posted != int64(total) {
		t.Errorf("%d bills of %d together, posted %d", len(run.InvoiceIDs), total, posted)
	}
}

// What was checked before a relief was decided is not issued any more (0019 AC-007).
func TestFeeBillRunRefusesWhatChangedSinceThePreview(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	f.publish(t)
	_, issue := f.previewRun(t, []value.ID{f.student})
	before := f.books(t)
	f.relieve(t, f.student, "2026-12", 2500, true)
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, nil, stale)
	if after := f.books(t); after.Invoices != before.Invoices || after.Journals != before.Journals {
		t.Errorf("a refused run left %+v after %+v", after, before)
	}
}

func TestFeePlanKeepsTheFirstOfTwoEdits(t *testing.T) {
	t.Parallel()
	f := newFees(t)
	day := int32(1)
	var p a.FeePlan
	f.call(t, f.maker, "createFeePlan", value.ID{}, 0, a.FeePlanCreate{Kind: "spp", FeeCode: "spp", Title: "SPP", Amount: 100_000, SchoolYearID: value.NewID(), Schedule: a.FeeSchedule{OpensOn: "2026-07-01", ClosesOn: "2027-06-30", EligibilityDay: &day, DueDay: &day}}, &p, nil)
	first, second := value.Rupiah(110_000), value.Rupiah(120_000)
	f.call(t, f.maker, "updateFeePlan", p.ID, p.Version, a.FeePlanPatch{Amount: &first}, nil, nil)
	f.call(t, f.checker, "updateFeePlan", p.ID, p.Version, a.FeePlanPatch{Amount: &second}, nil, a.FeeVersion)
	var kept value.Rupiah
	if e := f.owner.QueryRow(t.Context(), "SELECT amount FROM finance.fee_plan WHERE id=$1", p.ID).Scan(&kept); e != nil || kept != first {
		t.Errorf("the plan asks %d: %v", kept, e)
	}
}
