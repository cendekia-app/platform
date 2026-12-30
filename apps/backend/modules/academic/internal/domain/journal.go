package domain

import (
	"bytes"
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// JournalDays is how many days back a teacher may still write or correct a journal.
const JournalDays = 14

// Entry is what a teacher wrote about a lesson.
type Entry struct {
	ID, Teaching, Staff value.ID
	// Group is zero for a lesson of the whole class.
	Group                value.ID
	On                   value.Date
	First, Last          int32
	Outcome, Topic, Note string
	Version              int32
}

// Clean trims the texts and checks the entry against today.
func (e Entry) Clean(today value.Date) (Entry, error) {
	e.Topic, e.Note = strings.TrimSpace(e.Topic), strings.TrimSpace(e.Note)
	if e.On.After(today) || e.On.Before(today.AddDays(-JournalDays)) {
		return e, ErrJournalShut
	}
	if e.First < 1 || e.Last < e.First || e.Last > maxLessons {
		return e, ErrNoHour
	}
	if !slices.Contains([]string{"taught", "assignment", "cancelled"}, e.Outcome) {
		return e, &FieldError{"body.outcome", "Pilih pelaksanaan dari daftar"}
	}
	if n := utf8.RuneCountInString(e.Topic); n < 3 || n > 300 {
		return e, &FieldError{"body.topic", "Isi 3 sampai 300 karakter"}
	}
	if utf8.RuneCountInString(e.Note) > 1000 {
		return e, &FieldError{"body.note", "Catatan paling banyak 1.000 karakter"}
	}
	return e, nil
}

// Same reports whether a repeated request says what is already written.
func (e Entry) Same(o Entry) bool {
	return e.Last == o.Last && e.Outcome == o.Outcome && e.Topic == o.Topic && e.Note == o.Note
}

// Weekday counts Monday as 1.
func Weekday(d value.Date) int32 {
	if n := int32(d.Weekday()); n > 0 { //nolint:gosec // A weekday fits.
		return n
	}
	return 7
}

// Given is a lesson of a day: planned, written about, or both.
type Given struct {
	Task            string
	On              value.Date
	First, Last     int32
	Class, Teaching value.ID
	Group, Staff    value.ID
	Planned         bool
	Entry           *Entry
}

// Journal lays the entries over the lessons planned from first to last. since tells from which day a class's timetable
// counts, so that a change does not make past days look unwritten.
func Journal(first, last value.Date, blocks []Block, since map[value.ID]value.Date, entries []Entry, classOf map[value.ID]value.ID) []Given {
	type key struct {
		teaching, group value.ID
		on              value.Date
		first           int32
	}
	written := make(map[key]*Entry, len(entries))
	for i := range entries {
		e := &entries[i]
		written[key{e.Teaching, e.Group, e.On, e.First}] = e
	}
	var out []Given
	for day := first; !day.After(last); day = day.AddDays(1) {
		for _, b := range blocks {
			if b.Weekday != Weekday(day) || day.Before(since[b.Class]) {
				continue
			}
			k := key{b.Teaching, b.Group, day, b.First}
			g := Given{On: day, First: b.First, Last: b.Last, Class: b.Class, Teaching: b.Teaching, Group: b.Group, Staff: b.Staff, Planned: true, Entry: written[k]}
			// A timetable changed later the same day leaves the hours that were taught as written.
			if g.Entry != nil {
				g.Last, g.Staff = g.Entry.Last, g.Entry.Staff
			}
			delete(written, k)
			out = append(out, g)
		}
	}
	for _, e := range written {
		out = append(out, Given{On: e.On, First: e.First, Last: e.Last, Class: classOf[e.Teaching], Teaching: e.Teaching, Group: e.Group, Staff: e.Staff, Entry: e})
	}
	slices.SortFunc(out, func(a, b Given) int {
		return cmp.Or(strings.Compare(a.On.String(), b.On.String()), cmp.Compare(a.First, b.First), bytes.Compare(a.Class[:], b.Class[:]), bytes.Compare(a.Teaching[:], b.Teaching[:]), bytes.Compare(a.Group[:], b.Group[:]))
	})
	return out
}
