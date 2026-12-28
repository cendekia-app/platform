package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kinds of pay component.
const (
	Fixed     = "fixed"     // basic pay and fixed allowances: the wage BPJS counts
	Variable  = "variable"  // changes from month to month
	Lesson    = "lesson"    // an amount per lesson taught
	Deduction = "deduction" // taken from net pay
	Zakat     = "zakat"     // compulsory zakat paid through the school, which lowers the tax of the year
)

const (
	mostPerLine = 10_000_000_000
	mostLessons = 500
	mostLines   = 50
)

// Component is a named part of pay.
type Component struct {
	ID       value.ID
	Name     string
	Kind     string
	Archived bool
	Version  int32
}

// Clean trims the name.
func (c Component) Clean() (Component, error) {
	if c.Name = strings.TrimSpace(c.Name); c.Name == "" {
		return c, &FieldError{"body.name", "Isi nama komponen"}
	}
	return c, nil
}

// Terms are what decides on the tax and the contributions of a person.
type Terms struct {
	TaxStatus string `json:"taxStatus"`
	Permanent bool   `json:"permanent"`
	Health    bool   `json:"health"`   // JKN
	Accident  bool   `json:"accident"` // JKK and JKM
	OldAge    bool   `json:"oldAge"`   // JHT
	Pension   bool   `json:"pension"`  // JP
}

// Setup is how one person is paid every month.
type Setup struct {
	Staff value.ID
	Terms
	Amounts     map[value.ID]value.Rupiah // by component
	OpeningYear int32                     // the year of Opening, or zero
	Opening     SoFar                     // what this school paid before it used Cendekia
	Version     int32
}

// Clean checks the amounts against the components of the school.
func (s Setup) Clean(components []Component) (Setup, error) {
	for id, amount := range s.Amounts {
		i := slices.IndexFunc(components, func(c Component) bool { return c.ID == id })
		if i < 0 {
			return s, &FieldError{"body.amounts", "Komponen gaji tidak ditemukan"}
		}
		if amount < 0 || amount > mostPerLine {
			return s, &FieldError{"body.amounts", "Jumlah " + components[i].Name + " tidak wajar"}
		}
	}
	if s.OpeningYear == 0 {
		s.Opening = SoFar{}
	} else if s.Opening.Months < 1 || s.Opening.Months > monthsInYear-1 {
		return s, &FieldError{"body.opening.months", "Isi 1 sampai 11 bulan"}
	}
	return s, nil
}

// Line is one component on a slip. For pay per lesson, Amount is Quantity times Rate.
type Line struct {
	Component value.ID     `json:"component"`
	Name      string       `json:"name"`
	Kind      string       `json:"kind"`
	Quantity  int32        `json:"quantity,omitempty"`
	Rate      value.Rupiah `json:"rate,omitempty"`
	Amount    value.Rupiah `json:"amount"`
}

// NewLine puts an amount, or lessons at a rate, on a slip.
func NewLine(c Component, lessons int32, amount value.Rupiah) (Line, error) {
	l := Line{Component: c.ID, Name: c.Name, Kind: c.Kind, Amount: amount}
	least := value.Rupiah(0)
	if c.Kind == Variable { // BR-005
		least = -mostPerLine
	}
	if amount < least || amount > mostPerLine || lessons < 0 || lessons > mostLessons {
		return l, &FieldError{"body.lines", "Jumlah " + c.Name + " tidak wajar"}
	}
	if c.Kind == Lesson {
		l.Quantity, l.Rate, l.Amount = lessons, amount, amount*value.Rupiah(lessons)
	}
	return l, nil
}

// Lines are what a setup puts on the slip of a month, in the order of the components. Components the school stopped using are left out.
func (s Setup) Lines(components []Component, lessons int32) ([]Line, error) {
	out := []Line{}
	for _, c := range components {
		amount := s.Amounts[c.ID]
		if c.Archived || amount == 0 {
			continue
		}
		l, err := NewLine(c, min(lessons, mostLessons), amount)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// Contributions are the amounts of BPJS that one side pays.
type Contributions struct {
	Health, Accident, Death, OldAge, Pension value.Rupiah
}

// Work is what goes to BPJS Ketenagakerjaan.
func (c Contributions) Work() value.Rupiah { return c.Accident + c.Death + c.OldAge + c.Pension }

// Sum is everything together.
func (c Contributions) Sum() value.Rupiah { return c.Health + c.Work() }

// Slip is the pay of one person in one month.
type Slip struct {
	Staff value.ID
	Terms
	Final            bool // the last month of work
	Lines            []Line
	Earnings, Wage   value.Rupiah // Wage is what BPJS counts
	Employer, Worker Contributions
	Deductions       value.Rupiah
	Zakat            value.Rupiah
	TaxGross         value.Rupiah // earnings and the employer's premiums that count as income
	TaxRate          int64        // the monthly rate, or zero when Year is present
	Tax              value.Rupiah // negative when the school gives tax back
	Net              value.Rupiah
	Year             *YearTax // present when the tax of the whole year was calculated
}

// Calculate fills in everything that follows from the lines of a slip. Before holds the earlier months of the year.
func (s Slip) Calculate(month value.Date, rates Rates, before SoFar) (Slip, error) {
	if len(s.Lines) > mostLines {
		return s, &FieldError{"body.lines", "Terlalu banyak komponen"}
	}
	s.Earnings, s.Wage, s.Deductions, s.Zakat, s.Year, s.TaxRate = 0, 0, 0, 0, nil, 0
	for _, l := range s.Lines {
		switch l.Kind {
		case Deduction:
			s.Deductions += l.Amount
		case Zakat:
			s.Zakat += l.Amount
		case Fixed:
			s.Wage += l.Amount
			s.Earnings += l.Amount
		default:
			s.Earnings += l.Amount
		}
	}
	if s.Earnings < 0 {
		return s, &FieldError{"body.lines", "Jumlah penghasilan tidak boleh di bawah nol"}
	}
	var err error
	if s.Employer, s.Worker, err = s.contributions(rates); err != nil {
		return s, err
	}
	if rates.Tax == nil {
		return s, ErrNationalRate
	}
	s.TaxGross = s.Earnings + s.Employer.Health + s.Employer.Accident + s.Employer.Death
	if s.Permanent && (s.Final || month.MidnightUTC().Month() == monthsInYear) {
		year := rates.Tax.year(s.TaxStatus, before.Add(s.taxed()), before.Tax)
		s.Year, s.Tax = &year, year.Tax-year.Withheld
	} else {
		s.TaxRate = rates.Tax.monthlyRate(s.TaxStatus, s.TaxGross)
		s.Tax = floorPart(s.TaxGross, s.TaxRate)
	}
	s.Net = s.Earnings - s.Worker.Sum() - s.Deductions - s.Zakat - s.Tax
	return s, nil
}

// taxed is this month as a part of the year. The worker's health premium does not lower the tax.
func (s Slip) taxed() SoFar {
	return SoFar{Months: 1, Gross: s.TaxGross, Pension: s.Worker.OldAge + s.Worker.Pension, Zakat: s.Zakat, Tax: s.Tax}
}

func (s Slip) contributions(rates Rates) (employer, worker Contributions, err error) {
	if s.Health && rates.Health == nil || (s.Accident || s.OldAge || s.Pension) && rates.Work == nil {
		return employer, worker, ErrNationalRate
	}
	if (s.Health || s.Accident || s.Pension) && rates.School == nil {
		return employer, worker, ErrSchoolRate
	}
	if s.Health {
		wage := min(max(s.Wage, rates.School.MinimumWage), rates.Health.Ceiling)
		employer.Health, worker.Health = part(wage, rates.Health.Employer), part(wage, rates.Health.Worker)
	}
	if s.Accident {
		employer.Accident, employer.Death = part(s.Wage, rates.School.Accident), part(s.Wage, rates.Work.Death)
	}
	if s.OldAge {
		employer.OldAge, worker.OldAge = part(s.Wage, rates.Work.OldAge.Employer), part(s.Wage, rates.Work.OldAge.Worker)
	}
	if s.Pension {
		wage := min(s.Wage, rates.School.PensionCeiling)
		employer.Pension, worker.Pension = part(wage, rates.Work.Pension.Employer), part(wage, rates.Work.Pension.Worker)
	}
	return employer, worker, nil
}
