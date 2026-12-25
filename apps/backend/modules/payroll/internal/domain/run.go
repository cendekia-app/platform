package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// States of a run.
const (
	Draft     = "draft"
	Submitted = "submitted"
	Approved  = "approved"
	Paid      = "paid"
	Void      = "void"
)

// Returned is a decision that sends a submitted run back to draft.
const Returned = "returned"

// Run is the pay of one month.
type Run struct {
	ID                                value.ID
	Month                             value.Date // its first day
	State                             string
	CreatedBy, SubmittedBy, DecidedBy value.ID // accounts
	Note                              string   // why it was returned or voided
	PaidOn                            value.Date
	Version                           int32
}

// Closed reports whether the month is finished: later months may build on it.
func (r Run) Closed() bool { return r.State == Approved || r.State == Paid }

// LastDay is the last day of the month.
func LastDay(month value.Date) value.Date {
	return value.DateFromUTC(month.MidnightUTC().AddDate(0, 1, -1))
}

// Follows checks a new month against the runs that stand (BR-003).
func Follows(month value.Date, standing []Run) error {
	for _, r := range standing {
		switch {
		case r.Month == month:
			return ErrMonthExists
		case r.Month.After(month), r.Month.MidnightUTC().Year() == month.MidnightUTC().Year() && !r.Closed():
			return ErrMonthOrder
		}
	}
	return nil
}

// Submit hands a draft to the approver.
func (r Run) Submit(slips []Slip, by value.ID) (Run, error) {
	if r.State != Draft {
		return r, ErrClosed
	}
	if len(slips) == 0 {
		return r, ErrNobody
	}
	for _, s := range slips {
		if s.Net < 0 {
			return r, ErrNegativeNet
		}
	}
	r.State, r.SubmittedBy, r.Note = Submitted, by, ""
	return r, nil
}

// Decide approves a submitted run, returns it with a note, or voids an approved run that nobody was paid from.
func (r Run) Decide(to, note string, by value.ID) (Run, error) {
	from := Submitted
	if to == Void {
		from = Approved
	}
	if r.State != from {
		return r, ErrClosed
	}
	if note = strings.TrimSpace(note); note == "" && to != Approved {
		return r, &FieldError{"body.note", "Tulis alasannya"}
	}
	if to != Returned && (by == r.CreatedBy || by == r.SubmittedBy) {
		return r, ErrOwnRun
	}
	r.State, r.DecidedBy, r.Note = to, by, note
	if to == Returned {
		r.State, r.SubmittedBy, r.DecidedBy = Draft, value.ID{}, value.ID{}
	}
	return r, nil
}

// Pay records the day the money left.
func (r Run) Pay(on, today value.Date) (Run, error) {
	if r.State != Approved {
		return r, ErrClosed
	}
	if on.After(today) || on.Before(r.Month) {
		return r, &FieldError{"body.paidOn", "Isi tanggal antara awal bulan gaji ini dan hari ini"}
	}
	r.State, r.PaidOn = Paid, on
	return r, nil
}

// Entry is one line of the journal of a run.
type Entry struct {
	Account       string
	Debit, Credit value.Rupiah
}

// Journal adds up the slips for the books (FR-018). Debit always equals credit.
func Journal(slips []Slip) []Entry {
	var pay, premiums, net, tax, health, work, deductions, zakat value.Rupiah
	for _, s := range slips {
		pay += s.Earnings
		premiums += s.Employer.Sum()
		net += s.Net
		tax += s.Tax
		health += s.Employer.Health + s.Worker.Health
		work += s.Employer.Work() + s.Worker.Work()
		deductions += s.Deductions
		zakat += s.Zakat
	}
	out := []Entry{{"pay", pay, 0}, {"employer_contributions", premiums, 0}, {"net_pay", 0, net}, {"income_tax", 0, tax},
		{"health", 0, health}, {"work", 0, work}, {"deductions", 0, deductions}, {"zakat", 0, zakat}}
	for i, e := range out {
		if e.Credit < 0 { // more tax given back than withheld
			out[i].Debit, out[i].Credit = -e.Credit, 0
		}
	}
	return out
}
