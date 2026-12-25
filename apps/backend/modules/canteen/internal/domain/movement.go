package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// What a movement does with pocket money.
const (
	Deposit      = "deposit"
	Allowance    = "allowance" // cash the pupil may use, so it counts for the limit
	Need         = "need"
	Returned     = "returned"
	Sale         = "sale"
	Refund       = "refund"
	StallPayment = "stall_payment"
	Handover     = "handover"
	FromBank     = "from_bank"
	ToBank       = "to_bank"
)

// Where money comes from or goes to.
const (
	Cash = "cash"
	Bank = "bank"
)

type (
	// Movement is money that moved between two accounts, and why.
	Movement struct {
		ID, Journal          value.ID
		Kind                 string
		Student, Stall, From *value.ID
		Via                  string
		Amount               value.Rupiah
		Counted              value.Rupiah // the part that uses the limit of Day
		Note                 string
		RefundOf             *value.ID
		Day                  value.Date
		Late                 bool
		Key                  string
		Staff, Account       value.ID // who recorded it, as staff and as an account
		At                   time.Time
		Lines                []Line
	}
	// Line is one thing that was bought, with the name and price of that moment. An amount off the menu has no item and no name.
	Line struct {
		Item     *value.ID
		Name     string
		Price    value.Rupiah
		Quantity int32
		Learning bool
	}
)

// Between names the account a movement debits and the one it credits. The school has one bank account for pocket money, held
// under the unit's own ID.
func (m Movement) Between(unit value.ID) (debit, credit ledger.AccountSpec) {
	cash := ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: m.Staff}
	bank := ledger.AccountSpec{Kind: ledger.KindBank, Holder: ledger.HolderBankAccount, HolderID: unit}
	pocket := ledger.AccountSpec{Kind: ledger.KindPocketMoney, Holder: ledger.HolderStudent, HolderID: of(m.Student)}
	owed := ledger.AccountSpec{Kind: ledger.KindPayableRecipient, Holder: ledger.HolderRecipient, HolderID: of(m.Stall)}
	pot := cash
	if m.Via == Bank {
		pot = bank
	}
	switch m.Kind {
	case Deposit:
		return pot, pocket
	case Allowance, Need, Returned:
		return pocket, pot
	case Sale:
		return pocket, owed
	case Refund:
		return owed, pocket
	case StallPayment:
		return owed, pot
	case Handover:
		return cash, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: of(m.From)}
	case FromBank:
		return cash, bank
	case ToBank:
		return bank, cash
	}
	return ledger.AccountSpec{}, ledger.AccountSpec{}
}

func of(id *value.ID) value.ID {
	if id == nil {
		return value.ID{}
	}
	return *id
}

// Source is the ledger's name for a movement.
func (m Movement) Source() ledger.Source {
	switch m.Kind {
	case Deposit:
		return ledger.SourcePocketDeposit
	case Allowance, Need, Returned:
		return ledger.SourcePocketPayout
	case Sale:
		return ledger.SourcePocketSale
	case Refund:
		return ledger.SourcePocketRefund
	case StallPayment:
		return ledger.SourceStallPayment
	}
	return ledger.SourcePocketTransfer
}

// SameAs reports whether a repeated request asks for what was recorded before.
func (m Movement) SameAs(o Movement) bool {
	if m.Kind != o.Kind || of(m.Student) != of(o.Student) || of(m.Stall) != of(o.Stall) || of(m.From) != of(o.From) ||
		m.Via != o.Via || m.Amount != o.Amount || m.Note != o.Note || m.Staff != o.Staff || m.Late != o.Late || len(m.Lines) != len(o.Lines) {
		return false
	}
	for i, l := range m.Lines {
		if of(l.Item) != of(o.Lines[i].Item) || l.Quantity != o.Lines[i].Quantity || l.Price != o.Lines[i].Price {
			return false
		}
	}
	return true
}

// Refund takes a purchase back. The limit of the day it was bought on gets the money back too.
func (m Movement) Refund() Movement {
	return Movement{ID: value.NewID(), Kind: Refund, Student: m.Student, Stall: m.Stall, Amount: m.Amount, Counted: m.Counted, RefundOf: &m.ID, Day: m.Day}
}

// Correctable reports whether a wrong record is reversed on request. A purchase is taken back by its cashier instead.
func (m Movement) Correctable() bool { return m.Kind != Sale && m.Kind != Refund }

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
