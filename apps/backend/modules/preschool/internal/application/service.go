package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// Service serves the staff of a unit.
type Service struct {
	School School
	Store  Store
}

// class returns a class the caller reaches under permission.
func (s *Service) class(ctx context.Context, id value.ID, permission string) (Caller, Named, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return me, Named{}, err
	}
	classes, err := s.reached(ctx, me)
	if err != nil {
		return me, Named{}, err
	}
	for _, c := range classes {
		if c.ID == id {
			return me, c, nil
		}
	}
	return me, Named{}, d.ErrNotFound
}

func (s *Service) reached(ctx context.Context, me Caller) ([]Named, error) {
	all, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	out := []Named{}
	for _, c := range all {
		if me.reaches(c.ID) {
			out = append(out, c)
		}
	}
	return out, nil
}

// child returns the class of a child the caller reaches under permission today.
func (s *Service) child(ctx context.Context, student value.ID, permission string) (Caller, value.ID, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return me, value.ID{}, err
	}
	class, err := s.School.ClassOf(ctx, student, me.Today)
	if err != nil {
		return me, class, err
	}
	if !me.reaches(class) {
		return me, class, d.ErrNotFound
	}
	return me, class, nil
}

func ids(rows []Named) []value.ID {
	out := make([]value.ID, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}
