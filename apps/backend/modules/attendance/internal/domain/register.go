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
	ErrLimit       = errors.New("attendance: class is over the pupil limit")
	ErrChanged     = errors.New("attendance: class or calendar changed since the preview")
	ErrVersion     = errors.New("attendance: another revision was accepted first")
	ErrExists      = errors.New("attendance: the class already has a register for this day")
	ErrReused      = errors.New("attendance: request key already used for other marks")
	ErrClosed      = errors.New("attendance: not a school day")
	ErrWindow      = errors.New("attendance: entry or correction window has passed")
	ErrCalendar    = errors.New("attendance: school calendar not confirmed")
	ErrNoSemester  = errors.New("attendance: no semester covers the day")
	ErrOff         = errors.New("attendance: not switched on for this unit")
	ErrNoStaff     = errors.New("attendance: account has no staff record")
	ErrDenied      = errors.New("attendance: inaccessible class")
	ErrUnavailable = errors.New("attendance: source unavailable")
)

// MaxHolidays is the number of holidays a school can specify in one calendar.
const MaxHolidays = 50

// Calendar is the unit's effective school days and how long a register stays open.
type Calendar struct {
	Confirmed bool
	Week      []int32
	Holidays  []value.Date
	Window    int32
}

// Open reports whether day is a confirmed school day.
func (c Calendar) Open(day value.Date) bool {
	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return c.Confirmed && slices.ContainsFunc(c.Week, func(n int32) bool { return int(n) == weekday }) && !slices.Contains(c.Holidays, day)
}

// Deadline is the Nth school day after today, the last day a routine entry or correction is accepted.
func (c Calendar) Deadline(today value.Date, effective func(value.Date) (Calendar, error)) (value.Date, error) {
	if !c.Confirmed || c.Window < 1 || c.Window > 10 || len(c.Week) == 0 {
		return value.Date{}, ErrCalendar
	}
	left := c.Window
	// A later policy may add holidays. Bound the search even if successive weeks never open.
	for i := 1; i <= 7*(MaxHolidays+int(c.Window)); i++ {
		day := today.AddDays(i)
		cal, err := effective(day)
		if err != nil {
			return value.Date{}, err
		}
		if !cal.Confirmed {
			return value.Date{}, ErrCalendar
		}
		if cal.Open(day) {
			left--
			if left == 0 {
				return day, nil
			}
		}
	}
	return value.Date{}, ErrCalendar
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

// Count adds one class day. A register whose class or calendar has since changed is held, never read as absence.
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
	t.Add(r.Marks)
}

// Add counts accepted marks. A late pupil is also present.
func (t *Totals) Add(marks []Mark) {
	for _, m := range marks {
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

// AbsenceRecap counts one pupil's days away in a period. Complete means every school day so far has a mark for them.
type AbsenceRecap struct {
	Sick, Excused, Unexcused int32
	Complete                 bool
}

// Recap counts the days away of every pupil the registers name. Registers of days that are no longer school days are
// left out.
func Recap(cal Calendar, first, last value.Date, registers map[value.Date]*Revision) map[value.ID]AbsenceRecap {
	var open int
	marked := map[value.ID]int{}
	out := map[value.ID]AbsenceRecap{}
	for day := first; !day.After(last); day = day.AddDays(1) {
		if !cal.Open(day) {
			continue
		}
		open++
		r := registers[day]
		if r == nil {
			continue
		}
		for _, m := range r.Marks {
			marked[m.Student]++
			c := out[m.Student]
			switch m.Status {
			case "sakit":
				c.Sick++
			case "izin":
				c.Excused++
			case "alpa":
				c.Unexcused++
			}
			out[m.Student] = c
		}
	}
	for id, c := range out {
		c.Complete = marked[id] == open
		out[id] = c
	}
	return out
}

// DayCount adds up the marks of one school day over every class with a register.
type DayCount struct {
	Day value.Date
	Totals
}

// CountDay counts what the registers of a day say.
func CountDay(day value.Date, registers map[value.ID]*Revision) DayCount {
	out := DayCount{Day: day}
	for _, r := range registers {
		out.Add(r.Marks)
	}
	return out
}

const RegisterSaved = "attendance.register_saved"

// RegisterSavedV1 identifies the changed register without copying its marks.
type RegisterSavedV1 struct {
	Version int        `json:"v"`
	Class   value.ID   `json:"classId"`
	Day     value.Date `json:"day"`
}

// DailyMark is one pupil's latest mark for a class day.
type DailyMark struct {
	Class, Student value.ID
	Day            value.Date
	Status         string
	Late           bool
}
