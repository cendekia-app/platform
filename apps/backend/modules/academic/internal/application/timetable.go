package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// TimetableSession is what timetables and journals ask of the store.
type TimetableSession interface {
	CoverSession
	// HoldYear makes writes that place teachers in a year follow each other.
	HoldYear(ctx context.Context, year value.ID) error
	// Week returns version 0 and no days when the year has no lesson hours yet.
	Week(ctx context.Context, year value.ID) (d.Week, int32, error)
	SaveWeek(ctx context.Context, year value.ID, w d.Week) error
	Lessons(ctx context.Context, year value.ID) ([]d.Lesson, error)
	Timetables(ctx context.Context) (map[value.ID]Timetable, error)
	SaveLessons(ctx context.Context, class Class, today value.Date, lessons []d.Lesson) error
	Clashes(ctx context.Context, year value.ID) ([]d.Clash, error)
	Entries(ctx context.Context, year value.ID, first, last value.Date, staff value.ID) ([]d.Entry, error)
	// Entry returns nil when nothing is written yet, and locks what is.
	Entry(ctx context.Context, teaching, group value.ID, on value.Date, first int32) (*d.Entry, error)
	SaveEntry(ctx context.Context, e d.Entry) error
	// LessonsTaught adds up the hours each teacher recorded as taught.
	LessonsTaught(ctx context.Context, first, last value.Date) (map[value.ID]int32, error)
	// Taught names the teaching rows of a year, also those that no longer stand.
	Taught(ctx context.Context, year value.ID) (map[value.ID]d.Teaching, error)
}

// Timetable is the state of a class's timetable.
type Timetable struct {
	Version int32
	Changed value.Date
}

// ClassLessons is a class with its lessons.
type ClassLessons struct {
	Class   Class
	Version int32
	Lessons []d.Lesson
}

// YearLessons is the timetable of a school year.
type YearLessons struct {
	Week     d.Week
	Version  int32
	Classes  []ClassLessons
	Teaching map[value.ID]d.Teaching
	Groups   []d.Group
}

func (s *Service) timetable(ctx context.Context, write bool, fn func(Session) error) error {
	if err := s.School.Timetable(ctx); err != nil {
		return err
	}
	return s.Store.Within(ctx, write, fn)
}

func noClash(ctx context.Context, tx Session, year value.ID, today value.Date) error {
	clashes, err := tx.Clashes(ctx, year)
	if err == nil && len(clashes) > 0 {
		return &d.ClashError{Clashes: clashes}
	}
	if err != nil {
		return err
	}
	changes, err := tx.Covers(ctx, year, today, value.Date{})
	if err != nil || len(changes) == 0 {
		return err
	}
	lessons, err := tx.Lessons(ctx, year)
	if err != nil {
		return err
	}
	return d.CheckCover(lessons, changes)
}

func (s *Service) class(ctx context.Context, year, class value.ID) (Class, error) {
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return Class{}, err
	}
	i := slices.IndexFunc(classes, func(c Class) bool { return c.ID == class })
	if i < 0 {
		return Class{}, d.ErrNotFound
	}
	return classes[i], nil
}

// Timetable returns the lesson hours of a year and the lessons of every class.
func (s *Service) Timetable(ctx context.Context, year value.ID) (YearLessons, error) {
	var out YearLessons
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return out, err
	}
	err = s.timetable(ctx, false, func(tx Session) (e error) {
		if out.Week, out.Version, e = tx.Week(ctx, year); e != nil {
			return e
		}
		lessons, e := tx.Lessons(ctx, year)
		if e != nil {
			return e
		}
		states, e := tx.Timetables(ctx)
		if e != nil {
			return e
		}
		byClass := map[value.ID][]d.Lesson{}
		for _, l := range lessons {
			byClass[l.Class] = append(byClass[l.Class], l)
		}
		out.Classes = make([]ClassLessons, len(classes))
		for i, c := range classes {
			out.Classes[i] = ClassLessons{Class: c, Version: states[c.ID].Version, Lessons: byClass[c.ID]}
		}
		if out.Teaching, e = tx.Taught(ctx, year); e != nil {
			return e
		}
		groups, e := tx.Groups(ctx, value.ID{})
		out.Groups = slices.DeleteFunc(groups, func(g d.Group) bool {
			return !g.Standing || !slices.ContainsFunc(classes, func(c Class) bool { return c.ID == g.Class })
		})
		return e
	})
	return out, err
}

// SaveHours replaces the lesson hours of a year. An hour that a class uses cannot go.
func (s *Service) SaveHours(ctx context.Context, year value.ID, version int32, in d.Week) (d.Week, int32, error) {
	week, err := in.Clean()
	if err != nil {
		return nil, 0, err
	}
	if _, err := s.School.Classes(ctx, year); err != nil {
		return nil, 0, err
	}
	err = s.timetable(ctx, true, func(tx Session) error {
		if err := tx.HoldYear(ctx, year); err != nil {
			return err
		}
		_, current, err := tx.Week(ctx, year)
		if err != nil {
			return err
		}
		if current != version {
			return &d.VersionError{Current: current}
		}
		lessons, err := tx.Lessons(ctx, year)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(lessons, func(l d.Lesson) bool { return !week.Has(l.Slot) }) {
			return d.ErrHoursInUse
		}
		if err := tx.SaveWeek(ctx, year, week); err != nil {
			return err
		}
		if err := tx.KeepLoad(ctx, year, s.School.Today()); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "academic.lesson_hour.update", Target: "roster.school_year", ID: year, Fields: map[string]any{"days": len(week)}})
	})
	return week, version + 1, err
}

// SaveLessons replaces the timetable of a class and refuses a teacher who would be in two classes at once.
func (s *Service) SaveLessons(ctx context.Context, year, class value.ID, version int32, lessons []d.Lesson) (ClassLessons, error) {
	out := ClassLessons{Lessons: lessons}
	var err error
	if out.Class, err = s.class(ctx, year, class); err != nil {
		return out, err
	}
	err = s.timetable(ctx, true, func(tx Session) error {
		if err := tx.HoldYear(ctx, year); err != nil {
			return err
		}
		states, err := tx.Timetables(ctx)
		if err != nil {
			return err
		}
		if current := states[class].Version; current != version {
			return &d.VersionError{Current: current}
		}
		week, _, err := tx.Week(ctx, year)
		if err != nil {
			return err
		}
		if err := checkClassLessons(ctx, tx, class, week, lessons); err != nil {
			return err
		}
		if err := tx.SaveLessons(ctx, out.Class, s.School.Today(), lessons); err != nil {
			return err
		}
		if err := noClash(ctx, tx, year, s.School.Today()); err != nil {
			return err
		}
		if err := tx.KeepLoad(ctx, year, s.School.Today()); err != nil {
			return err
		}
		out.Version = version + 1
		return tx.Record(ctx, Change{Action: "academic.timetable.update", Target: "roster.class_group", ID: class, Fields: map[string]any{"lessons": len(lessons)}})
	})
	return out, err
}

// checkClassLessons refuses a subject or group the class does not have, and an hour held twice.
func checkClassLessons(ctx context.Context, tx Session, class value.ID, week d.Week, lessons []d.Lesson) error {
	teaching, err := tx.Teaching(ctx, Filter{Class: class})
	if err != nil {
		return err
	}
	groups, err := tx.Groups(ctx, class)
	if err != nil {
		return err
	}
	division := map[value.ID]value.ID{}
	for _, g := range groups {
		division[g.ID] = g.Division
	}
	for _, l := range lessons {
		if !slices.ContainsFunc(teaching, func(t d.Teaching) bool { return t.ID == l.Teaching }) {
			return d.ErrTeaching
		}
		if l.Group != (value.ID{}) && !slices.ContainsFunc(groups, func(g d.Group) bool { return g.ID == l.Group && g.Standing && g.Teaching == l.Teaching }) {
			return d.ErrTeaching
		}
	}
	return d.CheckLessons(week, lessons, division)
}
