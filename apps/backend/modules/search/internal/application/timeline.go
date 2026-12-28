package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

type Choice struct {
	ID   value.ID
	Name string
}

type Entry struct {
	Day          value.Date
	Kind, Detail string
	Balance      value.Rupiah
}

type History struct {
	Viewer
	Student, Class value.ID
	First          value.Date
	Allowed        map[string]bool
}

func (by Viewer) leads(class value.ID) bool {
	return class != (value.ID{}) && (by.Principal || by.Counsellor || slices.Contains(by.Classes, class))
}

func (s *Service) Classes(ctx context.Context) ([]Choice, error) {
	by, err := s.School.Viewer(ctx, ReadTimeline, false)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Classes(ctx, by.Today)
	if err != nil {
		return nil, err
	}
	out := []Choice{}
	for _, c := range classes {
		if by.leads(c.ID) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *Service) Pupils(ctx context.Context, class value.ID) ([]Choice, error) {
	by, err := s.School.Viewer(ctx, ReadTimeline, false)
	if err != nil {
		return nil, err
	}
	if !by.leads(class) {
		return nil, d.ErrMissing
	}
	ids, err := s.School.Enrolled(ctx, class, by.Today)
	if err != nil {
		return nil, err
	}
	names, err := s.School.Names(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Choice, 0, len(ids))
	for _, id := range ids {
		if name, ok := names[id]; ok {
			out = append(out, Choice{id, name})
		}
	}
	slices.SortStableFunc(out, func(x, y Choice) int { return cmp.Compare(x.Name, y.Name) })
	if err = s.School.Seen(ctx, "listTimelinePupils", ids); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) Timeline(ctx context.Context, id value.ID) ([]Entry, error) {
	by, err := s.School.Viewer(ctx, ReadTimeline, false)
	if err != nil {
		return nil, err
	}
	class, err := s.School.ClassOf(ctx, id, by.Today)
	if err != nil {
		return nil, err
	}
	if !by.leads(class) {
		return nil, d.ErrMissing
	}
	h := History{Viewer: by, Student: id, Class: class, First: by.Today.AddDays(-89)}
	h.Allowed, err = s.School.Sources(ctx, h)
	if err != nil {
		return nil, err
	}
	rows, err := s.Store.History(ctx, h)
	if err != nil {
		return nil, err
	}
	if err = s.School.Seen(ctx, "getStudentTimeline", []value.ID{id}); err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(x, y Entry) int {
		if x.Day.After(y.Day) {
			return -1
		}
		if x.Day.Before(y.Day) {
			return 1
		}
		return cmp.Or(cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Detail, y.Detail), cmp.Compare(x.Balance, y.Balance))
	})
	return rows, nil
}
