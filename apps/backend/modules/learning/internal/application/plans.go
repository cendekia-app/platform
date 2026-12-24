package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

// PlanPage is one page of plans. Me tells which plans the caller may change.
type PlanPage struct {
	Me    Person
	Items []d.Plan
	More  bool
}

// Plans lists what the caller may read, newest first.
func (s *Service) Plans(ctx context.Context, f PlanFilter) (PlanPage, error) {
	me, taught, err := s.reader(ctx, ReadPlans)
	if err != nil {
		return PlanPage{}, err
	}
	out, limit := PlanPage{Me: me}, f.Limit
	f.Reader, f.Subjects, f.Limit = me, pick(taught, subject), limit+1
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		out.Items, e = tx.Plans(ctx, f)
		return e
	})
	if len(out.Items) > limit {
		out.Items, out.More = out.Items[:limit], true
	}
	return out, err
}

// Plan opens one plan.
func (s *Service) Plan(ctx context.Context, id value.ID) (Person, d.Plan, error) {
	me, taught, err := s.reader(ctx, ReadPlans)
	if err != nil {
		return me, d.Plan{}, err
	}
	var out d.Plan
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		out, e = plan(ctx, tx, PlanFilter{Reader: me, Subjects: pick(taught, subject), ID: id})
		return e
	})
	return me, out, err
}

func plan(ctx context.Context, tx Session, f PlanFilter) (d.Plan, error) {
	f.Limit = 1
	found, err := tx.Plans(ctx, f)
	if err != nil {
		return d.Plan{}, err
	}
	if len(found) == 0 {
		return d.Plan{}, d.ErrNotFound
	}
	return found[0], nil
}

// AddPlan starts a plan for a subject the caller teaches.
func (s *Service) AddPlan(ctx context.Context, key string, p d.Plan) (Person, d.Plan, bool, error) {
	me, taught, err := s.writer(ctx, ReadPlans)
	if err != nil {
		return me, p, false, err
	}
	if p, err = p.Clean(); err != nil {
		return me, p, false, err
	}
	if !slices.Contains(pick(taught, subject), p.Subject) {
		return me, p, false, d.ErrSubject
	}
	p.ID, p.Author, p.CreatedAt, p.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Within(ctx, true, func(tx Session) error {
		added, err := tx.AddPlan(ctx, p, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "learning.plan.create", Target: "learning.plan", ID: p.ID, Fields: map[string]any{"shared": p.Shared}})
		}
		replay = true
		sent := p
		if p, err = tx.PlanByKey(ctx, me.Staff, key); err != nil {
			return err
		}
		if p.Version == 1 && (p.Subject != sent.Subject || p.Title != sent.Title) {
			return d.ErrKeyReused
		}
		return nil
	})
	return me, p, replay, err
}

// SavePlan changes the caller's own plan. Meetings that follow it show the change.
func (s *Service) SavePlan(ctx context.Context, version int32, p d.Plan) (Person, d.Plan, error) {
	me, taught, err := s.writer(ctx, ReadPlans)
	if err != nil {
		return me, p, err
	}
	if p, err = p.Clean(); err != nil {
		return me, p, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		old, err := plan(ctx, tx, PlanFilter{Reader: me, Mine: true, ID: p.ID})
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		if p.Subject != old.Subject && !slices.Contains(pick(taught, subject), p.Subject) {
			return d.ErrSubject
		}
		p.Author, p.CreatedAt, p.Version = old.Author, old.CreatedAt, old.Version+1
		if err := tx.SavePlan(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "learning.plan.update", Target: "learning.plan", ID: p.ID, Fields: map[string]any{"shared": p.Shared, "archived": p.Archived}})
	})
	return me, p, err
}

// mostDays keeps a schedule read to a month.
const mostDays = 31

// Schedule tells which meetings have a plan: the caller's own, or everybody's.
func (s *Service) Schedule(ctx context.Context, first, last value.Date) ([]Planned, error) {
	if last.Before(first) || last.After(first.AddDays(mostDays-1)) {
		return nil, &d.FieldError{Field: "query.to", Message: "Pilih paling lama 31 hari"}
	}
	me, taught, err := s.reader(ctx, ReadPlans)
	if err != nil {
		return nil, err
	}
	var out []Planned
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		out, e = tx.Schedule(ctx, first, last, pick(taught, teachingID), me.All)
		return e
	})
	return out, err
}

// SetPlan puts a plan the caller may read on their own meetings of its subject, or takes the plan off them.
func (s *Service) SetPlan(ctx context.Context, id value.ID, meetings []Meeting) error {
	me, taught, err := s.writer(ctx, ReadPlans)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, true, func(tx Session) error {
		var use d.Plan
		if id != (value.ID{}) {
			if use, err = plan(ctx, tx, PlanFilter{Reader: me, Subjects: pick(taught, subject), ID: id}); err != nil {
				return err
			}
		}
		for _, m := range meetings {
			i := slices.IndexFunc(taught, func(t Teaching) bool { return t.ID == m.Teaching })
			if i < 0 || id != (value.ID{}) && taught[i].Subject != use.Subject {
				return d.ErrClass
			}
		}
		if err := tx.SetPlan(ctx, id, meetings); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "learning.schedule.update", Target: "learning.meeting", ID: meetings[0].Teaching, Fields: map[string]any{"meetings": len(meetings), "planned": id != (value.ID{})}})
	})
}
