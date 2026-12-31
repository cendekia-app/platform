package domain

import (
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrPending      = errors.New("attendance: a request for this register is waiting")
	ErrNotHeld      = errors.New("attendance: the register is not held")
	ErrWindowOpen   = errors.New("attendance: the register can still be corrected directly")
	ErrMakerChecker = errors.New("attendance: the maker cannot decide the request")
	ErrDecided      = errors.New("attendance: the request is already decided")
	ErrNoRequest    = errors.New("attendance: unknown correction request")
)

// Kinds of a correction request.
const (
	Amend  = "amend"  // a late correction of an accepted register
	Rebase = "rebase" // replace a held or voided register for today's roster of that day
	Void   = "void"   // set a held register aside
)

// Held reports whether an accepted register no longer fits the facts of its day.
func (r Revision) Held(f Facts) bool {
	return !r.Voided && (r.Basis != f.Basis() || f.Validate(r.Marks) != nil)
}

// SchoolDay is what one date says: whether the school was open and who was in which class.
type SchoolDay struct {
	Date        value.Date
	Semester    value.ID
	Open        bool
	Unconfirmed bool
	Rosters     map[value.ID][]value.ID // class to the pupils placed in it that day
}

// Facts are the facts of one class on the day.
func (s SchoolDay) Facts(class value.ID) Facts {
	return Facts{Class: class, Semester: s.Semester, Day: s.Date, Pupils: s.Rosters[class], Open: s.Open}
}

// ClassDate is one class on one school day.
type ClassDate struct {
	Class value.ID
	Day   value.Date
}

// Tally counts every pupil's school days, from the class each was in on each day. It is the one calculation behind the
// semester recap, the report card and the foundation's coverage. A day without a register,
// or with a voided one, is missing; a register whose facts changed is held. None of those is an absence.
func Tally(days []SchoolDay, latest map[ClassDate]*Revision) map[value.ID]Totals {
	out := map[value.ID]Totals{}
	closed := map[value.Date]SchoolDay{}
	for _, day := range days {
		if !day.Open {
			closed[day.Date] = day
			continue
		}
		for class, pupils := range day.Rosters {
			r := latest[ClassDate{class, day.Date}]
			held := r != nil && r.Held(day.Facts(class))
			var marks []Mark
			if r != nil && !r.Voided && !held {
				marks = r.Marks
			}
			for _, pupil := range pupils {
				t := out[pupil]
				t.Expected++
				switch i := slices.IndexFunc(marks, func(m Mark) bool { return m.Student == pupil }); {
				case held:
					t.Held++
				case i < 0:
					t.Missing++
				default:
					t.Add(marks[i : i+1])
				}
				out[pupil] = t
			}
		}
	}
	holdClosed(out, closed, latest)
	return out
}

// A register invalidated by a closure keeps its original pupils under review until a void removes the day.
func holdClosed(out map[value.ID]Totals, closed map[value.Date]SchoolDay, latest map[ClassDate]*Revision) {
	seen := map[value.Date]map[value.ID]bool{}
	for key, r := range latest {
		day, ok := closed[key.Day]
		if !ok || r == nil || r.Voided || r.Basis == day.Facts(key.Class).Basis() {
			continue
		}
		if seen[key.Day] == nil {
			seen[key.Day] = map[value.ID]bool{}
		}
		for _, mark := range r.Marks {
			if seen[key.Day][mark.Student] {
				continue
			}
			seen[key.Day][mark.Student] = true
			t := out[mark.Student]
			t.Expected++
			t.Held++
			out[mark.Student] = t
		}
	}
}

// Complete reports whether a pupil's totals are official: they had school days, and none is missing or held.
func (t Totals) Complete() bool { return t.Expected > 0 && t.Missing == 0 && t.Held == 0 }

// Fewest is the smallest number of pupil-days, and of pupils, a foundation figure may describe (0022 BR-007).
const Fewest = 5

// Coverage adds up a unit's month. It reports false when the figures describe too few pupils to leave the school.
func Coverage(pupils map[value.ID]Totals) (Totals, bool) {
	var sum Totals
	var recorded, missing, held int // pupils with at least one such day
	for _, t := range pupils {
		sum.Expected += t.Expected
		sum.Recorded += t.Recorded
		sum.Missing += t.Missing
		sum.Held += t.Held
		recorded += min(t.Recorded, 1)
		missing += min(t.Missing, 1)
		held += min(t.Held, 1)
	}
	tooFew := func(days, who int) bool { return days > 0 && (days < Fewest || who < Fewest) }
	shown := len(pupils) >= Fewest && !tooFew(sum.Recorded, recorded) && !tooFew(sum.Missing, missing) && !tooFew(sum.Held, held)
	return sum, shown
}
