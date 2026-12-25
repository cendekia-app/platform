package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFeeSchedule(t *testing.T) {
	y := FeeYear{Start: "2026-07-01", End: "2027-06-30", Status: "active", Semesters: [][2]string{{"2026-07-01", "2026-12-31"}, {"2027-01-01", "2027-06-30"}}}
	d := int32(12)
	p := FeePlan{Title: "SPP", Kind: "spp", FeeCode: "spp", Amount: 150003, Schedule: FeeSchedule{OpensOn: y.Start, ClosesOn: y.End, EligibilityDay: &d, DueDay: &d}}
	dates, e := FeeDates(p, y)
	if e != nil || len(dates) != 12 || dates["2026-07"].DueOn != "2026-07-12" {
		t.Fatal(dates, e)
	}
	p.FeeCode = "other"
	if _, e = FeeDates(p, y); e == nil {
		t.Fatal("noncanonical")
	}
	p.Kind = "admission"
	p.FeeCode = p.Kind
	p.Schedule = FeeSchedule{OpensOn: y.Start, ClosesOn: y.End, Installments: []FeeInstallmentTerm{{"term_01", 150000, y.Start, y.Start}, {"term_02", 3, y.Start, y.End}}}
	if _, e = FeeDates(p, y); e != nil {
		t.Fatal(e)
	}
	p.Amount++
	if _, e = FeeDates(p, y); e == nil {
		t.Fatal("bad term sum")
	}
	p.Amount--
	p.Schedule.Installments[1].DueOn = y.Start
	if _, e = FeeDates(p, y); e == nil {
		t.Fatal("same term dates")
	}
	a, b := value.NewID(), value.NewID()
	if FeeOverlap(&FeePlanScope{GradeLevelIDs: []value.ID{a}}, &FeePlanScope{GradeLevelIDs: []value.ID{b}}) || !FeeOverlap(nil, &FeePlanScope{GradeLevelIDs: []value.ID{b}}) {
		t.Fatal("overlap")
	}
}
func TestFeeReliefBounds(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		gross := value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, "gross"))
		bp := rapid.Int32Range(1, 10000).Draw(t, "rate")
		fixed := value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, "amount"))
		for _, r := range []FeeReliefTerms{{Mode: "amount", Amount: &fixed}, {Mode: "rate", BasisPoints: &bp}, {Mode: "waiver"}} {
			relief, e := r.Reduction(gross)
			if e != nil || relief < 0 || relief > gross || r.Mode == "rate" && int64(relief) != int64(gross)*int64(bp)/10000 {
				t.Fatal(relief, e)
			}
		}
	})
}
