package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

type PayComponentForm struct {
	Name     string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Archived bool   `json:"archived" doc:"No longer used on new slips."`
}

type NewPayComponent struct {
	Name string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Kind string `json:"kind" enum:"fixed,variable,lesson,deduction,zakat" doc:"Fixed earnings are the wage that BPJS counts."`
}

type PayComponent struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	NewPayComponent
	Archived bool  `json:"archived"`
	Version  int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type PayComponentList struct {
	Items []PayComponent `json:"items" maxItems:"500"`
}

type PayTerms struct {
	TaxStatus string `json:"taxStatus" enum:"TK/0,TK/1,TK/2,TK/3,K/0,K/1,K/2,K/3" doc:"PTKP status on 1 January."`
	Permanent bool   `json:"permanent" doc:"A permanent employee for PPh 21, whose tax is calculated over the year."`
	Health    bool   `json:"health" doc:"JKN."`
	Accident  bool   `json:"accident" doc:"JKK and JKM."`
	OldAge    bool   `json:"oldAge" doc:"JHT."`
	Pension   bool   `json:"pension" doc:"JP."`
}

type PayAmount struct {
	ComponentID value.ID     `json:"componentId" format:"uuid" maxLength:"36"`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"10000000000" doc:"Each month, or for each lesson."`
}

type PayOpening struct {
	Year    int32        `json:"year" minimum:"2024" maximum:"2200"`
	Months  int32        `json:"months" minimum:"1" maximum:"11" doc:"Months this school paid in that year before it used Cendekia."`
	Gross   value.Rupiah `json:"gross" format:"int64" minimum:"0" maximum:"100000000000"`
	Pension value.Rupiah `json:"pension" format:"int64" minimum:"0" maximum:"100000000000" doc:"JHT and pension paid by the employee."`
	Zakat   value.Rupiah `json:"zakat" format:"int64" minimum:"0" maximum:"100000000000"`
	Tax     value.Rupiah `json:"tax" format:"int64" minimum:"0" maximum:"100000000000" doc:"PPh 21 withheld."`
}

type PaySetupForm struct {
	Terms   PayTerms    `json:"terms"`
	Amounts []PayAmount `json:"amounts" maxItems:"50"`
	Opening *PayOpening `json:"opening,omitempty"`
}

type PaySetup struct {
	StaffID   value.ID      `json:"staffId" format:"uuid" maxLength:"36"`
	Name      string        `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Positions []string      `json:"positions" maxItems:"50" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Position codes of today."`
	Setup     *PaySetupForm `json:"setup,omitempty" doc:"Absent until somebody fills it in."`
	Version   int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type PaySetupList struct {
	Items []PaySetup `json:"items" maxItems:"2000"`
}

type SchoolPayRatesForm struct {
	AccidentRate   int64        `json:"accidentRate" minimum:"1" maximum:"1000" doc:"JKK in hundredths of a percent: 24 is 0,24%."`
	PensionCeiling value.Rupiah `json:"pensionCeiling" format:"int64" minimum:"1" maximum:"10000000000" doc:"The highest wage that counts for JP."`
	MinimumWage    value.Rupiah `json:"minimumWage" format:"int64" minimum:"1" maximum:"10000000000" doc:"The lowest wage that counts for JKN."`
	Source         string       `json:"source" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"The letters or decrees these numbers come from."`
}

type SchoolPayRates struct {
	Month string `json:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" maxLength:"7"`
	SchoolPayRatesForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type NationalPayRate struct {
	Kind   string     `json:"kind" enum:"income_tax,health,work"`
	From   value.Date `json:"from" format:"date" maxLength:"10"`
	Source string     `json:"source" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	URL    string     `json:"url" format:"uri" maxLength:"500"`
}

type PayShare struct {
	Employer int64 `json:"employer" minimum:"0" maximum:"10000" doc:"Hundredths of a percent."`
	Worker   int64 `json:"worker" minimum:"0" maximum:"10000" doc:"Hundredths of a percent."`
}

type NationalPayRules struct {
	Accident      []int64      `json:"accident" maxItems:"20" minimum:"1" maximum:"1000" doc:"JKK rates a school can have."`
	Death         int64        `json:"death" minimum:"0" maximum:"1000"`
	OldAge        PayShare     `json:"oldAge"`
	Pension       PayShare     `json:"pension"`
	Health        PayShare     `json:"health"`
	HealthCeiling value.Rupiah `json:"healthCeiling" format:"int64" minimum:"0" maximum:"10000000000"`
}

type PayRates struct {
	National []NationalPayRate `json:"national" maxItems:"100"`
	Rules    *NationalPayRules `json:"rules,omitempty" doc:"The BPJS rules in force today."`
	School   []SchoolPayRates  `json:"school" maxItems:"100" doc:"The latest month first."`
}

type NewPayRun struct {
	Month string `json:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" maxLength:"7"`
}

type PaySlipLineForm struct {
	ComponentID value.ID     `json:"componentId" format:"uuid" maxLength:"36"`
	Lessons     int32        `json:"lessons" minimum:"0" maximum:"500" doc:"Zero unless the component is paid per lesson."`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"-10000000000" maximum:"10000000000" doc:"For each lesson when the component is paid per lesson. Only a changing earning may be negative."`
}

type PaySlipForm struct {
	Final bool              `json:"final" doc:"The last month of work, so the tax of the year is calculated."`
	Lines []PaySlipLineForm `json:"lines" maxItems:"50"`
}

type PaySlipLine struct {
	ComponentID value.ID     `json:"componentId" format:"uuid" maxLength:"36"`
	Name        string       `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Kind        string       `json:"kind" enum:"fixed,variable,lesson,deduction,zakat"`
	Lessons     int32        `json:"lessons" minimum:"0" maximum:"500"`
	Rate        value.Rupiah `json:"rate" format:"int64" minimum:"0" maximum:"10000000000" doc:"For each lesson."`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"-10000000000" maximum:"5000000000000"`
}

type PayContributions struct {
	Health   value.Rupiah `json:"health" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Accident value.Rupiah `json:"accident" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Death    value.Rupiah `json:"death" format:"int64" minimum:"0" maximum:"9007199254740991"`
	OldAge   value.Rupiah `json:"oldAge" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Pension  value.Rupiah `json:"pension" format:"int64" minimum:"0" maximum:"9007199254740991"`
}

type PayYearTax struct {
	Months   int32        `json:"months" minimum:"1" maximum:"24"`
	Gross    value.Rupiah `json:"gross" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	JobCost  value.Rupiah `json:"jobCost" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Pension  value.Rupiah `json:"pension" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Zakat    value.Rupiah `json:"zakat" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Relief   value.Rupiah `json:"relief" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"PTKP."`
	Taxable  value.Rupiah `json:"taxable" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"PKP."`
	Tax      value.Rupiah `json:"tax" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Withheld value.Rupiah `json:"withheld" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"In the months before."`
}

type PaySlip struct {
	StaffID      value.ID         `json:"staffId" format:"uuid" maxLength:"36"`
	Name         string           `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty on the caller's own payslips."`
	Terms        PayTerms         `json:"terms"`
	Final        bool             `json:"final"`
	Lines        []PaySlipLine    `json:"lines" maxItems:"50"`
	Earnings     value.Rupiah     `json:"earnings" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Wage         value.Rupiah     `json:"wage" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"What BPJS counts."`
	Employer     PayContributions `json:"employer"`
	Worker       PayContributions `json:"worker"`
	Deductions   value.Rupiah     `json:"deductions" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Zakat        value.Rupiah     `json:"zakat" format:"int64" minimum:"0" maximum:"9007199254740991"`
	TaxGross     value.Rupiah     `json:"taxGross" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Earnings and the premiums that count as income."`
	TaxRate      int64            `json:"taxRate" minimum:"0" maximum:"10000" doc:"Monthly rate in hundredths of a percent. Zero when year is present."`
	Tax          value.Rupiah     `json:"tax" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Negative when tax is given back."`
	Net          value.Rupiah     `json:"net" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Year         *PayYearTax      `json:"year,omitempty" doc:"Present when the tax of the whole year was calculated."`
	NetLastMonth *value.Rupiah    `json:"netLastMonth,omitempty" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Absent for somebody who was not on the last approved run, and on own payslips."`
}

type PayRunSummary struct {
	ID            value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Month         string       `json:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" maxLength:"7"`
	State         string       `json:"state" enum:"draft,submitted,approved,paid,void"`
	Note          string       `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was returned or voided."`
	PaidOn        *value.Date  `json:"paidOn,omitempty" format:"date" maxLength:"10"`
	People        int32        `json:"people" minimum:"0" maximum:"2147483647"`
	Net           value.Rupiah `json:"net" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Tax           value.Rupiah `json:"tax" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Contributions value.Rupiah `json:"contributions" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Both sides, to BPJS."`
	Version       int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

type PayRunList struct {
	Items []PayRunSummary `json:"items" maxItems:"600"`
}

type PayPerson struct {
	StaffID value.ID `json:"staffId" format:"uuid" maxLength:"36"`
	Name    string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type PayJournalEntry struct {
	Account string       `json:"account" enum:"pay,employer_contributions,net_pay,income_tax,health,work,deductions,zakat"`
	Debit   value.Rupiah `json:"debit" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Credit  value.Rupiah `json:"credit" format:"int64" minimum:"0" maximum:"9007199254740991"`
}

type PayRun struct {
	PayRunSummary
	Slips    []PaySlip         `json:"slips" maxItems:"2000" doc:"By name."`
	Missing  []PayPerson       `json:"missing" maxItems:"2000" doc:"Worked here in the month and have no slip. Empty once submitted."`
	Journal  []PayJournalEntry `json:"journal" maxItems:"8" doc:"Debit equals credit."`
	OwnRun   bool              `json:"ownRun" doc:"The caller prepared it, so somebody else decides."`
	Followed bool              `json:"followed" doc:"A later month was built on it, so it cannot be voided."`
}

type PayRunDecision struct {
	Decision string `json:"decision" enum:"approved,returned,void"`
	Note     string `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"Needed unless the run is approved."`
}

type PayRunPayment struct {
	PaidOn value.Date `json:"paidOn" format:"date" maxLength:"10"`
}

type OwnPayslip struct {
	RunID  value.ID   `json:"runId" format:"uuid" maxLength:"36"`
	Month  string     `json:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" maxLength:"7"`
	PaidOn value.Date `json:"paidOn" format:"date" maxLength:"10"`
	Slip   PaySlip    `json:"slip"`
}

type OwnPayslips struct {
	Items []OwnPayslip `json:"items" maxItems:"120" doc:"The latest first."`
}

func each[A, B any](in []A, turn func(A) B) []B {
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = turn(a)
	}
	return out
}

// monthOf writes a first day as 2027-01.
func monthOf(first value.Date) string { return first.String()[:len("2027-01")] }

func componentBody(c domain.Component) PayComponent {
	return PayComponent{ID: c.ID, NewPayComponent: NewPayComponent{c.Name, c.Kind}, Archived: c.Archived, Version: c.Version}
}

func componentList(all []domain.Component) PayComponentList {
	return PayComponentList{Items: each(all, componentBody)}
}

func (f PaySetupForm) setup(staff value.ID) domain.Setup {
	out := domain.Setup{Staff: staff, Terms: domain.Terms(f.Terms), Amounts: make(map[value.ID]value.Rupiah, len(f.Amounts))}
	for _, a := range f.Amounts {
		out.Amounts[a.ComponentID] = a.Amount
	}
	if o := f.Opening; o != nil {
		out.OpeningYear, out.Opening = o.Year, domain.SoFar{Months: o.Months, Gross: o.Gross, Pension: o.Pension, Zakat: o.Zakat, Tax: o.Tax}
	}
	return out
}

func setupBody(p application.PaidPerson) PaySetup {
	out := PaySetup{StaffID: p.ID, Name: p.Name, Positions: p.Positions, Version: max(p.Setup.Version, 1)}
	if p.Setup.Version == 0 {
		return out
	}
	form := PaySetupForm{Terms: PayTerms(p.Setup.Terms), Amounts: []PayAmount{}}
	for id, amount := range p.Setup.Amounts {
		if amount > 0 {
			form.Amounts = append(form.Amounts, PayAmount{id, amount})
		}
	}
	if o := p.Setup.Opening; p.Setup.OpeningYear > 0 {
		form.Opening = &PayOpening{p.Setup.OpeningYear, o.Months, o.Gross, o.Pension, o.Zakat, o.Tax}
	}
	out.Setup = &form
	return out
}

func setupList(all []application.PaidPerson) PaySetupList {
	return PaySetupList{Items: each(all, setupBody)}
}

func ratesBody(b application.RateBook) PayRates {
	out := PayRates{
		National: each(b.National, func(r domain.NationalRate) NationalPayRate { return NationalPayRate(r) }),
		School: each(b.School, func(r domain.SchoolRates) SchoolPayRates {
			return SchoolPayRates{monthOf(r.From), SchoolPayRatesForm{r.Accident, r.PensionCeiling, r.MinimumWage, r.Source}, r.Version}
		}),
	}
	if w, h := b.Now.Work, b.Now.Health; w != nil && h != nil {
		out.Rules = &NationalPayRules{Accident: w.Accident, Death: w.Death, OldAge: PayShare(w.OldAge), Pension: PayShare(w.Pension), Health: PayShare(h.Share), HealthCeiling: h.Ceiling}
	}
	return out
}

func slipBody(s domain.Slip) PaySlip {
	out := PaySlip{StaffID: s.Staff, Terms: PayTerms(s.Terms), Final: s.Final, Earnings: s.Earnings, Wage: s.Wage, Employer: PayContributions(s.Employer), Worker: PayContributions(s.Worker),
		Deductions: s.Deductions, Zakat: s.Zakat, TaxGross: s.TaxGross, TaxRate: s.TaxRate, Tax: s.Tax, Net: s.Net,
		Lines: each(s.Lines, func(l domain.Line) PaySlipLine {
			return PaySlipLine{l.Component, l.Name, l.Kind, l.Quantity, l.Rate, l.Amount}
		})}
	if s.Year != nil {
		year := PayYearTax(*s.Year)
		out.Year = &year
	}
	return out
}

func runSummary(r application.RunSummary) PayRunSummary {
	out := PayRunSummary{ID: r.ID, Month: monthOf(r.Month), State: r.State, Note: r.Note, People: r.People, Net: r.Net, Tax: r.Tax, Contributions: r.Contributions, Version: r.Version}
	if !r.PaidOn.IsZero() {
		out.PaidOn = &r.PaidOn
	}
	return out
}

func runList(all []application.RunSummary) PayRunList {
	return PayRunList{Items: each(all, runSummary)}
}

func runBody(r application.RunView) PayRun {
	return PayRun{PayRunSummary: runSummary(r.RunSummary), OwnRun: r.OwnRun, Followed: r.Followed,
		Slips: each(r.Slips, func(s application.SlipView) PaySlip {
			out := slipBody(s.Slip)
			out.Name, out.NetLastMonth = s.Name, s.Before
			return out
		}),
		Missing: each(r.Missing, func(c application.Colleague) PayPerson { return PayPerson{c.ID, c.Name} }),
		Journal: each(r.Journal, func(e domain.Entry) PayJournalEntry { return PayJournalEntry(e) }),
	}
}

func ownPayslips(all []application.Payslip) OwnPayslips {
	return OwnPayslips{Items: each(all, func(p application.Payslip) OwnPayslip {
		return OwnPayslip{p.Run, monthOf(p.Month), p.PaidOn, slipBody(p.Slip)}
	})}
}
