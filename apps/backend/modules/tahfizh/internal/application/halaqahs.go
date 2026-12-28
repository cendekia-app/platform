package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// Service serves the staff of a unit.
type Service struct {
	School School
	Store  Store
}

// Circle is a circle with the names that go with it.
type Circle struct {
	d.Halaqah
	Teacher string // empty when the staff record is gone
	Members []Named
}

// Circles is what the caller may open.
type Circles struct {
	Halaqahs []Circle
	Classes  []Named // those the caller leads
	Books    []d.Book
	Today    value.Date
}

// Circles lists the circles the caller teaches or manages, and the classes they lead.
func (s *Service) Circles(ctx context.Context) (Circles, error) {
	me, err := s.School.Caller(ctx, ReadHalaqah)
	if err != nil {
		return Circles{}, err
	}
	out := Circles{Today: me.Today}
	var all []d.Halaqah
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Books, err = tx.Books(ctx); err != nil {
			return err
		}
		all, err = tx.Halaqahs(ctx)
		return err
	}); err != nil {
		return out, err
	}
	mine := slices.DeleteFunc(all, func(h d.Halaqah) bool { return !me.teaches(h) })
	if out.Halaqahs, err = s.named(ctx, mine); err != nil {
		return out, err
	}
	reader, err := s.School.Caller(ctx, ReadProgress)
	if err != nil {
		return out, err
	}
	out.Classes, err = s.School.Led(ctx, reader)
	return out, err
}

func (s *Service) named(ctx context.Context, rows []d.Halaqah) ([]Circle, error) {
	staff, students := make([]value.ID, 0, len(rows)), []value.ID{}
	for _, h := range rows {
		staff, students = append(staff, h.Staff), append(students, h.Pupils...)
	}
	teachers, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, err
	}
	pupils, err := s.School.Students(ctx, students)
	if err != nil {
		return nil, err
	}
	out := make([]Circle, len(rows))
	for i, h := range rows {
		out[i] = Circle{Halaqah: h, Teacher: teachers[h.Staff], Members: []Named{}}
		for _, p := range pupils {
			if slices.Contains(h.Pupils, p.ID) {
				out[i].Members = append(out[i].Members, p)
			}
		}
	}
	return out, nil
}

// SaveCircle makes a circle, or changes the one with h.ID at version h.Version (FR-001).
func (s *Service) SaveCircle(ctx context.Context, h d.Halaqah) (Circle, error) {
	me, err := s.School.Caller(ctx, ManageHalaqah)
	if err != nil {
		return Circle{}, err
	}
	if !me.All {
		return Circle{}, d.ErrNotFound
	}
	if h, err = h.Clean(); err != nil {
		return Circle{}, err
	}
	if err := s.checkMembers(ctx, h, me.Today); err != nil {
		return Circle{}, err
	}
	action := "tahfizh.halaqah.update"
	if h.Version == 0 {
		h.ID, action = value.NewID(), "tahfizh.halaqah.create"
	}
	h.Version++
	if err := s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SaveHalaqah(ctx, h); err != nil {
			return err
		}
		if err := tx.SetPupils(ctx, h.ID, h.Pupils, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "tahfizh.halaqah", ID: h.ID, Fields: map[string]any{"pupils": len(h.Pupils), "archived": h.Archived}})
	}); err != nil {
		return Circle{}, err
	}
	rows, err := s.named(ctx, []d.Halaqah{h})
	if err != nil {
		return Circle{}, err
	}
	return rows[0], nil
}

func (s *Service) checkMembers(ctx context.Context, h d.Halaqah, today value.Date) error {
	if h.Archived {
		return nil
	}
	if err := s.School.CanTeach(ctx, h.Staff, today); err != nil {
		return err
	}
	found, err := s.School.Students(ctx, h.Pupils)
	if err != nil {
		return err
	}
	if len(found) != len(h.Pupils) {
		return d.ErrNotFound
	}
	return nil
}
