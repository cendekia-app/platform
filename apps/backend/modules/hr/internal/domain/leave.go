package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Annual is the one kind of leave with a limit.
const Annual = "annual"

// States of a request for leave.
const (
	Requested = "requested"
	Approved  = "approved"
	Declined  = "declined"
	Revoked   = "revoked"   // approved first, taken back later
	Withdrawn = "withdrawn" // by who asked, before a decision
)

// Leave is one request, from its first to its last day.
type Leave struct {
	ID, Staff          value.ID
	Kind               string
	StartsOn, EndsOn   value.Date
	Days               int32 // on which the school is open
	Reason, Substitute string
	State              string
	RequestedBy        value.ID // account
	DecidedBy          value.ID // account, zero until a decision
	Note               string
	Version            int32
}

// The days around today for which leave can be asked, and the longest one: maternity leave with its extension fits.
const (
	earliestDays = 90
	latestDays   = 366
	longestDays  = 190
)

// Clean trims the texts and checks the days.
func (l Leave) Clean(today value.Date) (Leave, error) {
	l.Reason, l.Substitute = strings.TrimSpace(l.Reason), strings.TrimSpace(l.Substitute)
	switch {
	case l.EndsOn.Before(l.StartsOn):
		return l, &FieldError{"body.endsOn", "Hari terakhir harus setelah hari pertama"}
	case l.StartsOn.Before(today.AddDays(-earliestDays)) || l.StartsOn.After(today.AddDays(latestDays)):
		return l, &FieldError{"body.startsOn", "Pilih hari antara 3 bulan lalu dan setahun ke depan"}
	case daysFrom(l.StartsOn, l.EndsOn) > longestDays:
		return l, &FieldError{"body.endsOn", "Satu pengajuan paling lama 6 bulan"}
	case l.Reason == "":
		return l, &FieldError{"body.reason", "Isi alasannya"}
	}
	return l, nil
}

// Stands tells whether the request holds its days: it waits, or it was approved.
func (l Leave) Stands() bool { return l.State == Requested || l.State == Approved }

// Decide answers a request, or takes an approval back. A refusal needs a reason.
func (l Leave) Decide(state, note string, by value.ID) (Leave, error) {
	from := Requested
	if state == Revoked {
		from = Approved
	}
	if l.State != from {
		return l, ErrDecided
	}
	note = strings.TrimSpace(note)
	if note == "" && state != Approved {
		return l, &FieldError{"body.note", "Isi alasannya"}
	}
	l.State, l.Note, l.DecidedBy = state, note, by
	return l, nil
}

// LeaveRules is what the school grants. Version starts at 1 with the rules every school begins with.
type LeaveRules struct {
	AnnualDays  int32
	AfterMonths int32 // after the first day of work
	Version     int32
}

// StartingRules are the least the law asks for (BR-001).
func StartingRules() LeaveRules { return LeaveRules{AnnualDays: 12, AfterMonths: 12, Version: 1} }

// Allowance is the annual leave of one person in one year.
type Allowance struct {
	Year       int32
	Days, Used int32
	From       value.Date // the first day it may be taken, zero when nothing holds it back
}

// Left is never negative, also when the school grants fewer days than were taken already.
func (a Allowance) Left() int32 { return max(a.Days-a.Used, 0) }

func yearOf(d value.Date) int32 { return int32(d.MidnightUTC().Year()) } //nolint:gosec // a year is small

// Allowance adds up the annual leave that stands and starts in the year of a day.
func (r LeaveRules) Allowance(e Employment, leaves []Leave, on value.Date) Allowance {
	out := Allowance{Year: yearOf(on), Days: r.AnnualDays}
	if !e.JoinedOn.IsZero() {
		out.From = monthsOn(e.JoinedOn, int(r.AfterMonths))
	}
	for _, l := range leaves {
		if l.Kind == Annual && l.Stands() && yearOf(l.StartsOn) == out.Year {
			out.Used += l.Days
		}
	}
	return out
}

// Fits refuses leave on days that other leave of the same person holds, and annual leave beyond the allowance.
func (l Leave) Fits(others []Leave, a Allowance) error {
	for _, o := range others {
		if o.Stands() && !o.EndsOn.Before(l.StartsOn) && !l.EndsOn.Before(o.StartsOn) {
			return ErrLeaveOverlap
		}
	}
	switch {
	case l.Days == 0:
		return ErrNoOpenDay
	case l.Kind != Annual:
		return nil
	case !a.From.IsZero() && l.StartsOn.Before(a.From):
		return &FieldError{"body.startsOn", "Masa kerja belum cukup untuk cuti tahunan"}
	case l.Days > a.Left():
		return ErrAllowance
	}
	return nil
}
