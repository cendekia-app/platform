package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

var ErrUnavailable = errors.New("roster: dependency unavailable")

type GroupState struct {
	Groups   []domain.ClassGroup
	Years    []domain.SchoolYear
	Grades   []domain.GradeLevel
	Occupied bool
}

type GroupStore interface {
	Read(context.Context) (GroupState, error)
	WriteGroup(context.Context, GroupChange, func(GroupState) (domain.ClassGroup, error)) (domain.ClassGroup, error)
}

type StaffDirectory interface {
	StaffAssignable(context.Context, value.ID, value.Date) error
}

type ClassGroups struct {
	Store GroupStore
	Staff StaffDirectory
	Clock value.Clock
}

type GroupChange struct {
	ID, Year, Staff      value.ID
	Grade                *value.ID
	Name                 *string
	Capacity             *int32
	SetCapacity, Archive bool
	Key                  string
	Version              int32
	From                 value.Date
}

func (s GroupState) Get(id value.ID) (domain.ClassGroup, error) {
	for _, g := range s.Groups {
		if g.ID == id {
			return g, nil
		}
	}
	return domain.ClassGroup{}, domain.ErrNotFound
}

// Over reports whether the group's year was closed before the day, so nobody leads it any more.
func (s GroupState) Over(g domain.ClassGroup, on value.Date) bool {
	y, err := find(s.Years, g.SchoolYearID)
	return err == nil && y.Status == domain.Closed && on.After(y.Period.End)
}

// Closed reports whether the group's school year was closed, which keeps its history as it was (0028 FR-008).
func (s GroupState) Closed(g domain.ClassGroup) bool {
	y, err := find(s.Years, g.SchoolYearID)
	return err == nil && y.Status == domain.Closed
}

func (s *ClassGroups) Get(ctx context.Context, id value.ID) (domain.ClassGroup, error) {
	state, err := s.Store.Read(ctx)
	if err != nil {
		return domain.ClassGroup{}, err
	}
	return state.Get(id)
}

func (s *ClassGroups) Change(ctx context.Context, c GroupChange) (domain.ClassGroup, error) {
	today := value.Today(s.Clock)
	return s.Store.WriteGroup(ctx, c, func(state GroupState) (domain.ClassGroup, error) {
		g, err := state.apply(c, today)
		if err != nil {
			return domain.ClassGroup{}, err
		}
		if c.ID == (value.ID{}) || !c.From.IsZero() {
			if s.Staff == nil {
				return domain.ClassGroup{}, ErrUnavailable
			}
			h := g.History[len(g.History)-1]
			if err := s.Staff.StaffAssignable(ctx, c.Staff, h.EffectiveFrom); err != nil {
				if errors.Is(err, people.ErrNotFound) {
					return domain.ClassGroup{}, domain.ErrStaffNotAssignable
				}
				return domain.ClassGroup{}, fmt.Errorf("check staff: %w", err)
			}
		}
		return g, nil
	})
}

func (s GroupState) apply(c GroupChange, today value.Date) (domain.ClassGroup, error) {
	g := domain.ClassGroup{SchoolYearID: c.Year}
	if c.ID != (value.ID{}) {
		var err error
		g, err = s.Get(c.ID)
		if err != nil {
			return domain.ClassGroup{}, err
		}
	}
	y, err := find(s.Years, g.SchoolYearID)
	if err != nil {
		return domain.ClassGroup{}, err
	}
	if y.Status == domain.Closed {
		return domain.ClassGroup{}, domain.ErrSchoolYearClosed
	}
	if c.Archive && c.ID != (value.ID{}) {
		return g.Archive(c.Version, s.Occupied)
	}
	if !c.From.IsZero() {
		return g.Assign(y.Period, c.Staff, c.From)
	}
	grade := g.GradeLevelID
	if c.Grade != nil {
		grade = *c.Grade
	}
	level, ok := findGrade(s.Grades, grade)
	if !ok {
		return domain.ClassGroup{}, domain.ErrNotFound
	}
	d := domain.GroupDetails{Grade: level, Name: g.Name, Capacity: g.Capacity}
	if c.Name != nil {
		d.Name = *c.Name
	}
	if c.SetCapacity {
		d.Capacity = c.Capacity
	}
	if c.ID == (value.ID{}) {
		return domain.NewClassGroup(y, d, c.Staff, today, s.Groups)
	}
	return g.Change(c.Version, d, s.Groups)
}
