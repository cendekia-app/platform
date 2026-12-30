// Package application keeps the subjects of a unit and who teaches them.
package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// Class is a class of a school year.
type Class struct {
	ID, SchoolYear value.ID
	Name, Grade    string
}

// School is what academic asks of the modules that own units, classes and staff.
type School interface {
	Teachers(ctx context.Context, year value.ID, on value.Date) ([]Teacher, error)
	// Open is nil when the unit uses academics, or ErrOff.
	Open(ctx context.Context) error
	Level(ctx context.Context) (string, error)
	// Classes lists the classes of a year; ErrNotFound for a year outside the unit.
	Classes(ctx context.Context, year value.ID) ([]Class, error)
	// Assignable is ErrTeaching when the person does not work in the unit today.
	Assignable(ctx context.Context, staff value.ID) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Timetable is nil when the unit uses timetables, ErrTimetableOff or what Open returns.
	Timetable(ctx context.Context) error
	Today() value.Date
	// Reader tells whose journals the caller may read: everybody's, or those of one member of staff.
	Reader(ctx context.Context) (all bool, staff value.ID, err error)
	// Pupils lists the pupils of a class today, by name.
	Pupils(ctx context.Context, class value.ID) ([]Pupil, error)
	// SchoolDays lists the open days of a period. Known is false when the unit has not confirmed its calendar.
	SchoolDays(ctx context.Context, first, last value.Date) (days []value.Date, known bool, err error)
}

// Change is one audited write. It never carries a name.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Session interface {
	Subjects(ctx context.Context) ([]d.Subject, error)
	// AddSubject returns ErrTaken when the code is in use.
	AddSubject(ctx context.Context, s d.Subject) error
	SaveSubject(ctx context.Context, s d.Subject) error
	// Teaching lists the active rows; zero values do not filter.
	Teaching(ctx context.Context, f Filter) ([]d.Teaching, error)
	// PlanVersions maps the classes that have a list to its version.
	PlanVersions(ctx context.Context) (map[value.ID]int32, error)
	// HoldPlan locks a class's list and returns its version, 0 when it has none yet.
	HoldPlan(ctx context.Context, class value.ID) (int32, error)
	SavePlan(ctx context.Context, class Class, posts []d.Post) error
	Record(ctx context.Context, c Change) error
	TimetableSession
	GroupSession
}

type Filter struct {
	ID, Year, Class, Staff value.ID
	IncludeInactive        bool
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Service struct {
	School School
	Store  Store
}

func (s *Service) within(ctx context.Context, write bool, fn func(Session) error) error {
	if err := s.School.Open(ctx); err != nil {
		return err
	}
	return s.Store.Within(ctx, write, fn)
}

func (s *Service) Subjects(ctx context.Context) ([]d.Subject, error) {
	var out []d.Subject
	err := s.within(ctx, false, func(tx Session) (e error) {
		out, e = tx.Subjects(ctx)
		return e
	})
	return out, err
}

func subjectChange(op string, s d.Subject) Change {
	return Change{Action: "academic.subject." + op, Target: "academic.subject", ID: s.ID, Fields: map[string]any{
		"code": s.Code, "category": s.Category, "reporting": s.Reporting, "sequence": s.Position, "archived": s.Archived,
	}}
}

func (s *Service) CreateSubject(ctx context.Context, in d.Subject) (d.Subject, error) {
	in, err := in.Clean()
	if err != nil {
		return in, err
	}
	in.ID, in.Version = value.NewID(), 1
	return in, s.within(ctx, true, func(tx Session) error {
		if err := tx.AddSubject(ctx, in); err != nil {
			return err
		}
		return tx.Record(ctx, subjectChange("create", in))
	})
}

// UpdateSubject replaces everything but the code, which scores and exports refer to.
func (s *Service) UpdateSubject(ctx context.Context, version int32, in d.Subject) (d.Subject, error) {
	var out d.Subject
	err := s.within(ctx, true, func(tx Session) error {
		rows, err := tx.Subjects(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(rows, func(r d.Subject) bool { return r.ID == in.ID })
		if i < 0 {
			return d.ErrNotFound
		}
		if rows[i].Version != version {
			return &d.VersionError{Current: rows[i].Version}
		}
		in.Code = rows[i].Code
		if out, err = in.Clean(); err != nil {
			return err
		}
		out.Version = version
		if err := tx.SaveSubject(ctx, out); err != nil {
			return err
		}
		out.Version++
		return tx.Record(ctx, subjectChange("update", out))
	})
	return out, err
}

// AddPreset adds what the unit's level teaches and the unit does not have yet.
func (s *Service) AddPreset(ctx context.Context) ([]d.Subject, error) {
	level, err := s.School.Level(ctx)
	if err != nil {
		return nil, err
	}
	var out []d.Subject
	err = s.within(ctx, true, func(tx Session) error {
		rows, err := tx.Subjects(ctx)
		if err != nil {
			return err
		}
		missing, err := d.Missing(level, rows)
		if err != nil {
			return err
		}
		for _, m := range missing {
			if err := tx.AddSubject(ctx, m); err != nil {
				return err
			}
			if err := tx.Record(ctx, subjectChange("create", m)); err != nil {
				return err
			}
		}
		out = slices.Concat(rows, missing)
		return nil
	})
	return out, err
}

// ClassTeaching is a class with its list and the list's version.
type ClassTeaching struct {
	Class   Class
	Rows    []d.Teaching
	Version int32
}

// Teaching lists every class of a year with its subjects and teachers, in order.
func (s *Service) Teaching(ctx context.Context, year value.ID) ([]ClassTeaching, error) {
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return nil, err
	}
	out := make([]ClassTeaching, len(classes))
	err = s.within(ctx, false, func(tx Session) error {
		versions, err := tx.PlanVersions(ctx)
		if err != nil {
			return err
		}
		rows, err := tx.Teaching(ctx, Filter{Year: year})
		if err != nil {
			return err
		}
		for i, c := range classes {
			out[i] = ClassTeaching{Class: c, Version: versions[c.ID]}
			for _, r := range rows {
				if r.Class == c.ID {
					out[i].Rows = append(out[i].Rows, r)
				}
			}
		}
		return nil
	})
	return out, err
}

// SaveTeaching replaces the list of a class.
func (s *Service) SaveTeaching(ctx context.Context, year, class value.ID, version int32, posts []d.Post) (ClassTeaching, error) {
	out := ClassTeaching{}
	if err := d.CheckPosts(posts); err != nil {
		return out, err
	}
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return out, err
	}
	i := slices.IndexFunc(classes, func(c Class) bool { return c.ID == class })
	if i < 0 {
		return out, d.ErrNotFound
	}
	out.Class = classes[i]
	err = s.within(ctx, true, func(tx Session) error {
		current, err := tx.HoldPlan(ctx, class)
		if err != nil {
			return err
		}
		if current != version {
			return &d.VersionError{Current: current}
		}
		before, err := tx.Teaching(ctx, Filter{Class: class})
		if err != nil {
			return err
		}
		if err := s.check(ctx, tx, before, posts); err != nil {
			return err
		}
		if err := tx.HoldYear(ctx, year); err != nil {
			return err
		}
		if err := tx.SavePlan(ctx, out.Class, posts); err != nil {
			return err
		}
		if err := noClash(ctx, tx, year, s.School.Today()); err != nil {
			return err
		}
		if err := tx.KeepLoad(ctx, year, s.School.Today()); err != nil {
			return err
		}
		out.Version = version + 1
		if out.Rows, err = tx.Teaching(ctx, Filter{Class: class}); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "academic.teaching.update", Target: "roster.class_group", ID: class, Fields: map[string]any{"subjects": len(posts)}})
	})
	return out, err
}

// check asks for people only about a post that is new: a row that stood may outlive its teacher's assignment.
func (s *Service) check(ctx context.Context, tx Session, before []d.Teaching, posts []d.Post) error {
	subjects, err := tx.Subjects(ctx)
	if err != nil {
		return err
	}
	stood := func(p d.Post) bool {
		return slices.ContainsFunc(before, func(t d.Teaching) bool { return t.Subject.ID == p.Subject && t.Staff == p.Staff })
	}
	works := map[value.ID]bool{}
	for _, p := range posts {
		if stood(p) {
			continue
		}
		if !slices.ContainsFunc(subjects, func(x d.Subject) bool { return x.ID == p.Subject && !x.Archived }) {
			return d.ErrTeaching
		}
		if works[p.Staff] {
			continue
		}
		if err := s.School.Assignable(ctx, p.Staff); err != nil {
			return err
		}
		works[p.Staff] = true
	}
	return nil
}
