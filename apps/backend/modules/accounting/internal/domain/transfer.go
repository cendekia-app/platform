package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TransferState tells who has to act: the receiver on Sent, the sender on Refused.
type TransferState string

const (
	Sent      TransferState = "sent"
	Received  TransferState = "received"
	Refused   TransferState = "refused"
	Cancelled TransferState = "cancelled"
)

// ContributionMonth is what a transfer pays for.
type ContributionMonth struct {
	Contribution value.ID
	Month        value.Date
}

// Purse is the money account and the fund a unit moves money on.
type Purse struct{ Account, Fund value.ID }

// TransferText is what the sender records.
type TransferText struct {
	To          value.ID
	Day         value.Date
	Amount      value.Rupiah
	Memo, Proof string
	Pays        *ContributionMonth
}

// Transfer is money from one unit of a foundation to another. Each unit keeps its own entry in its own books.
type Transfer struct {
	ID, From value.ID
	TransferText
	State      TransferState
	ReceivedOn *value.Date
	Reason     string
	// SentEntry and ReceivedEntry are the entries of the two units.
	SentEntry     value.ID
	ReceivedEntry *value.ID
	Version       int32
}

// Waits tells whether the unit has to do something about the transfer.
func (t Transfer) Waits(unit value.ID) bool {
	return t.State == Sent && t.To == unit || t.State == Refused && t.From == unit
}

// between is the entry of one side: money in on a debit, and against it the line for other units.
func between(c Chart, line Line, p Purse, amount value.Rupiah, day value.Date, memo, proof string) (EntryText, error) {
	if amount == 0 || amount > maxAmount || amount < -maxAmount {
		return EntryText{}, &FieldError{"body.amount", "Isi nominal"}
	}
	money, known := c.Account(p.Account)
	switch {
	case !known || money.Archived || money.Line != Cash:
		return EntryText{}, &FieldError{"body.accountId", "Pilih kas atau rekening yang masih dipakai"}
	case money.Locked:
		return EntryText{}, &FieldError{"body.accountId", "Uang tabungan murid tidak bisa dipakai untuk transfer"}
	}
	if f, known := c.Fund(p.Fund); !known || f.Archived {
		return EntryText{}, &FieldError{"body.fundId", "Pilih dana yang masih dipakai"}
	}
	against, ok := c.standing(line)
	if !ok {
		return EntryText{}, ErrNoUnitAccount
	}
	return EntryText{Day: day, Memo: memo, Proof: proof, Lines: []EntryLine{
		{Account: money.ID, Fund: p.Fund, Amount: amount}, {Account: against.ID, Fund: p.Fund, Amount: -amount},
	}}, nil
}

// standing finds the first account in use on a line.
func (c Chart) standing(line Line) (Account, bool) {
	for _, a := range c.Accounts {
		if a.Line == line && !a.Archived && !a.Locked {
			return a, true
		}
	}
	return Account{}, false
}

// Entry is what the sender's books record.
func (t TransferText) Entry(c Chart, from Purse) (EntryText, error) {
	if t.Amount < 0 {
		return EntryText{}, &FieldError{"body.amount", "Isi nominal"}
	}
	return between(c, ToUnits, from, -t.Amount, t.Day, t.Memo, t.Proof)
}

// Receive puts the money in the receiver's books.
func (t *Transfer) Receive(c Chart, into Purse, day value.Date) (EntryText, error) {
	if t.State != Sent {
		return EntryText{}, ErrTransferMoved
	}
	if day.Before(t.Day) {
		return EntryText{}, &FieldError{"body.day", "Tanggal sebelum uang dikirim"}
	}
	t.State, t.ReceivedOn, t.Reason = Received, &day, ""
	t.Version++
	return between(c, FromUnits, into, t.Amount, day, t.Memo, t.Proof)
}

// Refuse tells the sender that the money did not come, or not like this.
func (t *Transfer) Refuse(reason string) error {
	if t.State != Sent {
		return ErrTransferMoved
	}
	if t.Reason = strings.TrimSpace(reason); t.Reason == "" {
		return &FieldError{"body.reason", "Isi alasan"}
	}
	t.State = Refused
	t.Version++
	return nil
}

// TakeBack undoes what the unit did: the sender cancels, the receiver goes back to not having answered. It returns the entry of the
// unit that has to be cancelled, or nil.
func (t *Transfer) TakeBack(unit value.ID) (*value.ID, error) {
	var entry *value.ID
	switch {
	case unit == t.From && (t.State == Sent || t.State == Refused):
		entry, t.State = &t.SentEntry, Cancelled
	case unit == t.To && t.State == Received:
		entry, t.State, t.ReceivedOn, t.ReceivedEntry = t.ReceivedEntry, Sent, nil, nil
	case unit == t.To && t.State == Refused:
		t.State, t.Reason = Sent, ""
	default:
		return nil, ErrTransferMoved
	}
	t.Version++
	return entry, nil
}

// Same tells whether the transfer was recorded from this text.
func (t Transfer) Same(x TransferText) bool {
	pays := (t.Pays == nil) == (x.Pays == nil) && (t.Pays == nil || *t.Pays == *x.Pays)
	return pays && t.To == x.To && t.Day == x.Day && t.Amount == x.Amount && t.Memo == strings.TrimSpace(x.Memo) && t.Proof == strings.TrimSpace(x.Proof)
}
