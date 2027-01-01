package domain

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// How far a leave notice reaches (0037 BR-005, BR-007).
const (
	LeaveDaysBack    = 14
	LeaveDaysAhead   = 90
	longestLeave     = 31
	longestLeaveText = 500
)

var (
	ErrLeaveOff     = errors.New("attendance: leave notices are not switched on for this unit")
	ErrLeaveDays    = errors.New("attendance: leave days out of range")
	ErrLeaveKind    = errors.New("attendance: unknown kind of leave")
	ErrLeaveReason  = errors.New("attendance: leave reason missing or too long")
	ErrLeaveUnknown = errors.New("attendance: no such leave notice")
	ErrLeaveOver    = errors.New("attendance: the leave has already passed")
)

// Leave is a guardian's word that a child is sick or away. Nobody approves it; the teacher's mark decides (0037).
type Leave struct {
	ID, Student value.ID
	Kind        string // the mark it stands for: sakit or izin
	First, Last value.Date
	Reason      string
	SentAt      time.Time
	Cancelled   bool
}

// Check cleans the reason and refuses days out of reach of today.
func (l Leave) Check(today value.Date) (Leave, error) {
	if l.Kind != "sakit" && l.Kind != "izin" {
		return l, ErrLeaveKind
	}
	if l.Last.Before(l.First) || l.First.Before(today.AddDays(-LeaveDaysBack)) || l.First.After(today.AddDays(LeaveDaysAhead)) ||
		l.Last.After(l.First.AddDays(longestLeave-1)) {
		return l, ErrLeaveDays
	}
	l.Reason = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return -1
		}
		return r
	}, l.Reason))
	if l.Reason == "" || utf8.RuneCountInString(l.Reason) > longestLeaveText {
		return l, ErrLeaveReason
	}
	return l, nil
}

// Covers reports whether the notice counts on day.
func (l Leave) Covers(day value.Date) bool {
	return !l.Cancelled && !day.Before(l.First) && !day.After(l.Last)
}

// LeavesOn returns the notice that counts for each pupil on day. The notices come newest first, and the newest counts.
func LeavesOn(day value.Date, newestFirst []Leave) map[value.ID]Leave {
	out := map[value.ID]Leave{}
	for _, l := range newestFirst {
		if _, known := out[l.Student]; !known && l.Covers(day) {
			out[l.Student] = l
		}
	}
	return out
}

// Unexplained returns the recent days the child is recorded as absent without a word from this guardian.
func Unexplained(days []ChildDay, notices []Leave, today value.Date) []value.Date {
	out := []value.Date{}
	for _, day := range days {
		if day.Status != "alpa" || day.On.Before(today.AddDays(-LeaveDaysBack)) {
			continue
		}
		if !anyCovers(notices, day.On) {
			out = append(out, day.On)
		}
	}
	return out
}

func anyCovers(notices []Leave, day value.Date) bool {
	for _, l := range notices {
		if l.Covers(day) {
			return true
		}
	}
	return false
}

// ToCheck returns the days of the notice on which the register still calls the pupil absent without a word, as long as
// the register can be corrected.
func (l Leave) ToCheck(registers map[value.Date]*Revision, today value.Date) []value.Date {
	out := []value.Date{}
	for day := l.First; !day.After(l.Last); day = day.AddDays(1) {
		if r := registers[day]; r != nil && !r.Voided && !today.After(r.Deadline) && r.marks(l.Student, "alpa") {
			out = append(out, day)
		}
	}
	return out
}

func (r Revision) marks(student value.ID, status string) bool {
	for _, m := range r.Marks {
		if m.Student == student {
			return m.Status == status
		}
	}
	return false
}
