package application

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

// seeded reads the national rates out of the migration, so the tests prove what a school gets.
func seeded(t testing.TB) d.Rates {
	t.Helper()
	sql, err := os.ReadFile("../../migrations/0001_pay_runs.sql")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(string(sql), "$json$")
	if len(parts) != 7 {
		t.Fatalf("%d parts in the migration", len(parts))
	}
	out := d.Rates{Tax: &d.TaxRates{}, Health: &d.HealthRates{}, Work: &d.WorkRates{},
		School: &d.SchoolRates{Accident: 24, PensionCeiling: 11_000_000, MinimumWage: 3_500_000}}
	for i, into := range []any{out.Tax, out.Health, out.Work} {
		if err := json.Unmarshal([]byte(parts[2*i+1]), into); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func month(m int) value.Date {
	return value.DateFromUTC(time.Date(2027, time.Month(m), 1, 0, 0, 0, 0, time.UTC))
}

func earned(kind string, amount value.Rupiah) d.Line {
	return d.Line{Component: value.NewID(), Name: kind, Kind: kind, Amount: amount}
}

// AC-001: the example of a permanent employee in the annex of PMK 168/2023: K/0, a pension contribution of 100.000 and zakat of
// 200.000 a month. Its premiums of 80.000 are given, so they are entered as earnings here, and so is the pension.
func TestTheExampleOfTheMinistry(t *testing.T) {
	t.Parallel()
	rates := seeded(t)
	want := map[value.Rupiah]value.Rupiah{30_080_000: 3_910_400, 35_080_000: 4_911_200, 50_080_000: 9_014_400}
	for gross, tax := range want {
		s, err := d.Slip{Terms: d.Terms{TaxStatus: "K/0", Permanent: true}, Lines: []d.Line{earned(d.Variable, gross)}}.Calculate(month(1), rates, d.SoFar{})
		if err != nil || s.Tax != tax || s.Net != gross-tax {
			t.Errorf("tax on %s = %s, want %s (%v)", gross, s.Tax, tax, err)
		}
	}
	// Eleven months are behind; December adds 30.080.000 and the last contributions.
	before := d.SoFar{Months: 11, Gross: 450_960_000 - 30_080_000, Pension: 1_200_000, Zakat: 2_200_000, Tax: 50_120_000}
	december := d.Slip{Terms: d.Terms{TaxStatus: "K/0", Permanent: true}, Lines: []d.Line{earned(d.Variable, 30_080_000), earned(d.Zakat, 200_000)}}
	s, err := december.Calculate(month(12), rates, before)
	if err != nil || s.Year == nil {
		t.Fatalf("december: %+v, %v", s, err)
	}
	if y := *s.Year; y.JobCost != 6_000_000 || y.Relief != 58_500_000 || y.Taxable != 382_860_000 || y.Tax != 64_715_000 || s.Tax != 14_595_000 {
		t.Errorf("year = %+v, tax of december %s", y, s.Tax)
	}
}

func TestContributionsKeepToTheirLimits(t *testing.T) {
	t.Parallel()
	rates := seeded(t)
	all := d.Terms{TaxStatus: "TK/0", Permanent: true, Health: true, Accident: true, OldAge: true, Pension: true}
	pay := func(lines ...d.Line) d.Slip {
		t.Helper()
		s, err := d.Slip{Terms: all, Lines: lines}.Calculate(month(3), rates, d.SoFar{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	// A wage below the minimum: only health counts the minimum wage. The honorarium is no part of the wage.
	low := pay(earned(d.Fixed, 2_000_000), earned(d.Lesson, 900_000))
	if low.Employer != (d.Contributions{Health: 140_000, Accident: 4_800, Death: 6_000, OldAge: 74_000, Pension: 40_000}) ||
		low.Worker != (d.Contributions{Health: 35_000, OldAge: 40_000, Pension: 20_000}) || low.Tax != 0 || low.Net != 2_900_000-95_000 {
		t.Errorf("low pay = %+v", low)
	}
	high := pay(earned(d.Fixed, 20_000_000))
	if high.Employer.Health != 480_000 || high.Worker.Health != 120_000 || high.Worker.Pension != 110_000 || high.Worker.OldAge != 400_000 {
		t.Errorf("high pay = %+v", high)
	}
}

func TestMissingRatesAreNamed(t *testing.T) {
	t.Parallel()
	rates := seeded(t)
	rates.School = nil
	if _, err := (d.Slip{Terms: d.Terms{TaxStatus: "TK/0", Health: true}}).Calculate(month(1), rates, d.SoFar{}); !errors.Is(err, d.ErrSchoolRate) {
		t.Errorf("without the school's rates: %v", err)
	}
	if _, err := (d.Slip{Terms: d.Terms{TaxStatus: "TK/0", OldAge: true}}).Calculate(month(1), rates, d.SoFar{}); err != nil {
		t.Errorf("old age needs no rate of the school: %v", err)
	}
	if _, err := (d.Slip{Terms: d.Terms{TaxStatus: "TK/0"}}).Calculate(month(1), d.Rates{}, d.SoFar{}); !errors.Is(err, d.ErrNationalRate) {
		t.Errorf("without tax rates: %v", err)
	}
}

// AC-005: whatever a school pays, the parts add up to net pay, the journal balances, and the tax of the year is the yearly tax.
func TestPayAlwaysAddsUp(t *testing.T) {
	t.Parallel()
	rates := seeded(t)
	rapid.Check(t, func(t *rapid.T) {
		flag := func(name string) bool { return rapid.Bool().Draw(t, name) }
		amount := func(name string, least, most int64) value.Rupiah {
			return value.Rupiah(rapid.Int64Range(least, most).Draw(t, name))
		}
		terms := d.Terms{TaxStatus: rapid.SampledFrom(d.TaxStatuses).Draw(t, "status"), Permanent: true,
			Health: flag("health"), Accident: flag("accident"), OldAge: flag("old age"), Pension: flag("pension")}
		last := rapid.IntRange(1, 12).Draw(t, "last month")
		var so d.SoFar
		var tax value.Rupiah
		for m := 1; m <= last; m++ {
			lines := []d.Line{earned(d.Fixed, amount("fixed", 0, 200_000_000)), earned(d.Lesson, amount("lessons", 0, 20_000_000)),
				earned(d.Deduction, amount("deduction", 0, 5_000_000)), earned(d.Zakat, amount("zakat", 0, 1_000_000))}
			s, err := d.Slip{Terms: terms, Final: m == last, Lines: lines}.Calculate(month(m), rates, so)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Net + s.Worker.Sum() + s.Deductions + s.Zakat + s.Tax; got != lines[0].Amount+lines[1].Amount {
				t.Fatalf("parts add up to %s of %s", got, s.Earnings)
			}
			var debit, credit value.Rupiah
			for _, e := range d.Journal([]d.Slip{s, s}) {
				if e.Debit < 0 || e.Credit < 0 {
					t.Fatalf("journal line %+v", e)
				}
				debit, credit = debit+e.Debit, credit+e.Credit
			}
			if debit != credit {
				t.Fatalf("journal: %s against %s", debit, credit)
			}
			tax += s.Tax
			so = so.Add(d.SoFar{Months: 1, Gross: s.TaxGross, Pension: s.Worker.OldAge + s.Worker.Pension, Zakat: s.Zakat, Tax: s.Tax})
			if m == last && (s.Year == nil || tax != s.Year.Tax || s.Year.Taxable%1000 != 0 || s.Year.Tax < 0) {
				t.Fatalf("tax of the year %s, calculated %+v", tax, s.Year)
			}
			if m < last && (s.Tax < 0 || s.Year != nil) {
				t.Fatalf("month %d withholds %s", m, s.Tax)
			}
		}
	})
}

// More gross pay never means a lower monthly rate.
func TestMonthlyRatesRise(t *testing.T) {
	t.Parallel()
	tax := seeded(t).Tax
	for category, count := range map[string]int{"A": 44, "B": 40, "C": 41} {
		bands := tax.Monthly[category]
		if len(bands) != count || bands[count-1] != (d.Band{Rate: 3400}) {
			t.Errorf("category %s has %d rates and ends at %+v", category, len(bands), bands[len(bands)-1])
		}
		for i := 1; i < len(bands); i++ {
			if bands[i].Rate <= bands[i-1].Rate || i < len(bands)-1 && bands[i].UpTo <= bands[i-1].UpTo {
				t.Errorf("category %s, rate %d: %+v after %+v", category, i, bands[i], bands[i-1])
			}
		}
	}
}

func TestARunMovesOnlyThroughItsSteps(t *testing.T) {
	t.Parallel()
	maker, head := value.NewID(), value.NewID()
	fine, short := []d.Slip{{Net: 1}}, []d.Slip{{Net: 1}, {Net: -1}}
	draft := d.Run{Month: month(3), State: d.Draft, CreatedBy: maker}
	if _, err := draft.Submit(short, maker); !errors.Is(err, d.ErrNegativeNet) {
		t.Errorf("a negative slip: %v", err)
	}
	if _, err := draft.Submit(nil, maker); !errors.Is(err, d.ErrNobody) {
		t.Errorf("no slips: %v", err)
	}
	if _, err := draft.Decide(d.Approved, "", head); !errors.Is(err, d.ErrClosed) {
		t.Errorf("a draft: %v", err)
	}
	sent, err := draft.Submit(fine, maker)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sent.Decide(d.Approved, "", maker); !errors.Is(err, d.ErrOwnRun) {
		t.Errorf("the maker approves: %v", err)
	}
	if _, err := sent.Decide(d.Returned, " ", head); err == nil {
		t.Error("returned without a note")
	}
	back, err := sent.Decide(d.Returned, "Cek honor", head)
	if err != nil || back.State != d.Draft || back.SubmittedBy != (value.ID{}) || back.Note != "Cek honor" {
		t.Errorf("returned = %+v, %v", back, err)
	}
	ok, err := sent.Decide(d.Approved, "", head)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ok.Pay(month(5), month(4)); err == nil {
		t.Error("paid on a day to come")
	}
	paid, err := ok.Pay(month(4), month(4))
	if err != nil || !paid.Closed() {
		t.Errorf("paid = %+v, %v", paid, err)
	}
	if _, err := paid.Decide(d.Void, "Salah", head); !errors.Is(err, d.ErrClosed) {
		t.Errorf("void after payment: %v", err)
	}
	if err := d.Follows(month(4), []d.Run{paid}); err != nil {
		t.Errorf("the next month: %v", err)
	}
	for want, m := range map[error]int{d.ErrMonthExists: 3, d.ErrMonthOrder: 2} {
		if err := d.Follows(month(m), []d.Run{paid}); !errors.Is(err, want) {
			t.Errorf("month %d after a paid month 3: %v", m, err)
		}
	}
	if err := d.Follows(month(4), []d.Run{sent}); !errors.Is(err, d.ErrMonthOrder) {
		t.Errorf("after an open month: %v", err)
	}
}
