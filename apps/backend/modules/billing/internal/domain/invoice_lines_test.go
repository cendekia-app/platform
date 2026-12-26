package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func date(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// AC-001 with the amounts of the spec's example, and the other rules of BR-001 to BR-003.
func TestPrice(t *testing.T) {
	june := date(t, "2026-06-01")
	for _, c := range []struct {
		name       string
		plan       Plan
		usage      Usage
		onboarding bool
		want       []value.Rupiah
	}{
		{"half a month above the floor", Plan{RatePerStudentMonth: 2500, TermMultiplierBP: 10_000, UnitFloorMonth: 150_000}, Usage{Days: 15, StudentDays: 1500}, false, []value.Rupiah{125_000}},
		{"below the floor", Plan{RatePerStudentMonth: 2500, TermMultiplierBP: 10_000, UnitFloorMonth: 150_000}, Usage{Days: 15, StudentDays: 150}, false, []value.Rupiah{12_500, 62_500}},
		{"no student at all", Plan{RatePerStudentMonth: 2500, TermMultiplierBP: 10_000, UnitFloorMonth: 150_000}, Usage{Days: 30}, false, []value.Rupiah{0, 150_000}},
		{"rounds half up once", Plan{RatePerStudentMonth: 15, TermMultiplierBP: 10_000}, Usage{Days: 1, StudentDays: 1}, false, []value.Rupiah{1}},
		{"term multiplier and onboarding", Plan{RatePerStudentMonth: 4000, TermMultiplierBP: 13_000, OnboardingFee: 1_500_000}, Usage{Days: 30, StudentDays: 3000}, true, []value.Rupiah{520_000, 1_500_000}},
		{"onboarding only on the first invoice", Plan{RatePerStudentMonth: 4000, TermMultiplierBP: 13_000, OnboardingFee: 1_500_000}, Usage{Days: 30, StudentDays: 3000}, false, []value.Rupiah{520_000}},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.usage.Unit, c.usage.Month = value.NewID(), june
			lines, total, err := Price(c.plan, []Usage{c.usage}, c.onboarding)
			if err != nil || len(lines) != len(c.want) {
				t.Fatalf("got %v, %v", lines, err)
			}
			var sum value.Rupiah
			for i, l := range lines {
				if l.Amount != c.want[i] {
					t.Errorf("line %d (%s) = %d, want %d", i, l.Kind, l.Amount, c.want[i])
				}
				sum += l.Amount
			}
			if sum != total {
				t.Errorf("total %d, lines %d", total, sum)
			}
		})
	}
	_, _, err := Price(Plan{RatePerStudentMonth: MaxPlanRate, TermMultiplierBP: MaxPlanMultiplierBP}, []Usage{{Month: june, Days: 30, StudentDays: 3_000_000_000}}, false)
	if !errors.Is(err, ErrInvoiceTooLarge) {
		t.Fatalf("a huge amount gave %v", err)
	}
}

func TestMonthsOfAnInvoice(t *testing.T) {
	agreement := Days{date(t, "2026-07-13"), date(t, "2027-06-30")}
	today := date(t, "2027-01-01")
	for _, c := range []struct {
		from, to string
		want     error
	}{
		{"2026-07-01", "2026-12-01", nil},
		{"2026-06-01", "2026-12-01", ErrMonthOutside},
		{"2026-07-01", "2027-01-01", ErrMonthOpen},
		{"2027-07-01", "2027-07-01", ErrMonthOutside},
	} {
		if err := CheckMonths(date(t, c.from), date(t, c.to), agreement, today); !errors.Is(err, c.want) {
			t.Errorf("%s to %s: %v, want %v", c.from, c.to, err, c.want)
		}
	}
	var field FieldError
	if err := CheckMonths(date(t, "2026-09-01"), date(t, "2026-08-01"), agreement, today); !errors.As(err, &field) {
		t.Errorf("a reversed range gave %v", err)
	}
	cut := Within([]Days{{agreement.From, date(t, "2026-07-20")}, {date(t, "2026-07-25"), date(t, "2026-09-10")}}, date(t, "2026-07-01"))
	if n := CountDays(cut); n != 8+7 {
		t.Errorf("July covers %d days, want 15", n)
	}
	if n := CountDays(Within([]Days{agreement}, date(t, "2027-02-01"))); n != 28 {
		t.Errorf("February covers %d days", n)
	}
}
