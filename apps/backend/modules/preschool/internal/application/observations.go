package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// Observed is a child with the number of observations per aspect.
type Observed struct {
	Named
	Counts map[string]int32
	Last   *value.Date
}

// ClassObservations is a class against the six aspects in a semester.
type ClassObservations struct {
	Class  Named
	Pupils []Observed
	Mine   bool // the caller may add observations
}

// ClassObservations shows which children were observed, and in what (FR-014).
func (s *Service) ClassObservations(ctx context.Context, class, semester value.ID) (ClassObservations, error) {
	me, c, err := s.class(ctx, class, ReadObservations)
	if err != nil {
		return ClassObservations{}, err
	}
	out := ClassObservations{Class: c}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return out, err
	}
	pupils, err := s.School.Pupils(ctx, class, me.Today)
	if err != nil {
		return out, err
	}
	var counts []AspectCount
	var last map[value.ID]value.Date
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if counts, err = tx.Counts(ctx, ids(pupils), term); err != nil {
			return err
		}
		last, err = tx.LastObserved(ctx, ids(pupils), term)
		return err
	}); err != nil {
		return out, err
	}
	out.Pupils = observed(pupils, counts, last)
	writer, err := s.School.Caller(ctx, WriteObservation)
	if err != nil {
		return out, err
	}
	out.Mine = writer.reaches(class)
	return out, s.School.Seen(ctx, "getClassObservations", ids(pupils))
}

func observed(pupils []Named, counts []AspectCount, last map[value.ID]value.Date) []Observed {
	out := make([]Observed, len(pupils))
	for i, p := range pupils {
		out[i] = Observed{Named: p, Counts: map[string]int32{}}
		if on, ok := last[p.ID]; ok {
			out[i].Last = &on
		}
		for _, c := range counts {
			if c.Student == p.ID {
				out[i].Counts[c.Aspect] = c.Count
			}
		}
	}
	return out
}

// Observations lists what was seen of one child in a semester, newest first.
func (s *Service) Observations(ctx context.Context, student, semester value.ID) (Caller, []d.Observation, error) {
	me, _, err := s.child(ctx, student, ReadObservations)
	if err != nil {
		return me, nil, err
	}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return me, nil, err
	}
	var out []d.Observation
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		out, err = tx.Observations(ctx, student, term)
		return err
	}); err != nil {
		return me, nil, err
	}
	return me, out, s.School.Seen(ctx, "listStudentObservations", []value.ID{student})
}

func (s *Service) author(ctx context.Context, student value.ID) (Caller, error) {
	me, _, err := s.child(ctx, student, WriteObservation)
	if err == nil && me.Staff == (value.ID{}) {
		err = d.ErrNoStaff
	}
	return me, err
}

// Observe records an observation (FR-013).
func (s *Service) Observe(ctx context.Context, o d.Observation, key string) (d.Observation, bool, error) {
	me, err := s.author(ctx, o.Student)
	if err != nil {
		return o, false, err
	}
	if o, err = o.Clean(me.Today); err != nil {
		return o, false, err
	}
	o.ID, o.Author, o.CreatedAt, o.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Within(ctx, func(tx Session) error {
		added, err := tx.AddObservation(ctx, o, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, observationChange("create", o))
		}
		before, err := tx.ObservationByKey(ctx, me.Staff, key)
		if err == nil && !before.SameAs(o) {
			err = d.ErrKeyReused
		}
		o, replay = before, true
		return err
	})
	return o, replay, err
}

func observationChange(what string, o d.Observation) Change {
	return Change{Action: "preschool.observation." + what, Target: "people.student", ID: o.Student, Fields: map[string]any{"aspects": len(o.Aspects)}}
}

// own returns an observation the caller wrote, about a child they still reach.
func (s *Service) own(ctx context.Context, id value.ID) (Caller, d.Observation, error) {
	var o d.Observation
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		o, err = tx.Observation(ctx, id)
		return err
	}); err != nil {
		return Caller{}, o, err
	}
	me, err := s.author(ctx, o.Student)
	if err == nil && o.Author != me.Staff {
		err = d.ErrNotFound
	}
	return me, o, err
}

// Revise changes the caller's own observation (FR-016). The child stays the same.
func (s *Service) Revise(ctx context.Context, id value.ID, version int32, next d.Observation) (d.Observation, error) {
	me, o, err := s.own(ctx, id)
	if err != nil {
		return o, err
	}
	if o.Version != version {
		return o, &d.VersionError{Current: o.Version}
	}
	o.On, o.Aspects, o.Text = next.On, next.Aspects, next.Text
	if o, err = o.Clean(me.Today); err != nil {
		return o, err
	}
	o.Version++
	return o, s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SaveObservation(ctx, o); err != nil {
			return err
		}
		return tx.Record(ctx, observationChange("update", o))
	})
}

// Discard takes the caller's own observation out of every view.
func (s *Service) Discard(ctx context.Context, id value.ID, version int32) error {
	me, o, err := s.own(ctx, id)
	if err != nil {
		return err
	}
	if o.Version != version {
		return &d.VersionError{Current: o.Version}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.DiscardObservation(ctx, id, version, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, observationChange("discard", o))
	})
}
