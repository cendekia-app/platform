package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Mark is one pupil's attendance. Late is a modifier of presence only.
type Mark struct {
	Student value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Status  string   `json:"status" enum:"hadir,sakit,izin,alpa" maxLength:"5"`
	Late    bool     `json:"late"`
}

func (Mark) SchemaDescription() string { return "A daily mark. Late is allowed only when present." }

var (
	ErrInvalid     = errors.New("attendance: incomplete or invalid marks")
	ErrChanged     = errors.New("attendance: preview changed")
	ErrClosed      = errors.New("attendance: school day closed")
	ErrDenied      = errors.New("attendance: inaccessible class")
	ErrUnavailable = errors.New("attendance: source unavailable")
)

type Calendar struct {
	Confirmed bool
	Week      []int32
	Holidays  []value.Date
	Window    int32
}

func (c Calendar) Open(day value.Date) bool {
	weekday := int32(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return c.Confirmed && slices.Contains(c.Week, weekday) && !slices.Contains(c.Holidays, day)
}

func (c Calendar) Deadline(today value.Date) (value.Date, error) {
	if !c.Confirmed || c.Window < 1 || c.Window > 10 || len(c.Week) == 0 {
		return value.Date{}, ErrClosed
	}
	left := c.Window
	for i := 1; i <= 7*(len(c.Holidays)+int(c.Window)); i++ {
		day := today.AddDays(i)
		if c.Open(day) {
			left--
			if left == 0 {
				return day, nil
			}
		}
	}
	return value.Date{}, ErrClosed
}

type Facts struct {
	Class, Semester value.ID
	Day             value.Date
	Pupils          []value.ID
	Open            bool
}

// Basis depends only on the as-of class, semester, eligibility and exact membership.
func (f Facts) Basis() string {
	ids := slices.Clone(f.Pupils)
	slices.SortFunc(ids, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	h.Write(f.Class[:])
	h.Write(f.Semester[:])
	h.Write([]byte(f.Day.String()))
	if f.Open {
		h.Write([]byte{1})
	}
	for _, id := range ids {
		h.Write(id[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (f Facts) Validate(marks []Mark) error {
	if !f.Open {
		return ErrClosed
	}
	if len(marks) == 0 || len(marks) > 200 || len(marks) != len(f.Pupils) {
		return ErrInvalid
	}
	expected := make(map[value.ID]bool, len(marks))
	for _, id := range f.Pupils {
		expected[id] = true
	}
	for _, m := range marks {
		if !expected[m.Student] || m.Student == (value.ID{}) {
			return ErrInvalid
		}
		delete(expected, m.Student)
		switch m.Status {
		case "hadir":
		case "sakit", "izin", "alpa":
			if m.Late {
				return ErrInvalid
			}
		default:
			return ErrInvalid
		}
	}
	return nil
}

type Revision struct {
	ID       value.ID
	Version  int32
	Basis    string
	Marks    []Mark
	At       time.Time
	Deadline value.Date
}

type Totals struct {
	Expected, Recorded, Present, Sick, Excused, Unexcused, Late, Missing, Held int
}

func (t *Totals) Count(f Facts, r *Revision) {
	if f.Open {
		t.Expected += len(f.Pupils)
	}
	if r == nil {
		if f.Open {
			t.Missing += len(f.Pupils)
		}
		return
	}
	if r.Basis != f.Basis() || f.Validate(r.Marks) != nil {
		t.Held += len(r.Marks)
		return
	}
	for _, m := range r.Marks {
		t.Recorded++
		switch m.Status {
		case "hadir":
			t.Present++
			if m.Late {
				t.Late++
			}
		case "sakit":
			t.Sick++
		case "izin":
			t.Excused++
		case "alpa":
			t.Unexcused++
		}
	}
}
