// Package application coordinates the permitted staff reads and homeroom work.
package application

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

var ErrStaff = errors.New("search: staff record required")

const (
	ManageRules  = "search.automation.manage"
	ManageTasks  = "search.follow_up.manage"
	ReadTimeline = "search.timeline.read"
)

type Viewer struct {
	Zone                            string
	Staff                           value.ID
	Today                           value.Date
	Principal, Counsellor, Homeroom bool
	Classes                         []value.ID
}

type School interface {
	Classes(context.Context, value.Date) ([]Choice, error)
	ClassOf(context.Context, value.ID, value.Date) (value.ID, error)
	Sources(context.Context, History) (map[string]bool, error)
	Viewer(context.Context, string, bool) (Viewer, error)
	Names(context.Context, []value.ID) (map[value.ID]string, error)
	Enrolled(context.Context, value.ID, value.Date) ([]value.ID, error)
	Seen(context.Context, string, []value.ID) error
}

type Store interface {
	History(context.Context, History) ([]Entry, error)
	Rules(context.Context) ([]d.Rule, error)
	Marks(context.Context, value.Date, value.Date) ([]d.Mark, error)
	Save(context.Context, value.ID, d.Rule) (d.Rule, error)
	Tasks(context.Context, []value.ID, value.Date) ([]d.Task, error)
	Task(context.Context, value.ID, []value.ID) (d.Task, error)
	Finish(context.Context, value.ID, value.ID, time.Time) error
}

type Service struct {
	School School
	Store  Store
	Clock  value.Clock
}

func (s *Service) Preview(ctx context.Context, r d.Rule) (int32, error) {
	by, err := s.School.Viewer(ctx, ManageRules, false)
	if err != nil {
		return 0, err
	}
	if !r.Valid() {
		return 0, d.ErrInvalid
	}
	first := by.Today.AddDays(-29)
	marks, err := s.Store.Marks(ctx, d.Monday(first), by.Today)
	if err != nil {
		return 0, err
	}
	count := len(r.Crossings(marks, first))
	if count > math.MaxInt32 {
		return 0, errors.New("search: preview exceeds supported count")
	}
	return int32(count), nil
}

func (s *Service) Save(ctx context.Context, r d.Rule) (d.Rule, error) {
	by, err := s.School.Viewer(ctx, ManageRules, true)
	if err != nil {
		return d.Rule{}, err
	}
	if !r.Valid() {
		return d.Rule{}, d.ErrInvalid
	}
	r.Changed = s.Clock.Now()
	return s.Store.Save(ctx, by.Staff, r)
}

func (s *Service) Rules(ctx context.Context) ([]d.Rule, []d.Task, error) {
	by, err := s.School.Viewer(ctx, ManageRules, false)
	if err != nil {
		return nil, nil, err
	}
	stored, err := s.Store.Rules(ctx)
	if err != nil {
		return nil, nil, err
	}
	settings := []d.Rule{{Kind: "alpa"}, {Kind: "late"}}
	for i, r := range settings {
		for _, saved := range stored {
			if r.Kind == saved.Kind {
				settings[i] = saved
			}
		}
	}
	log, err := s.tasks(ctx, by, "getAttendanceRules", by.Today.AddDays(-29))
	return settings, log, err
}

func (s *Service) Tasks(ctx context.Context) ([]d.Task, error) {
	by, err := s.School.Viewer(ctx, ManageTasks, false)
	if err != nil {
		return nil, err
	}
	return s.tasks(ctx, by, "listFollowUps", value.Date{})
}

// A teacher cannot open an old task for somebody who left the class.
func (s *Service) currentPupils(ctx context.Context, by Viewer, rows []d.Task) ([]d.Task, error) {
	current := map[value.ID]value.ID{}
	for _, class := range by.Classes {
		ids, e := s.School.Enrolled(ctx, class, by.Today)
		if e != nil {
			return nil, e
		}
		for _, id := range ids {
			current[id] = class
		}
	}
	kept := rows[:0]
	for _, v := range rows {
		if current[v.Student] == v.Class {
			kept = append(kept, v)
		}
	}
	return kept, nil
}

func (s *Service) tasks(ctx context.Context, by Viewer, op string, since value.Date) ([]d.Task, error) {
	rows, err := s.Store.Tasks(ctx, by.Classes, since)
	if err != nil {
		return nil, err
	}
	if since.IsZero() && len(rows) > 0 {
		rows, err = s.currentPupils(ctx, by, rows)
		if err != nil {
			return nil, err
		}
	}
	ids := make([]value.ID, len(rows))
	for i, v := range rows {
		ids[i] = v.Student
	}
	names, err := s.School.Names(ctx, ids)
	if err != nil {
		return nil, err
	}
	labels := map[value.ID]string{}
	if len(rows) > 0 {
		classes, e := s.School.Classes(ctx, by.Today)
		if e != nil {
			return nil, e
		}
		for _, class := range classes {
			labels[class.ID] = class.Name
		}
	}
	out := make([]d.Task, 0, len(rows))
	for _, t := range rows {
		if name, ok := names[t.Student]; ok {
			t.Name = name
			t.ClassName = labels[t.Class]
			out = append(out, t)
		}
	}
	if err = s.School.Seen(ctx, op, ids); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) Finish(ctx context.Context, id value.ID) error {
	by, err := s.School.Viewer(ctx, ManageTasks, true)
	if err != nil {
		return err
	}
	task, err := s.Store.Task(ctx, id, by.Classes)
	if err != nil {
		return err
	}
	ids, err := s.School.Enrolled(ctx, task.Class, by.Today)
	if err != nil {
		return err
	}
	for _, pupil := range ids {
		if task.Student == pupil {
			return s.Store.Finish(ctx, id, by.Staff, s.Clock.Now())
		}
	}
	return d.ErrMissing
}
