package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Allowance is what one group of borrowers may take.
type Allowance struct{ Books, Days, Renewals int32 }

// Rules are the school's own lending rules. The rules a school starts with count as version 1.
type Rules struct {
	Pupils, Staff Allowance
	Version       int32
}

// StartingRules apply until a school saves its own (BR-003).
func StartingRules() Rules {
	return Rules{Pupils: Allowance{Books: 2, Days: 7, Renewals: 1}, Staff: Allowance{Books: 5, Days: 14, Renewals: 1}, Version: 1}
}

// Borrower is a pupil or a member of staff; exactly one of the two is set.
type Borrower struct{ Student, Staff value.ID }

// For picks the allowance of a borrower.
func (r Rules) For(b Borrower) Allowance {
	if b.Staff != (value.ID{}) {
		return r.Staff
	}
	return r.Pupils
}

// How a loan ended.
const (
	Returned  = "returned"
	EndedLost = "lost"
)

// Loan is a copy that somebody took.
type Loan struct {
	ID, Copy, Book    value.ID
	Borrower          Borrower
	BorrowedOn, DueOn value.Date
	Renewals          int32
	LentBy            value.ID
	EndedAt           time.Time // zero while the book is out
	Outcome           string
	Version           int32
}

// LateDays counts the days after the due date (BR-002).
func (l Loan) LateDays(on value.Date) int32 {
	if !on.After(l.DueOn) {
		return 0
	}
	return int32(on.MidnightUTC().Sub(l.DueOn.MidnightUTC()) / (24 * time.Hour)) //nolint:gosec // days between two dates fit
}

// Standing is what counts when somebody wants another book.
type Standing struct{ Out, Late int32 }

// Stand counts open loans on a day.
func Stand(open []Loan, on value.Date) Standing {
	s := Standing{}
	for _, l := range open {
		s.Out++
		if l.LateDays(on) > 0 {
			s.Late++
		}
	}
	return s
}

// MayBorrow refuses somebody with a late book or without room for another one. A librarian may decide otherwise.
func (a Allowance) MayBorrow(s Standing) error {
	if s.Late > 0 {
		return ErrHasLateBook
	}
	if s.Out >= a.Books {
		return ErrLimit
	}
	return nil
}

// farthest is how far ahead a due date may lie: a textbook is lent for a school year.
const farthest = 400

// Due is the last day of a new loan: the chosen day, or the one that follows from the rules.
func (a Allowance) Due(today, chosen value.Date) (value.Date, error) {
	if chosen.IsZero() {
		return today.AddDays(int(a.Days)), nil
	}
	if chosen.Before(today) || chosen.After(today.AddDays(farthest)) {
		return chosen, &FieldError{"body.dueOn", "Pilih tanggal mulai hari ini, paling lama satu tahun"}
	}
	return chosen, nil
}

// Renew extends a loan by the days of the rules, counted from today. It never shortens one.
func (l Loan) Renew(a Allowance, today value.Date) (Loan, error) {
	next := today.AddDays(int(a.Days))
	if l.Outcome != "" || l.LateDays(today) > 0 || l.Renewals >= a.Renewals || !next.After(l.DueOn) {
		return l, ErrNoRenewal
	}
	l.DueOn, l.Renewals = next, l.Renewals+1
	return l, nil
}
