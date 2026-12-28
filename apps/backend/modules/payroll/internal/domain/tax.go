package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// TaxStatuses are the PTKP statuses an employee can have on 1 January.
var TaxStatuses = []string{"TK/0", "TK/1", "TK/2", "TK/3", "K/0", "K/1", "K/2", "K/3"}

// relief is the income without tax of a status such as K/2, with its category for the monthly rate (PP 58/2023, article 2).
func (t TaxRates) relief(status string) (value.Rupiah, string) {
	dependants, married := value.Rupiah(status[len(status)-1]-'0'), status[0] == 'K'
	free, weight := t.Self+dependants*t.Dependant, dependants
	if married {
		free += t.Married
		weight++
	}
	// Unmarried with one dependant and married with none carry the same relief, and so on: the category follows the relief.
	switch {
	case weight <= 1:
		return free, "A"
	case weight <= 3:
		return free, "B"
	}
	return free, "C"
}

// monthlyRate is the rate for a whole month of gross income.
func (t TaxRates) monthlyRate(status string, gross value.Rupiah) int64 {
	_, category := t.relief(status)
	for _, b := range t.Monthly[category] {
		if b.UpTo == 0 || gross <= b.UpTo {
			return b.Rate
		}
	}
	return 0
}

// SoFar is what a permanent employee earned here and was taxed in earlier months of a year.
type SoFar struct {
	Months                     int32
	Gross, Pension, Zakat, Tax value.Rupiah
}

// Add joins two parts of one year.
func (s SoFar) Add(o SoFar) SoFar {
	return SoFar{s.Months + o.Months, s.Gross + o.Gross, s.Pension + o.Pension, s.Zakat + o.Zakat, s.Tax + o.Tax}
}

// YearTax is how the tax of a year was calculated, as the payslip shows it.
type YearTax struct {
	Months   int32        `json:"months"`
	Gross    value.Rupiah `json:"gross"`
	JobCost  value.Rupiah `json:"jobCost"`
	Pension  value.Rupiah `json:"pension"`
	Zakat    value.Rupiah `json:"zakat"`
	Relief   value.Rupiah `json:"relief"`
	Taxable  value.Rupiah `json:"taxable"`
	Tax      value.Rupiah `json:"tax"`
	Withheld value.Rupiah `json:"withheld"`
}

const (
	thousand     = 1000
	monthsInYear = 12
)

// year calculates the tax of all months together (PMK 168/2023, articles 8, 10 and 15). Withheld is the tax before the last month.
func (t TaxRates) year(status string, all SoFar, withheld value.Rupiah) YearTax {
	free, _ := t.relief(status)
	out := YearTax{Months: all.Months, Gross: all.Gross, Pension: all.Pension, Zakat: all.Zakat, Relief: free, Withheld: withheld}
	out.JobCost = min(floorPart(all.Gross, t.JobCostRate), t.JobCostMonth*value.Rupiah(min(all.Months, monthsInYear)))
	out.Taxable = max(all.Gross-out.JobCost-all.Pension-all.Zakat-free, 0) / thousand * thousand
	var below value.Rupiah
	for _, b := range t.Yearly {
		top := out.Taxable
		if b.UpTo > 0 {
			top = min(top, b.UpTo)
		}
		if top > below {
			out.Tax += floorPart(top-below, b.Rate)
			below = top
		}
	}
	return out
}
