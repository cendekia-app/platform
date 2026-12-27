package domain

import "slices"

// Kind is one of the five classes of accounts.
type Kind string

const (
	Asset     Kind = "asset"
	Liability Kind = "liability"
	Equity    Kind = "equity"
	Income    Kind = "income"
	Expense   Kind = "expense"
)

// Flow is a line of the cash flow statement.
type Flow string

const (
	FromPupils     Flow = "pupils"
	FromDonors     Flow = "donors"
	FromReturns    Flow = "returns"
	FromOther      Flow = "other"
	ToStaff        Flow = "staff"
	ToSuppliers    Flow = "suppliers"
	ForInterest    Flow = "interest"
	ForSavings     Flow = "savings"
	ForAssets      Flow = "assets"
	ForInvestments Flow = "investments"
	ForLoans       Flow = "loans"
	BetweenUnits   Flow = "units"
)

// Line is where an account appears in the statements. It fixes the kind of the account and what a cash movement against it
// means, so an account that a school adds needs nothing else.
type Line string

const (
	Cash            Line = "cash"
	Receivable      Line = "receivable"
	ShortInvestment Line = "short_investment"
	OtherCurrent    Line = "other_current"
	Investment      Line = "investment"
	Fixed           Line = "fixed"
	Payable         Line = "payable"
	Deferred        Line = "deferred"
	Savings         Line = "savings"
	LongPayable     Line = "long_payable"
	Benefits        Line = "benefits"
	Opening         Line = "opening"
	Release         Line = "release"
	Donation        Line = "donation"
	Service         Line = "service"
	InvestmentGain  Line = "investment_income"
	OtherIncome     Line = "other_income"
	FromUnits       Line = "from_units" // other units of the same foundation (0054)
	Salaries        Line = "salaries"
	Professional    Line = "professional"
	Administrative  Line = "administrative"
	Depreciation    Line = "depreciation"
	Interest        Line = "interest"
	OtherExpense    Line = "other_expense"
	ToUnits         Line = "to_units"
)

// ReportLine describes a Line.
type ReportLine struct {
	Line Line
	Kind Kind
	Flow Flow
}

// ReportLines are all lines in the order of the statements.
func ReportLines() []ReportLine {
	return []ReportLine{
		{Cash, Asset, ""},
		{Receivable, Asset, FromPupils},
		{ShortInvestment, Asset, ForInvestments},
		{OtherCurrent, Asset, ToSuppliers},
		{Investment, Asset, ForInvestments},
		{Fixed, Asset, ForAssets},
		{Payable, Liability, ToSuppliers},
		{Deferred, Liability, FromPupils},
		{Savings, Liability, ForSavings},
		{LongPayable, Liability, ForLoans},
		{Benefits, Liability, ToStaff},
		{Opening, Equity, FromOther},
		{Release, Equity, FromOther},
		{Donation, Income, FromDonors},
		{Service, Income, FromPupils},
		{InvestmentGain, Income, FromReturns},
		{OtherIncome, Income, FromOther},
		{FromUnits, Income, BetweenUnits},
		{Salaries, Expense, ToStaff},
		{Professional, Expense, ToSuppliers},
		{Administrative, Expense, ToSuppliers},
		{Depreciation, Expense, ToSuppliers},
		{Interest, Expense, ForInterest},
		{OtherExpense, Expense, ToSuppliers},
		{ToUnits, Expense, BetweenUnits},
	}
}

var reportLines = func() map[Line]ReportLine {
	out := map[Line]ReportLine{}
	for _, l := range ReportLines() {
		out[l.Line] = l
	}
	return out
}()

// Kind of the accounts on this line. Empty for an unknown line.
func (l Line) Kind() Kind { return reportLines[l].Kind }

// Debit tells whether the balance grows by a debit.
func (k Kind) Debit() bool { return k == Asset || k == Expense }

// Planned tells whether a budget has an amount for the kind.
func (k Kind) Planned() bool { return k == Income || k == Expense }

// counted tells whether other figures are worked out from the line: cash flows, net assets, and what units paid each other. Moving a
// used account there or away would change months that are closed.
func (l Line) counted() bool {
	return slices.Contains([]Line{Cash, Opening, Release, FromUnits, ToUnits}, l)
}
