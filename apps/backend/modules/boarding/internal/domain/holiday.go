package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// GoingHome is the kind of a leave that belongs to a holiday. The school let everybody go, so nobody approves it.
const GoingHome = "holiday"

const (
	holidayDaysAhead = 400
	holidayDaysLong  = 120
)

// Holiday is a time in which every resident of some dormitories may go home, and is due back at one moment (FR-019).
type Holiday struct {
	ID            value.ID
	Name, Message string // guardians read both
	Dormitories   []value.ID
	From, Due     time.Time
	Cancelled     bool
	Version       int32
}

// Clean trims the texts and checks the period.
func (h Holiday) Clean(now time.Time) (Holiday, error) {
	h.Name, h.Message = strings.Join(strings.Fields(h.Name), " "), strings.TrimSpace(h.Message)
	slices.SortFunc(h.Dormitories, func(a, b value.ID) int { return strings.Compare(a.String(), b.String()) })
	h.Dormitories = slices.Compact(h.Dormitories)
	switch {
	case h.Name == "":
		return h, &FieldError{"body.name", "Isi nama libur"}
	case h.Cancelled:
		return h, nil
	case h.From.After(now.AddDate(0, 0, holidayDaysAhead)):
		return h, &FieldError{"body.from", "Libur paling lama dicatat 400 hari sebelumnya"}
	case !h.Due.After(h.From) || !h.Due.After(now):
		return h, &FieldError{"body.dueAt", "Waktu kembali harus setelah waktu pulang dan belum lewat"}
	case h.Due.After(h.From.AddDate(0, 0, holidayDaysLong)):
		return h, &FieldError{"body.dueAt", "Libur paling lama 120 hari"}
	}
	return h, nil
}

// Covers reports whether residents of the dormitory may go.
func (h Holiday) Covers(dormitory value.ID) bool {
	return !h.Cancelled && slices.Contains(h.Dormitories, dormitory)
}

// Leave gives l the days of the holiday. Nobody has gone yet.
func (h Holiday) Leave(l Leave) Leave {
	l.Kind, l.Reason, l.Begins, l.Due, l.Holiday, l.State = GoingHome, h.Name, value.DayOf(h.From), h.Due, &h.ID, Asked
	return l
}
