// Package domain holds the rules of a cooperative: what moves money and goods, and how a profit is divided (spec 0071).
package domain

import (
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// What a movement does.
const (
	Entry      = "entry" // the saving somebody joins with; it stays until they leave
	Regular    = "regular"
	Voluntary  = "voluntary"
	Withdrawal = "withdrawal"
	Leaving    = "leaving"
	Goods      = "goods"
	Count      = "count"
	Sale       = "sale"
	Return     = "return"
	Expense    = "expense"
	Income     = "income"
	FundUse    = "fund_use"
	Profit     = "profit"
	Handover   = "handover"
	FromBank   = "from_bank"
	ToBank     = "to_bank"
)

// Where money comes from or goes to.
const (
	Cash = "cash"
	Bank = "bank"
)

type (
	// Movement is money or goods of the cooperative that moved, and why.
	Movement struct {
		ID                          value.ID
		Journal                     *value.ID // none when nothing of worth moved
		Kind                        string
		Member, Student, From, Fund *value.ID
		Order, ReturnOf             *value.ID
		Via                         string
		Amount                      value.Rupiah
		Note                        string
		Day                         value.Date
		Key                         string
		Place                       int16    // in a request that records several
		Staff, Account              value.ID // who recorded it, as staff and as an account
		At                          time.Time
		Lines                       []Line
		Counted                     []Pick  // Original quantities, including items that needed no adjustment.
		Saved                       Savings // what a member gets back when leaving
		Shares, Funds               map[value.ID]value.Rupiah
	}
	// Line is goods that moved: onto the shelf with a plus, off it with a minus. Cost has the same sign.
	Line struct {
		Variant  value.ID
		Name     string
		Price    value.Rupiah // of one piece
		Quantity int32
		Cost     value.Rupiah // of all of them
	}
	// Savings are what one member saved.
	Savings struct{ Entry, Regular, Voluntary value.Rupiah }
	// Leg is one side of a journal: a plus debits the account.
	Leg struct {
		Account ledger.AccountSpec
		Amount  value.Rupiah
	}
)

func (s Savings) Total() value.Rupiah { return s.Entry + s.Regular + s.Voluntary }

// Cost is what the goods of a movement were bought for, with the sign of the shelf.
func (m Movement) Cost() value.Rupiah {
	var sum value.Rupiah
	for _, l := range m.Lines {
		sum += l.Cost
	}
	return sum
}

func of(id *value.ID) value.ID {
	if id == nil {
		return value.ID{}
	}
	return *id
}

func account(kind ledger.Kind, holder ledger.HolderKind, id value.ID) ledger.AccountSpec {
	return ledger.AccountSpec{Kind: kind, Holder: holder, HolderID: id}
}

func saved(kind ledger.Kind, member value.ID) ledger.AccountSpec {
	return account(kind, ledger.HolderMember, member)
}

func fund(id value.ID) ledger.AccountSpec {
	return account(ledger.KindCoopFund, ledger.HolderRecipient, id)
}

var (
	shelf  = account(ledger.KindCoopStock, ledger.HolderUnit, value.ID{})
	result = account(ledger.KindCoopResult, ledger.HolderUnit, value.ID{})
)

// savings are the accounts a saving of each kind raises.
var savings = map[string]ledger.Kind{Entry: ledger.KindCoopEntry, Regular: ledger.KindCoopRegular, Voluntary: ledger.KindCoopVoluntary}

// Legs are the journal of a movement, balanced and without a zero. The cooperative has one bank account, held under the unit's
// own ID.
func (m Movement) Legs(unit value.ID) []Leg {
	cash := account(ledger.KindCustodyCash, ledger.HolderStaff, m.Staff)
	bank := account(ledger.KindBank, ledger.HolderBankAccount, unit)
	pot := cash
	if m.Via == Bank {
		pot = bank
	}
	move := func(to, from ledger.AccountSpec) []Leg { return []Leg{{to, m.Amount}, {from, -m.Amount}} }
	switch m.Kind {
	case Entry, Regular, Voluntary:
		return move(pot, saved(savings[m.Kind], of(m.Member)))
	case Withdrawal:
		return move(saved(ledger.KindCoopVoluntary, of(m.Member)), pot)
	case Leaving:
		return some(Leg{saved(ledger.KindCoopEntry, of(m.Member)), m.Saved.Entry}, Leg{saved(ledger.KindCoopRegular, of(m.Member)), m.Saved.Regular},
			Leg{saved(ledger.KindCoopVoluntary, of(m.Member)), m.Saved.Voluntary}, Leg{pot, -m.Amount})
	case Expense:
		return move(result, pot)
	case Income:
		return move(pot, result)
	case FundUse:
		return move(fund(of(m.Fund)), pot)
	case Handover:
		return move(cash, account(ledger.KindCustodyCash, ledger.HolderStaff, of(m.From)))
	case FromBank:
		return move(cash, bank)
	case ToBank:
		return move(bank, cash)
	case Profit:
		return m.division()
	}
	return m.goods(pot)
}

// goods books what moved on the shelf at cost, and what a sale earned or a return gave back.
func (m Movement) goods(pot ledger.AccountSpec) []Leg {
	paid := map[string]value.Rupiah{Sale: m.Amount, Return: -m.Amount}[m.Kind]
	if m.Kind == Goods {
		return []Leg{{shelf, m.Amount}, {pot, -m.Amount}}
	}
	return some(Leg{pot, paid}, Leg{shelf, m.Cost()}, Leg{result, -paid - m.Cost()})
}

func some(legs ...Leg) []Leg {
	out := legs[:0]
	for _, l := range legs {
		if l.Amount != 0 {
			out = append(out, l)
		}
	}
	return out
}

func (m Movement) division() []Leg {
	legs := make([]Leg, 0, 1+len(m.Shares)+len(m.Funds))
	legs = append(legs, Leg{result, m.Amount})
	for id, x := range m.Shares {
		legs = append(legs, Leg{saved(ledger.KindCoopVoluntary, id), -x})
	}
	for id, x := range m.Funds {
		legs = append(legs, Leg{fund(id), -x})
	}
	return some(legs...)
}

var sources = map[string]ledger.Source{
	Entry: ledger.SourceCoopSaving, Regular: ledger.SourceCoopSaving, Voluntary: ledger.SourceCoopSaving, Withdrawal: ledger.SourceCoopWithdrawal, Leaving: ledger.SourceCoopLeaving,
	Goods: ledger.SourceCoopGoods, Count: ledger.SourceCoopCount, Sale: ledger.SourceCoopSale, Return: ledger.SourceCoopReturn, Expense: ledger.SourceCoopExpense,
	Income: ledger.SourceCoopIncome, FundUse: ledger.SourceCoopFundUse, Profit: ledger.SourceCoopProfit, Handover: ledger.SourceCoopTransfer, FromBank: ledger.SourceCoopTransfer, ToBank: ledger.SourceCoopTransfer,
}

// Source is the ledger's name for a movement.
func (m Movement) Source() ledger.Source { return sources[m.Kind] }

// Correctable reports whether a wrong record is reversed on request. A sale is returned and a count is counted again.
func (m Movement) Correctable() bool {
	switch m.Kind {
	case Entry, Regular, Voluntary, Withdrawal, Goods, Expense, Income, FundUse, Handover, FromBank, ToBank:
		return true
	}
	return false
}

// SameAs reports whether a repeated request asks for what was recorded before.
func (m Movement) SameAs(o Movement) bool {
	return m.Kind == o.Kind && m.Amount == o.Amount && m.Via == o.Via && m.Note == o.Note && m.Staff == o.Staff && m.aboutSame(o) &&
		slices.EqualFunc(m.Lines, o.Lines, func(a, b Line) bool { return a.Variant == b.Variant && a.Quantity == b.Quantity && a.Cost == b.Cost })
}

func (m Movement) aboutSame(o Movement) bool {
	return of(m.Member) == of(o.Member) && of(m.From) == of(o.From) && of(m.Fund) == of(o.Fund)
}

// What became of a request to correct a movement.
const (
	Asked    = "asked"
	Approved = "approved"
	Refused  = "refused"
)

// Correction asks for a movement to be reversed.
type Correction struct {
	ID, Movement value.ID
	Reason       string
	RequestedBy  value.ID
	RequestedAt  time.Time
	State        string
	DecidedBy    *value.ID
	DecidedAt    *time.Time
}
