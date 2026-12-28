package application

import (
	"errors"
	"strings"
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

// A school bills every month of its year, also the ones its semesters only partly cover.
func TestFeeMonthsCoverTheSchoolYear(t *testing.T) {
	y := FeeYear{Start: "2026-07-13", End: "2027-06-19", Status: "active", Semesters: [][2]string{{"2026-07-13", "2026-12-19"}, {"2027-01-04", "2027-06-19"}}}
	first, due := int32(1), int32(28)
	p := FeePlan{Title: "SPP", Kind: "spp", FeeCode: "spp", Amount: 150000, Schedule: FeeSchedule{OpensOn: y.Start, ClosesOn: y.End, EligibilityDay: &first, DueDay: &due}}
	dates, err := FeeDates(p, y)
	if err != nil || len(dates) != 12 {
		t.Fatal(dates, err)
	}
	for month, want := range map[string][2]string{
		"2026-07": {"2026-07-13", "2026-07-28"},
		"2026-12": {"2026-12-01", "2026-12-28"},
		"2027-01": {"2027-01-01", "2027-01-28"},
		"2027-06": {"2027-06-01", "2027-06-19"},
	} {
		if got := dates[month]; got.EligibilityOn != want[0] || got.DueOn != want[1] {
			t.Errorf("%s: want %v, got %+v", month, want, got)
		}
	}
	early := int32(5)
	p.Schedule.DueDay = &early
	if dates, err = FeeDates(p, y); err != nil || dates["2026-07"].DueOn != "2026-07-13" {
		t.Error("July is due on the first school day when its due day has passed", dates["2026-07"], err)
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

func TestBillTitleNamesItsPeriod(t *testing.T) {
	long := strings.Repeat("a", 200)
	for _, c := range []struct{ plan, occurrence, want string }{
		{"SPP bulanan", "2026-12", "SPP Desember 2026"},
		{"SPP kelas 5", "2027-01", "SPP kelas 5 Januari 2027"},
		{"Uang pangkal", "term_03", "Uang pangkal, cicilan 3"},
		{"Uang pangkal", "term_10", "Uang pangkal, cicilan 10"},
		{"Seragam", "once", "Seragam"},
		{long, "2026-12", long[:200-len(" Desember 2026")] + " Desember 2026"},
	} {
		if got := (FeePlan{Title: c.plan}).BillTitle(c.occurrence); got != c.want {
			t.Errorf("%s %s: got %q, want %q", c.plan, c.occurrence, got, c.want)
		}
	}
}

func TestBillDueOn(t *testing.T) {
	day := func(d string) *string { return &d }
	for name, c := range map[string]struct {
		chosen              *string
		scheduled, earliest string
		want                string
		err                 error
	}{
		"the schedule holds":                  {nil, "2026-12-28", "2026-12-24", "2026-12-28", nil},
		"a passed date moves to today":        {nil, "2026-12-10", "2026-12-24", "2026-12-24", nil},
		"books closed today move it further":  {nil, "2026-12-24", "2026-12-25", "2026-12-25", nil},
		"a later day is the treasurer's call": {day("2027-01-05"), "2026-12-10", "2026-12-24", "2027-01-05", nil},
		"a day the books have closed":         {day("2026-12-24"), "2026-12-10", "2026-12-25", "", FeeDueEarly},
		"before the schedule":                 {day("2026-12-09"), "2026-12-10", "2026-12-01", "", FeeInvalid},
		"not a day":                           {day("2026-12-32"), "2026-12-10", "2026-12-01", "", FeeInvalid},
		"after the school year":               {day("2027-07-01"), "2026-12-10", "2026-12-24", "", FeeInvalid},
		"no day left in the school year":      {nil, "2027-06-10", "2027-07-01", "", FeeInvalid},
	} {
		if got, err := BillDueOn(c.chosen, c.scheduled, c.earliest, "2027-06-30"); got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}
