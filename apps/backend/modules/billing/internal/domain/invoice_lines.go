package domain

import (
	"cmp"
	"math/big"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Line kinds matching the billing.invoice_line CHECK constraint.
const (
	LineUsage      = "usage"
	LineFloor      = "floor"
	LineOnboarding = "onboarding"
)

const maxAmount = 1<<53 - 1 // the largest integer a browser reads exactly

// Days is a run of days, both ends included.
type Days struct{ From, To value.Date }

func (d Days) count() int32 {
	return int32(d.To.MidnightUTC().Sub(d.From.MidnightUTC()).Hours()/24) + 1 //nolint:gosec // At most the days of an agreement.
}

// Usage is how much one unit used in one month. Days are the days the agreement covered it.
type Usage struct {
	Unit        value.ID
	UnitName    string
	Month       value.Date
	Days        int32
	StudentDays int64
}

// InvoiceLine is one amount of an invoice. Only the onboarding fee belongs to no unit.
type InvoiceLine struct {
	Kind         string
	Unit         *value.ID
	UnitName     string
	Month        *value.Date
	Days         int32
	StudentDays  int64
	Rate         value.Rupiah
	MultiplierBP int32
	Amount       value.Rupiah
}

// Months lists the first days of the whole months from first to last.
func Months(first, last value.Date) []value.Date {
	var out []value.Date
	for m := first; !m.After(last); m = nextMonth(m) {
		out = append(out, m)
	}
	return out
}

func nextMonth(m value.Date) value.Date { return DayOne(m.AddDays(31)) }

// DayOne is the first day of the month of d.
func DayOne(d value.Date) value.Date { return d.AddDays(1 - d.MidnightUTC().Day()) }

// MonthEnd is the last day of the month that starts on m.
func MonthEnd(m value.Date) value.Date { return nextMonth(m).AddDays(-1) }

// Within cuts periods to the days that lie in the month.
func Within(periods []Days, month value.Date) []Days {
	var out []Days
	end := MonthEnd(month)
	for _, p := range periods {
		if p.From.Before(month) {
			p.From = month
		}
		if p.To.After(end) {
			p.To = end
		}
		if !p.To.Before(p.From) {
			out = append(out, p)
		}
	}
	return out
}

// CountDays adds up periods that do not overlap.
func CountDays(periods []Days) int32 {
	var n int32
	for _, p := range periods {
		n += p.count()
	}
	return n
}

// Price turns usage into invoice lines (BR-001 to BR-003): the usage of every unit and month, and the floor where the
// usage stays below it.
func Price(plan Plan, usage []Usage, onboarding bool) ([]InvoiceLine, value.Rupiah, error) {
	usage = slices.Clone(usage)
	slices.SortFunc(usage, func(a, b Usage) int {
		return cmp.Or(strings.Compare(a.UnitName, b.UnitName), strings.Compare(a.Unit.String(), b.Unit.String()), strings.Compare(a.Month.String(), b.Month.String()))
	})
	lines := make([]InvoiceLine, 0, 2*len(usage)+1)
	for _, u := range usage {
		length := int64(MonthEnd(u.Month).MidnightUTC().Day())
		base := InvoiceLine{Unit: &u.Unit, UnitName: u.UnitName, Month: &u.Month, Days: u.Days}
		line := base
		line.Kind, line.StudentDays, line.Rate, line.MultiplierBP = LineUsage, u.StudentDays, plan.RatePerStudentMonth, plan.TermMultiplierBP
		var ok bool
		if line.Amount, ok = share(10_000*length, u.StudentDays, int64(plan.RatePerStudentMonth), int64(plan.TermMultiplierBP)); !ok {
			return nil, 0, ErrInvoiceTooLarge
		}
		lines = append(lines, line)
		floor, ok := share(length, int64(u.Days), int64(plan.UnitFloorMonth))
		if !ok {
			return nil, 0, ErrInvoiceTooLarge
		}
		if floor > line.Amount {
			line = base
			line.Kind, line.Amount = LineFloor, floor-lines[len(lines)-1].Amount
			lines = append(lines, line)
		}
	}
	if onboarding && plan.OnboardingFee > 0 {
		lines = append(lines, InvoiceLine{Kind: LineOnboarding, Amount: plan.OnboardingFee})
	}
	var total value.Rupiah
	for _, l := range lines {
		if total += l.Amount; total > maxAmount {
			return nil, 0, ErrInvoiceTooLarge
		}
	}
	return lines, total, nil
}

// share multiplies the factors, divides by per and rounds half up. It reports false when the result is too large.
func share(per int64, factors ...int64) (value.Rupiah, bool) {
	n := big.NewInt(1)
	for _, f := range factors {
		n.Mul(n, big.NewInt(f))
	}
	n.Mul(n, big.NewInt(2)).Add(n, big.NewInt(per))
	n.Quo(n, big.NewInt(2*per))
	if n.Cmp(big.NewInt(maxAmount)) > 0 {
		return 0, false
	}
	return value.Rupiah(n.Int64()), true
}
