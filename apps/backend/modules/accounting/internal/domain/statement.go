package domain

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Movement is what one or more entries of a day did to an account. MovesCash marks entries that touched cash or a bank.
type Movement struct {
	Day           value.Date
	Account, Fund value.ID
	Amount        value.Rupiah
	MovesCash     bool
}

// Columns are net assets without and with a restriction from the giver.
type Columns struct{ Free, Restricted value.Rupiah }

func (c Columns) plus(o Columns) Columns {
	return Columns{c.Free + o.Free, c.Restricted + o.Restricted}
}

// Balance is an account at the start and at the end of a period, on its normal side. Income and expenses count from the start of
// the year.
type Balance struct{ Start, End value.Rupiah }

// Statement holds the four statements of one period. Amounts are on the normal side of their line.
type Statement struct {
	year     value.Date
	From, To value.Date
	// Position has the assets and liabilities at the end.
	Position map[Line]value.Rupiah
	// Activities has income and expenses. Every expense is free, because paying it releases the restriction.
	Activities map[Line]Columns
	// Start and End are net assets.
	Start, End Columns
	// Released moved from restricted to free net assets.
	Released value.Rupiah
	// Adjusted is what was added to the opening net assets during the period.
	Adjusted Columns
	Flows    map[Flow]value.Rupiah
	// CashStart and CashEnd differ by the sum of Flows.
	CashStart, CashEnd value.Rupiah
	Accounts           map[value.ID]Balance
}

// Prepare works the statements out of every movement up to the end of the period. The year of the books starts on year.
func Prepare(c Chart, moves []Movement, year, from, to value.Date) Statement {
	s := Statement{
		year: year, From: from, To: to, Position: map[Line]value.Rupiah{}, Activities: map[Line]Columns{}, Flows: map[Flow]value.Rupiah{}, Accounts: map[value.ID]Balance{},
	}
	accounts, restricted := map[value.ID]Account{}, map[value.ID]bool{}
	for _, a := range c.Accounts {
		accounts[a.ID] = a
	}
	for _, f := range c.Funds {
		restricted[f.ID] = f.Restricted
	}
	for _, m := range moves {
		if !m.Day.After(to) {
			s.add(m, accounts[m.Account].Line, restricted[m.Fund])
		}
	}
	return s
}

func (s *Statement) add(m Movement, line Line, restricted bool) {
	kind, before := line.Kind(), m.Day.Before(s.From)
	normal := m.Amount
	if !kind.Debit() {
		normal = -normal
	}
	if !kind.Planned() || !m.Day.Before(s.year) {
		s.balance(m.Account, normal, before)
	}
	switch kind {
	case Asset, Liability:
		s.Position[line] += normal
	case Equity, Income, Expense:
		s.netAssets(line, m.Amount, restricted, before)
	}
	if line == Cash {
		s.CashEnd += m.Amount
		if before {
			s.CashStart += m.Amount
		}
	} else if m.MovesCash && !before {
		s.Flows[reportLines[line].Flow] -= m.Amount
	}
}

func (s *Statement) balance(account value.ID, normal value.Rupiah, before bool) {
	b := s.Accounts[account]
	b.End += normal
	if before {
		b.Start += normal
	}
	s.Accounts[account] = b
}

func (s *Statement) netAssets(line Line, debit value.Rupiah, restricted, before bool) {
	change := Columns{Free: -debit}
	// Paying for something from a restricted fund fulfils the restriction (BR-003).
	if restricted && line.Kind() != Expense {
		change = Columns{Restricted: -debit}
	}
	released := value.Rupiah(0)
	if restricted && (line.Kind() == Expense || line == Release) {
		released = debit
	}
	if restricted && line.Kind() == Expense {
		change = change.plus(Columns{Free: released, Restricted: -released})
	}
	s.End = s.End.plus(change)
	if before {
		s.Start = s.Start.plus(change)
		return
	}
	s.Released += released
	switch line.Kind() {
	case Income:
		s.Activities[line] = s.Activities[line].plus(change)
	case Expense:
		s.Activities[line] = s.Activities[line].plus(Columns{Free: debit})
	case Equity:
		if line == Opening {
			s.Adjusted = s.Adjusted.plus(change)
		}
	case Asset, Liability:
	}
}

// Actual sums the income and expense accounts of a period for the comparison with a budget.
func (s Statement) Actual(account value.ID) value.Rupiah {
	b := s.Accounts[account]
	return b.End - b.Start
}
