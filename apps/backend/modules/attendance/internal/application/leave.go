package application

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// ClassLeave is a notice as the school reads it.
type ClassLeave struct {
	d.Leave
	Pupil, Class Group
	ToCheck      []value.Date // days recorded without a reason that can still be corrected
}

// Leaves lists the notices of the classes the caller may open, those to check first (0037 FR-015).
func (s *Service) Leaves(ctx context.Context) ([]ClassLeave, error) {
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return nil, err
	}
	on, err := s.School.TakesLeave(ctx)
	if err != nil {
		return nil, err
	}
	if !on {
		return nil, d.ErrLeaveOff
	}
	today := s.Today()
	classOf, err := s.classOfPupils(ctx, actor, today)
	if err != nil {
		return nil, err
	}
	out, err := s.classLeaves(ctx, classOf, today)
	if err != nil {
		return nil, err
	}
	if out, err = s.withNames(ctx, out); err != nil {
		return nil, err
	}
	slices.SortStableFunc(out, func(a, b ClassLeave) int {
		return cmp.Compare(min(len(b.ToCheck), 1), min(len(a.ToCheck), 1))
	})
	return out, s.School.LeavesRead(ctx, pupilsOf(out))
}

// leavesOn returns what guardians said about these pupils for one day; nothing in a unit that takes no notices.
func (s *Service) leavesOn(ctx context.Context, pupils []value.ID, day value.Date) (map[value.ID]d.Leave, error) {
	on, err := s.School.TakesLeave(ctx)
	if err != nil || !on {
		return nil, err
	}
	var out map[value.ID]d.Leave
	err = s.Store.Within(ctx, false, func(tx Session) error {
		notices, err := tx.LeavesOn(ctx, pupils, day)
		out = d.LeavesOn(day, notices)
		return err
	})
	return out, err
}

func (s *Service) classOfPupils(ctx context.Context, actor Actor, today value.Date) (map[value.ID]Group, error) {
	_, classes, err := s.School.Classes(ctx, actor, today, today)
	if err != nil {
		return nil, err
	}
	out := map[value.ID]Group{}
	for _, class := range classes {
		pupils, err := s.School.Pupils(ctx, class.ID, today)
		if err != nil {
			return nil, err
		}
		for _, pupil := range pupils {
			out[pupil] = class
		}
	}
	return out, nil
}

func (s *Service) classLeaves(ctx context.Context, classOf map[value.ID]Group, today value.Date) ([]ClassLeave, error) {
	pupils := make([]value.ID, 0, len(classOf))
	for id := range classOf {
		pupils = append(pupils, id)
	}
	out := []ClassLeave{}
	err := s.Store.Within(ctx, false, func(tx Session) error {
		from := today.AddDays(-d.LeaveDaysBack)
		notices, err := tx.Leaves(ctx, pupils, from)
		if err != nil {
			return err
		}
		registers := map[value.ID]map[value.Date]*d.Revision{}
		for _, l := range notices {
			class := classOf[l.Student]
			if registers[class.ID] == nil {
				// A notice reaches at most a month before the days shown here, and no register lies after today.
				if registers[class.ID], err = tx.Between(ctx, class.ID, from.AddDays(-31), today); err != nil {
					return err
				}
			}
			out = append(out, ClassLeave{Leave: l, Class: class, ToCheck: l.ToCheck(registers[class.ID], today)})
		}
		return nil
	})
	return out, err
}

func (s *Service) withNames(ctx context.Context, leaves []ClassLeave) ([]ClassLeave, error) {
	names, err := s.School.Names(ctx, pupilsOf(leaves))
	if err != nil {
		return nil, err
	}
	byID := make(map[value.ID]Group, len(names))
	for _, n := range names {
		byID[n.ID] = n
	}
	for i := range leaves {
		leaves[i].Pupil = byID[leaves[i].Student]
	}
	return leaves, nil
}

// pupilsOf names each pupil once.
func pupilsOf(leaves []ClassLeave) []value.ID {
	var out []value.ID
	for _, l := range leaves {
		if !slices.Contains(out, l.Student) {
			out = append(out, l.Student)
		}
	}
	return out
}

// LeaveSchool answers what a guardian's notice needs from other modules.
type LeaveSchool interface {
	// TakesLeave refuses while the unit takes no notices.
	TakesLeave(ctx context.Context) error
}

// LeaveStore keeps the notices of the guardian and child of a family request.
type LeaveStore interface {
	// ChildLeaves lists the guardian's own notices about the child, newest first.
	ChildLeaves(ctx context.Context) ([]d.Leave, error)
	// SendLeave writes the notice, or returns what the same key wrote before.
	SendLeave(ctx context.Context, l d.Leave, key string) (d.Leave, bool, error)
	// CancelLeave marks a notice as cancelled and returns ErrLeaveOver when its last day lies before today.
	CancelLeave(ctx context.Context, id value.ID, today value.Date, at time.Time) (d.Leave, error)
}

// FamilyLeave lets a guardian tell the school that the child is away (0037).
type FamilyLeave struct {
	School LeaveSchool
	Store  LeaveStore
	Clock  value.Clock
}

func (f *FamilyLeave) Today() value.Date { return value.DayOf(f.Clock.Now()) }

// List returns the guardian's own notices, newest first.
func (f *FamilyLeave) List(ctx context.Context) ([]d.Leave, error) {
	if err := f.School.TakesLeave(ctx); err != nil {
		return nil, err
	}
	return f.Store.ChildLeaves(ctx)
}

// Send stores a notice. The bool tells that the same key already did.
func (f *FamilyLeave) Send(ctx context.Context, l d.Leave, key string) (d.Leave, bool, error) {
	if err := f.School.TakesLeave(ctx); err != nil {
		return d.Leave{}, false, err
	}
	l, err := l.Check(f.Today())
	if err != nil {
		return d.Leave{}, false, err
	}
	l.ID, l.SentAt = value.NewID(), f.Clock.Now()
	saved, again, err := f.Store.SendLeave(ctx, l, key)
	if err == nil && again && (saved.Kind != l.Kind || saved.First != l.First || saved.Last != l.Last || saved.Reason != l.Reason) {
		return d.Leave{}, false, d.ErrReused
	}
	return saved, again, err
}

// Cancel withdraws a notice of the guardian. Cancelling twice is no error.
func (f *FamilyLeave) Cancel(ctx context.Context, id value.ID) (d.Leave, error) {
	if err := f.School.TakesLeave(ctx); err != nil {
		return d.Leave{}, err
	}
	return f.Store.CancelLeave(ctx, id, f.Today(), f.Clock.Now())
}
