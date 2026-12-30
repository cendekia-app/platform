package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// Pupil is a pupil of a class by name.
type Pupil struct {
	ID   value.ID
	Name string
}

// GroupSession is what pupil groups and the teaching load ask of the store.
type GroupSession interface {
	// Groups lists the groups of a class by division and name, also removed ones; a zero class lists every class's.
	Groups(ctx context.Context, class value.ID) ([]d.Group, error)
	// Members maps each group of a class to its pupils.
	Members(ctx context.Context, class value.ID) (map[value.ID][]value.ID, error)
	// GroupingVersion is 0 when the class was never divided.
	GroupingVersion(ctx context.Context, class value.ID) (int32, error)
	// SaveGroups writes the divisions and their pupils, and takes the removed groups out of the timetable.
	SaveGroups(ctx context.Context, class value.ID, divisions []d.Division, removed []value.ID) error
	// KeepLoad records who teaches how much in a year from a day on.
	KeepLoad(ctx context.Context, year value.ID, day value.Date) error
	// Load returns what was in force on a day. Known is false when nothing was kept for it yet.
	Load(ctx context.Context, year value.ID, day value.Date) (parts []d.Part, known bool, err error)
}

// ClassGroups is a class with its pupils and divisions.
type ClassGroups struct {
	Class     Class
	Pupils    []Pupil
	Divisions []d.Division
	Version   int32
}

func (s *Service) classPupils(ctx context.Context, year, class value.ID) (ClassGroups, []value.ID, error) {
	var out ClassGroups
	if err := s.School.Timetable(ctx); err != nil {
		return out, nil, err
	}
	var err error
	if out.Class, err = s.class(ctx, year, class); err != nil {
		return out, nil, err
	}
	if out.Pupils, err = s.School.Pupils(ctx, class); err != nil {
		return out, nil, err
	}
	ids := make([]value.ID, len(out.Pupils))
	for i, p := range out.Pupils {
		ids[i] = p.ID
	}
	return out, ids, nil
}

// divided reads the standing groups of a class, with only pupils the class has today.
func divided(ctx context.Context, tx Session, class value.ID, pupils []value.ID) ([]d.Division, error) {
	groups, err := tx.Groups(ctx, class)
	if err != nil {
		return nil, err
	}
	members, err := tx.Members(ctx, class)
	if err != nil {
		return nil, err
	}
	var out []d.Division
	for _, g := range groups {
		if !g.Standing {
			continue
		}
		g.Pupils = slices.DeleteFunc(slices.Clone(pupils), func(p value.ID) bool { return !slices.Contains(members[g.ID], p) })
		if n := len(out); n == 0 || out[n-1].ID != g.Division {
			out = append(out, d.Division{ID: g.Division, Name: g.DivisionName})
		}
		out[len(out)-1].Groups = append(out[len(out)-1].Groups, g)
	}
	return out, nil
}

// Groups returns the divisions of a class.
func (s *Service) Groups(ctx context.Context, year, class value.ID) (ClassGroups, error) {
	out, ids, err := s.classPupils(ctx, year, class)
	if err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		if out.Version, e = tx.GroupingVersion(ctx, class); e != nil {
			return e
		}
		out.Divisions, e = divided(ctx, tx, class, ids)
		return e
	})
	return out, err
}

// SaveGroups replaces the divisions of a class. A group keeps its subject for good: its journals are of that subject.
func (s *Service) SaveGroups(ctx context.Context, year, class value.ID, version int32, in []d.Division) (ClassGroups, error) {
	out, ids, err := s.classPupils(ctx, year, class)
	if err != nil {
		return out, err
	}
	clean, err := d.CleanDivisions(in, ids)
	if err != nil {
		return out, err
	}
	works, err := s.assignable(ctx, clean)
	if err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if err := tx.HoldYear(ctx, year); err != nil {
			return err
		}
		current, err := tx.GroupingVersion(ctx, class)
		if err != nil {
			return err
		}
		if current != version {
			return &d.VersionError{Current: current}
		}
		pupils, groups, err := writeGroups(ctx, tx, class, clean, works)
		if err != nil {
			return err
		}
		if err := noClash(ctx, tx, year, s.School.Today()); err != nil {
			return err
		}
		if err := tx.KeepLoad(ctx, year, s.School.Today()); err != nil {
			return err
		}
		if out.Divisions, err = divided(ctx, tx, class, ids); err != nil {
			return err
		}
		out.Version = version + 1
		return tx.Record(ctx, Change{Action: "academic.pupil_group.update", Target: "roster.class_group", ID: class,
			Fields: map[string]any{"divisions": len(clean), "groups": groups, "pupils": pupils}})
	})
	return out, err
}

// assignable tells which of the groups' teachers work in the unit today. It is asked before the transaction: the
// people module reads on its own connection.
func (s *Service) assignable(ctx context.Context, divisions []d.Division) (map[value.ID]bool, error) {
	works := map[value.ID]bool{}
	for _, v := range divisions {
		for _, g := range v.Groups {
			if _, asked := works[g.Staff]; asked {
				continue
			}
			err := s.School.Assignable(ctx, g.Staff)
			if err != nil && !errors.Is(err, d.ErrTeaching) {
				return nil, err
			}
			works[g.Staff] = err == nil
		}
	}
	return works, nil
}

// writeGroups checks the divisions against what stands and saves them.
func writeGroups(ctx context.Context, tx Session, class value.ID, divisions []d.Division, works map[value.ID]bool) (pupils, groups int, err error) {
	teaching, err := tx.Teaching(ctx, Filter{Class: class})
	if err != nil {
		return 0, 0, err
	}
	before, err := tx.Groups(ctx, class)
	if err != nil {
		return 0, 0, err
	}
	removed, pupils, groups, err := settle(class, divisions, before, teaching, works)
	if err != nil {
		return 0, 0, err
	}
	return pupils, groups, tx.SaveGroups(ctx, class, divisions, removed)
}

// settle gives new divisions and groups their IDs and checks the rest against what stands.
func settle(class value.ID, in []d.Division, before []d.Group, teaching []d.Teaching, works map[value.ID]bool) (removed []value.ID, pupils, groups int, err error) {
	stood := map[value.ID]d.Group{}
	for _, g := range before {
		if g.Standing {
			stood[g.ID] = g
		}
	}
	seen := map[value.ID]bool{}
	for i := range in {
		v := &in[i]
		if v.ID == (value.ID{}) {
			v.ID = value.NewID()
		} else if seen[v.ID] || !slices.ContainsFunc(before, func(g d.Group) bool { return g.Standing && g.Division == v.ID }) {
			return nil, 0, 0, d.ErrGroup
		}
		seen[v.ID] = true
		for n := range v.Groups {
			g := &v.Groups[n]
			g.Class, g.Division, g.DivisionName = class, v.ID, v.Name
			if err := settleGroup(g, stood, seen, teaching, works); err != nil {
				return nil, 0, 0, err
			}
			seen[g.ID] = true
			groups++
			pupils += len(g.Pupils)
		}
	}
	for _, g := range before {
		if g.Standing && !seen[g.ID] {
			removed = append(removed, g.ID)
		}
	}
	return removed, pupils, groups, nil
}

// settleGroup refuses a group that is not what it was, or one whose subject or teacher the class cannot have.
func settleGroup(g *d.Group, stood map[value.ID]d.Group, seen map[value.ID]bool, teaching []d.Teaching, works map[value.ID]bool) error {
	if !slices.ContainsFunc(teaching, func(t d.Teaching) bool { return t.ID == g.Teaching }) {
		return d.ErrTeaching
	}
	old, known := stood[g.ID]
	switch {
	case g.ID == (value.ID{}):
		g.ID = value.NewID()
	case !known || seen[g.ID] || old.Division != g.Division:
		return d.ErrGroup
	case old.Teaching != g.Teaching:
		return d.ErrTeaching
	}
	// A teacher who stands may outlive their assignment, as with a subject's teacher.
	if (!known || old.Staff != g.Staff) && !works[g.Staff] {
		return d.ErrTeaching
	}
	return nil
}

// TeacherLoads is the teaching load of a day.
type TeacherLoads struct {
	Day      value.Date
	Known    bool
	Loads    []d.Load
	Teaching map[value.ID]d.Teaching
	Classes  map[value.ID]string
	Groups   map[value.ID]string
}

// Load adds up what each teacher teaches a week, in the timetable of the year in force on a day.
func (s *Service) Load(ctx context.Context, year value.ID, day value.Date) (TeacherLoads, error) {
	out := TeacherLoads{Day: day, Classes: map[value.ID]string{}, Groups: map[value.ID]string{}}
	if day == (value.Date{}) {
		out.Day = s.School.Today()
	}
	classes, err := s.School.Classes(ctx, year)
	if err != nil {
		return out, err
	}
	for _, c := range classes {
		out.Classes[c.ID] = c.Name
	}
	err = s.timetable(ctx, false, func(tx Session) error {
		parts, known, err := tx.Load(ctx, year, out.Day)
		if err != nil {
			return err
		}
		out.Known, out.Loads = known, d.Loads(parts)
		groups, err := tx.Groups(ctx, value.ID{})
		if err != nil {
			return err
		}
		for _, g := range groups {
			out.Groups[g.ID] = g.Name
		}
		out.Teaching, err = tx.Taught(ctx, year)
		return err
	})
	return out, err
}
