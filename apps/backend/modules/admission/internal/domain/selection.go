package domain

import (
	"cmp"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type SelectionStatus string

const (
	SelectionWaiting  SelectionStatus = "waiting"
	SelectionApproved SelectionStatus = "approved"
	SelectionRejected SelectionStatus = "rejected"
)

// Selection is one proposal to decide the ready applications of a wave.
type Selection struct {
	ID, Intake value.ID
	Status     SelectionStatus
	OfferUntil value.Date
	TieReason  string // why equal ranks were placed as they are
	Reason     string // why the proposal was turned down
	Proposed   Person
	Decided    *Person
	Version    int32
	Rows       []Row
	Reserves   int32 // reserves from earlier decisions, who stay ahead of these rows
	Stale      bool
}

// Row is the place of one application in a proposal.
type Row struct {
	Application value.ID
	Place       int32
	Result      Status // Offered or Reserve
	Version     int32  // the application's version when it was ranked
}

func compare(o Order) func(a, b Application) int {
	switch o {
	case ByAge:
		return func(a, b Application) int {
			switch {
			case a.Child.BirthDate.Before(b.Child.BirthDate):
				return -1
			case b.Child.BirthDate.Before(a.Child.BirthDate):
				return 1
			}
			return 0
		}
	case ByScore:
		return func(a, b Application) int { return cmp.Compare(*b.Score, *a.Score) }
	case ByNumber:
	}
	return func(a, b Application) int {
		return cmp.Or(a.AppliedAt().Compare(b.AppliedAt()), cmp.Compare(a.Number, b.Number))
	}
}

// Rank orders the ready applications of a wave and says who gets a seat (FR-005). An equal rank across the last seat
// needs placed, the equal applications in the order the operator decided.
func Rank(i Intake, all []Application, placed []value.ID) ([]Row, error) {
	ready := slices.DeleteFunc(slices.Clone(all), func(a Application) bool { return !a.Ready(i) })
	if len(ready) == 0 {
		return nil, ErrNothingReady
	}
	seats := int(max(0, i.Free()-i.Counts.Reserve))
	equal := compare(i.Order)
	slices.SortFunc(ready, func(a, b Application) int { return cmp.Or(equal(a, b), cmp.Compare(a.Number, b.Number)) })
	if seats > 0 && seats < len(ready) && equal(ready[seats-1], ready[seats]) == 0 {
		first, last := seats-1, seats
		for first > 0 && equal(ready[first-1], ready[first]) == 0 {
			first--
		}
		for last+1 < len(ready) && equal(ready[last], ready[last+1]) == 0 {
			last++
		}
		if err := settle(ready[first:last+1], placed); err != nil {
			return nil, err
		}
	} else if len(placed) > 0 {
		return nil, &FieldError{"body.tieOrder", "Tidak ada urutan yang sama di batas kursi"}
	}
	rows := make([]Row, len(ready))
	for n, a := range ready {
		rows[n] = Row{Application: a.ID, Place: int32(n + 1), Result: Reserve, Version: a.Version}
		if n < seats {
			rows[n].Result = Offered
		}
	}
	return rows, nil
}

// settle puts equal applications in the order placed names them. It needs each of them exactly once.
func settle(tied []Application, placed []value.ID) error {
	at := make(map[value.ID]int, len(placed))
	for n, id := range placed {
		at[id] = n
	}
	numbers := make([]int32, len(tied))
	complete := len(at) == len(tied) && len(placed) == len(tied)
	for n, a := range tied {
		numbers[n] = a.Number
		if _, ok := at[a.ID]; !ok {
			complete = false
		}
	}
	if !complete {
		return &TieError{Numbers: numbers}
	}
	slices.SortFunc(tied, func(a, b Application) int { return cmp.Compare(at[a.ID], at[b.ID]) })
	return nil
}

// Decide records the principal's answer (FR-006, BR-002).
func (s *Selection) Decide(by Person, approve bool, reason string) error {
	switch {
	case s.Status != SelectionWaiting:
		return ErrStale
	case s.Proposed.Account == by.Account || s.Proposed.Staff == by.Staff:
		return ErrSamePerson
	}
	s.Decided, s.Reason, s.Status = &by, reason, SelectionRejected
	if approve {
		if s.OfferUntil.Before(value.DayOf(by.At)) {
			return ErrOfferExpired
		}
		s.Status = SelectionApproved
	}
	return nil
}

// Fresh reports whether the proposal still matches the applications: the same ready ones, unchanged, and no fewer
// seats than it hands out.
func (s Selection) Fresh(i Intake, all []Application) error {
	now := make(map[value.ID]Application, len(all))
	ready := 0
	for _, a := range all {
		now[a.ID] = a
		if a.Ready(i) {
			ready++
		}
	}
	var offers int32
	for _, r := range s.Rows {
		a, ok := now[r.Application]
		if !ok || a.Version != r.Version || !a.Ready(i) {
			return ErrStale
		}
		if r.Result == Offered {
			offers++
		}
	}
	if i.Order != ByNumber && ready != len(s.Rows) || offers > max(0, i.Free()-i.Counts.Reserve) {
		return ErrStale
	}
	return nil
}
