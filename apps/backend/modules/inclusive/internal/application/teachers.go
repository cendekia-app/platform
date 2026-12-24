package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

// Service serves the staff of a unit.
type Service struct {
	School School
	Store  Store
}

// Teachers names the special support teachers.
func (s *Service) Teachers(ctx context.Context) ([]Named, error) {
	if _, err := s.School.Caller(ctx, ReadTeachers); err != nil {
		return nil, err
	}
	var ids []value.ID
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		ids, err = tx.Teachers(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	names, err := s.School.StaffNames(ctx, ids)
	out := make([]Named, len(ids))
	for i, id := range ids {
		out[i] = Named{ID: id, Name: names[id]}
	}
	return out, err
}

// SetTeachers replaces who writes and reads plans (FR-001).
func (s *Service) SetTeachers(ctx context.Context, staff []value.ID) error {
	me, err := s.School.Caller(ctx, NameTeachers)
	if err != nil {
		return err
	}
	if !me.All {
		return d.ErrNotFound
	}
	for _, id := range staff {
		if err := s.School.Works(ctx, id, me.Today); err != nil {
			return err
		}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SetTeachers(ctx, staff, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "inclusive.support_teacher.update", Target: "org.unit", ID: me.Unit, Fields: map[string]any{"teachers": len(staff)}})
	})
}

type (
	// PupilHelp is what a teacher does for a pupil they teach.
	PupilHelp struct {
		Pupil
		Items  []d.Accommodation
		Review value.Date
	}
	Helps struct {
		Items []PupilHelp
		Today value.Date
	}
)

// Accommodations shows a teacher what was agreed for the pupils they teach, and the principal for everybody (FR-009).
func (s *Service) Accommodations(ctx context.Context) (Helps, error) {
	me, err := s.School.Caller(ctx, ReadAccommodations)
	if err != nil {
		return Helps{}, err
	}
	out := Helps{Today: me.Today, Items: []PupilHelp{}}
	pupils, err := s.reach(ctx, me)
	if err != nil || len(pupils) == 0 {
		return out, err
	}
	ids := make([]value.ID, len(pupils))
	for i, p := range pupils {
		ids[i] = p.ID
	}
	var helps []Help
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		helps, err = tx.Accommodations(ctx, ids, me.Today)
		return err
	}); err != nil {
		return out, err
	}
	byPupil := make(map[value.ID]Help, len(helps))
	for _, h := range helps {
		byPupil[h.Student] = h
	}
	var seen []value.ID
	for _, p := range pupils {
		if h, ok := byPupil[p.ID]; ok {
			out.Items = append(out.Items, PupilHelp{Pupil: p, Items: h.Items, Review: h.Review})
			seen = append(seen, p.ID)
		}
	}
	return out, s.School.Seen(ctx, "listAccommodations", seen)
}

func (s *Service) reach(ctx context.Context, me Caller) ([]Pupil, error) {
	switch {
	case me.All:
		return s.School.Pupils(ctx, me.Today)
	case me.Staff == (value.ID{}):
		return nil, nil
	}
	return s.School.TaughtBy(ctx, me.Staff, me.Today)
}
