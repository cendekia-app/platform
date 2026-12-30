package domain

import (
	"bytes"
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrTimetableOff = errors.New("academic: timetable not switched on for this unit")
	ErrHoursInUse   = errors.New("academic: a timetable uses a lesson hour that would go")
	ErrNoHour       = errors.New("academic: lesson outside the lesson hours")
	ErrJournalShut  = errors.New("academic: the day is outside the time to write a journal")
	ErrMixedHour    = errors.New("academic: an hour holds the whole class or groups of one division")
)

// A school day holds at most this many lessons, and lessons with breaks.
const (
	maxLessons = 16
	maxHours   = 24
)

// Hour is a part of a school day. A break has a label, a lesson its number.
type Hour struct {
	Number int32
	Label  string
	// From and To are minutes after midnight.
	From, To int32
}

// Day is one day of the school week.
type Day struct {
	Weekday int32
	Hours   []Hour
}

// Week is the lesson hours of a school year, Monday first.
type Week []Day

// Clean numbers the lessons and checks the times.
func (w Week) Clean() (Week, error) {
	out := make(Week, 0, len(w))
	seen := map[int32]bool{}
	for _, day := range w {
		if day.Weekday < 1 || day.Weekday > 7 || seen[day.Weekday] {
			return nil, &FieldError{"body.days", "Setiap hari hanya boleh ada satu kali"}
		}
		seen[day.Weekday] = true
		hours, err := clean(day.Hours)
		if err != nil {
			return nil, err
		}
		if len(hours) > 0 {
			out = append(out, Day{day.Weekday, hours})
		}
	}
	slices.SortFunc(out, func(a, b Day) int { return cmp.Compare(a.Weekday, b.Weekday) })
	return out, nil
}

func clean(in []Hour) ([]Hour, error) {
	if len(in) > maxHours {
		return nil, &FieldError{"body.days", "Satu hari paling banyak 24 baris"}
	}
	out := make([]Hour, len(in))
	var number, end int32
	for i, h := range in {
		if h.From < end || h.To <= h.From || h.To >= 24*60 {
			return nil, &FieldError{"body.days", "Jam harus berurutan dan tidak bertumpuk"}
		}
		end = h.To
		h.Label, h.Number = strings.TrimSpace(h.Label), 0
		if h.Label == "" {
			number++
			h.Number = number
		} else if n := utf8.RuneCountInString(h.Label); n < 2 || n > 40 {
			return nil, &FieldError{"body.days", "Nama istirahat atau kegiatan berisi 2 sampai 40 karakter"}
		}
		out[i] = h
	}
	if number > maxLessons {
		return nil, &FieldError{"body.days", "Satu hari paling banyak 16 jam pelajaran"}
	}
	return out, nil
}

// Has reports whether the week has a lesson with this number.
func (w Week) Has(s Slot) bool {
	return slices.ContainsFunc(w, func(d Day) bool {
		return d.Weekday == s.Weekday && slices.ContainsFunc(d.Hours, func(h Hour) bool { return h.Number == s.Number })
	})
}

// Slot is a lesson hour of the week.
type Slot struct{ Weekday, Number int32 }

// Lesson is one lesson hour of a class, or of one pupil group of it.
type Lesson struct {
	Room string
	Slot
	Class, Teaching value.ID
	// Group is zero for the whole class.
	Group value.ID
	// Staff is who teaches it: the group's teacher, else the subject's. It is set when a lesson is read.
	Staff value.ID
}

// CheckLessons refuses an hour the week does not have, and one that holds anything but either one lesson of the whole
// class or different groups of one division.
func CheckLessons(w Week, lessons []Lesson, division map[value.ID]value.ID) error {
	held := map[Slot][]value.ID{}
	for _, l := range lessons {
		if l.Number < 1 || !w.Has(l.Slot) {
			return ErrNoHour
		}
		for _, other := range held[l.Slot] {
			if other == l.Group {
				return ErrNoHour
			}
			if other == (value.ID{}) || l.Group == (value.ID{}) || division[other] != division[l.Group] {
				return ErrMixedHour
			}
		}
		held[l.Slot] = append(held[l.Slot], l.Group)
	}
	return nil
}

// Clash is a teacher who would stand in two classes at once.
type Clash struct {
	Slot
	Staff   value.ID
	Classes []value.ID
}

// ClashError carries what to move.
type ClashError struct{ Clashes []Clash }

func (e *ClashError) Error() string { return "academic: a teacher has two classes at once" }

// Block is consecutive hours of one teaching in one class, or in one group of it.
type Block struct {
	Weekday, First, Last int32
	Class, Teaching      value.ID
	Group, Staff         value.ID
}

// Blocks joins the consecutive hours of a teaching and group: the teacher writes one journal for them. A break does not
// split them.
func Blocks(lessons []Lesson) []Block {
	rows := slices.Clone(lessons)
	slices.SortFunc(rows, func(a, b Lesson) int {
		return cmp.Or(cmp.Compare(a.Weekday, b.Weekday), bytes.Compare(a.Class[:], b.Class[:]), bytes.Compare(a.Group[:], b.Group[:]), cmp.Compare(a.Number, b.Number))
	})
	var out []Block
	for _, l := range rows {
		if n := len(out); n > 0 {
			if p := &out[n-1]; p.Weekday == l.Weekday && p.Class == l.Class && p.Teaching == l.Teaching && p.Group == l.Group && p.Last+1 == l.Number {
				p.Last++
				continue
			}
		}
		out = append(out, Block{l.Weekday, l.Number, l.Number, l.Class, l.Teaching, l.Group, l.Staff})
	}
	return out
}
