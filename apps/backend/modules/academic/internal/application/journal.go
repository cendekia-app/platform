package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// Journal is the lessons of a period with what was written about them.
type Journal struct {
	Lessons  []d.Given
	Teaching map[value.ID]d.Teaching
	Classes  map[value.ID]string
	Groups   map[value.ID]string
	Days     []value.Date
	Known    bool
	All      bool
	Staff    value.ID
	Today    value.Date
}

// reader refuses a caller who reads only their own journals when nobody knows who they are.
func (s *Service) reader(ctx context.Context) (bool, value.ID, error) {
	all, staff, err := s.School.Reader(ctx)
	if err == nil && !all && staff == (value.ID{}) {
		err = d.ErrNotFound
	}
	return all, staff, err
}

// openDays asks about each day by itself: a day before the calendar was confirmed keeps its lessons, also in a week that has
// confirmed days (FR-007).
func (s *Service) openDays(ctx context.Context, first, last value.Date) (open []value.Date, known bool, err error) {
	for day := first; !day.After(last); day = day.AddDays(1) {
		days, confirmed, err := s.School.SchoolDays(ctx, day, day)
		if err != nil {
			return nil, false, err
		}
		if len(days) > 0 || !confirmed {
			open = append(open, day)
		}
		known = known || confirmed
	}
	return open, known, nil
}

// Journal lists the lessons the caller may read: their own, or everybody's.
func (s *Service) Journal(ctx context.Context, year value.ID, first, last value.Date) (Journal, error) {
	out := Journal{Classes: map[value.ID]string{}, Groups: map[value.ID]string{}, Today: s.School.Today()}
	if last.Before(first) || last.After(first.AddDays(6)) {
		return out, &d.FieldError{Field: "query.to", Message: "Pilih paling lama tujuh hari"}
	}
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return out, err
	}
	for _, c := range classes {
		out.Classes[c.ID] = c.Name
	}
	if err := s.School.Timetable(ctx); err != nil {
		return out, err
	}
	if out.All, out.Staff, err = s.reader(ctx); err != nil {
		return out, err
	}
	if out.Days, out.Known, err = s.openDays(ctx, first, last); err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, false, func(tx Session) error { return lay(ctx, tx, &out, year, first, last) })
	return out, err
}

// lay puts what was written over the planned lessons the caller may read.
func lay(ctx context.Context, tx Session, out *Journal, year value.ID, first, last value.Date) (e error) {
	if out.Teaching, e = tx.Taught(ctx, year); e != nil {
		return e
	}
	lessons, e := tx.Lessons(ctx, year)
	if e != nil {
		return e
	}
	only := value.ID{}
	if !out.All {
		only = out.Staff
	}
	groups, e := tx.Groups(ctx, value.ID{})
	if e != nil {
		return e
	}
	for _, g := range groups {
		out.Groups[g.ID] = g.Name
	}
	states, e := tx.Timetables(ctx)
	if e != nil {
		return e
	}
	entries, e := tx.Entries(ctx, year, first, last, only)
	if e != nil {
		return e
	}
	since, classOf := make(map[value.ID]value.Date, len(states)), make(map[value.ID]value.ID, len(out.Teaching))
	for id, t := range states {
		since[id] = t.Changed
	}
	for id, t := range out.Teaching {
		classOf[id] = t.Class
	}
	changes, err := tx.Covers(ctx, year, first, last)
	if err != nil {
		return err
	}
	out.applyCover(d.Journal(first, last, d.Blocks(lessons), since, entries, classOf), changes)
	return nil
}

// A dated assignment survives a change of recurring teacher. Written entries keep their author.
func journalLesson(l d.Given, changes []d.Cover) d.Given {
	for _, c := range changes {
		if c.Day == l.On && c.Teaching == l.Teaching && c.Group == l.Group && c.First == l.First && c.Last == l.Last && c.Status != "regular" {
			if l.Entry == nil {
				l.Staff = c.Teacher()
			}
			if l.Staff == c.Teacher() {
				l.Task = c.Task
			}
			break
		}
	}
	return l
}

func (out *Journal) applyCover(lessons []d.Given, changes []d.Cover) {
	for _, l := range lessons {
		l = journalLesson(l, changes)
		if l.Staff != (value.ID{}) && (out.All || l.Staff == out.Staff) {
			out.Lessons = append(out.Lessons, l)
		}
	}
}

// WriteEntry writes or corrects what the caller taught. Repeating a request changes nothing.
func (s *Service) WriteEntry(ctx context.Context, version int32, in d.Entry) (d.Entry, error) {
	if err := s.School.Timetable(ctx); err != nil {
		return in, err
	}
	_, staff, err := s.School.Reader(ctx)
	if err != nil {
		return in, err
	}
	if staff == (value.ID{}) {
		return in, d.ErrNotFound
	}
	if in, err = in.Clean(s.School.Today()); err != nil {
		return in, err
	}
	in.Staff = staff
	err = s.Store.Within(ctx, true, func(tx Session) error {
		old, err := writableEntry(ctx, tx, in)
		if err != nil {
			return err
		}
		op := "create"
		in.ID, in.Version = value.NewID(), 1
		if old != nil {
			op = "update"
			if old.Same(in) {
				in = *old
				return nil
			}
			if old.Version != version {
				return &d.VersionError{Current: old.Version}
			}
			in.ID, in.Version = old.ID, old.Version+1
		} else if version != 0 {
			return &d.VersionError{Current: 0}
		}
		if err := tx.SaveEntry(ctx, in); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "academic.journal." + op, Target: "academic.journal_entry", ID: in.ID, Fields: map[string]any{"outcome": in.Outcome}})
	})
	return in, err
}

// Lock the year before the entry. Only a correction may outlive its teaching.
func writableEntry(ctx context.Context, tx Session, in d.Entry) (*d.Entry, error) {
	rows, err := tx.Teaching(ctx, Filter{ID: in.Teaching, IncludeInactive: true})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, d.ErrNotFound
	}
	year := rows[0].SchoolYear
	if err := tx.HoldYear(ctx, year); err != nil {
		return nil, err
	}
	old, err := tx.Entry(ctx, in.Teaching, in.Group, in.On, in.First)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, scheduled(ctx, tx, year, in.Staff, in)
	}
	if old.Staff != in.Staff || old.Last != in.Last {
		return nil, d.ErrNotFound
	}
	return old, nil
}

// scheduled refuses a block the caller does not hold that day, also a shortened or extended one.
func scheduled(ctx context.Context, tx Session, year, staff value.ID, in d.Entry) error {
	changes, err := tx.Covers(ctx, year, in.On, in.On)
	if err != nil {
		return err
	}
	lessons, err := tx.Lessons(ctx, year)
	if err != nil {
		return err
	}
	for _, b := range d.Blocks(lessons) {
		if b.Weekday != d.Weekday(in.On) || b.Teaching != in.Teaching || b.Group != in.Group || b.First != in.First || b.Last != in.Last {
			continue
		}
		lesson := d.Given{On: in.On, Teaching: b.Teaching, Group: b.Group, First: b.First, Last: b.Last, Staff: b.Staff}
		if journalLesson(lesson, changes).Staff == staff {
			return nil
		}
	}
	return d.ErrNotFound
}
