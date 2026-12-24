package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// visitDaysShown is how far back the list of the health post goes. A pupil's own page shows everything.
const visitDaysShown = 30

type (
	// VisitOf is a visit with the pupil it is about.
	VisitOf struct {
		d.Visit
		Pupil Named
	}
	// Post is the health post as its keepers see it: the last visits and every resident they may write about.
	Post struct {
		Visits    []VisitOf
		Residents []Named
		Today     value.Date
	}
	// PupilHealth is all the post knows about a pupil.
	PupilHealth struct {
		Pupil  Named
		Note   d.HealthNote
		Visits []d.Visit
		Staff  map[value.ID]string
		Today  value.Date
		Me     value.ID
	}
)

// Keepers names who keeps the health post.
func (s *Service) Keepers(ctx context.Context) ([]Named, error) {
	if _, err := s.School.Caller(ctx, ReadKeepers); err != nil {
		return nil, err
	}
	var ids []value.ID
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		ids, err = tx.Keepers(ctx)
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

// SetKeepers replaces who keeps the health post (FR-013).
func (s *Service) SetKeepers(ctx context.Context, staff []value.ID) error {
	me, err := s.School.Caller(ctx, NameKeepers)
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
		if err := tx.SetKeepers(ctx, staff, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "boarding.health_keeper.update", Target: "org.unit", ID: me.Unit, Fields: map[string]any{"keepers": len(staff)}})
	})
}

// Post lists the visits of the last 30 days. The read is logged by visit, so the log does not say who was ill.
func (s *Service) Post(ctx context.Context) (Post, error) {
	me, err := s.School.Caller(ctx, ReadHealth)
	if err != nil {
		return Post{}, err
	}
	out := Post{Today: me.Today, Visits: []VisitOf{}}
	var visits []d.Visit
	var stays []d.Stay
	if err := s.Store.AsKeeper(ctx, me.Staff, func(tx HealthSession) (err error) {
		if visits, err = tx.Visits(ctx, me.At.AddDate(0, 0, -visitDaysShown)); err != nil {
			return err
		}
		stays, err = tx.Stays(ctx)
		return err
	}); err != nil {
		return out, err
	}
	ids, seen := []value.ID{}, make([]value.ID, len(visits))
	for _, x := range stays {
		ids = append(ids, x.Student)
	}
	for i, v := range visits {
		seen[i] = v.ID
		if !slices.Contains(ids, v.Student) {
			ids = append(ids, v.Student)
		}
	}
	names, err := s.School.Students(ctx, ids)
	if err != nil {
		return out, err
	}
	byID := make(map[value.ID]Named, len(names))
	for _, n := range names {
		byID[n.ID] = n
	}
	for _, v := range visits {
		out.Visits = append(out.Visits, VisitOf{Visit: v, Pupil: byID[v.Student]})
	}
	out.Residents = slices.DeleteFunc(names, func(n Named) bool {
		return !slices.ContainsFunc(stays, func(x d.Stay) bool { return x.Student == n.ID })
	})
	return out, s.School.Seen(ctx, "listHealthVisits", "boarding.health_visit", seen)
}

// Health opens all the post knows about one pupil (FR-015).
func (s *Service) Health(ctx context.Context, student value.ID) (PupilHealth, error) {
	me, err := s.School.Caller(ctx, ReadHealth)
	if err != nil {
		return PupilHealth{}, err
	}
	out := PupilHealth{Today: me.Today, Me: me.Staff}
	if err := s.Store.AsKeeper(ctx, me.Staff, func(tx HealthSession) (err error) {
		if out.Visits, err = tx.VisitsOf(ctx, student); err != nil {
			return err
		}
		if _, err := tx.StayOf(ctx, student); err != nil && len(out.Visits) == 0 {
			return err
		}
		out.Note, err = tx.Note(ctx, student)
		return err
	}); err != nil {
		return out, err
	}
	names, err := s.School.Students(ctx, []value.ID{student})
	if err != nil {
		return out, err
	}
	if len(names) == 0 {
		return out, d.ErrNotFound
	}
	out.Pupil = names[0]
	var staff []value.ID
	for _, v := range out.Visits {
		if v.Staff != nil {
			staff = append(staff, *v.Staff)
		}
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getStudentHealth", "people.student", []value.ID{student})
}

// RecordVisit writes down what the post did for a resident (FR-014).
func (s *Service) RecordVisit(ctx context.Context, v d.Visit, key string) (d.Visit, bool, error) {
	me, err := s.School.Caller(ctx, WriteHealth)
	if err != nil {
		return v, false, err
	}
	if v, err = v.Clean(me.At); err != nil {
		return v, false, err
	}
	v.ID, v.Staff = value.NewID(), &me.Staff
	replay := false
	err = s.Store.AsKeeper(ctx, me.Staff, func(tx HealthSession) error {
		if _, err := tx.StayOf(ctx, v.Student); err != nil {
			return err
		}
		added, err := tx.AddVisit(ctx, v, me.Account, me.At, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "boarding.health_visit.create", Target: "boarding.health_visit", ID: v.ID})
		}
		before, err := tx.VisitByKey(ctx, v.Student, key)
		if err != nil {
			return err
		}
		if before.Complaint != v.Complaint || before.Care != v.Care || before.Outcome != v.Outcome || !before.At.Equal(v.At) {
			return d.ErrKeyReused
		}
		v, replay = before, true
		return nil
	})
	return v, replay, err
}

// VoidVisit takes back a wrong record; only its writer may (FR-016).
func (s *Service) VoidVisit(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Caller(ctx, WriteHealth)
	if err != nil {
		return err
	}
	return s.Store.AsKeeper(ctx, me.Staff, func(tx HealthSession) error {
		v, err := tx.Visit(ctx, id)
		if err != nil {
			return err
		}
		if v.Staff == nil || *v.Staff != me.Staff {
			return d.ErrNotFound
		}
		if err := tx.VoidVisit(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "boarding.health_visit.void", Target: "boarding.health_visit", ID: id})
	})
}

// SetNote keeps allergies and conditions at version n.Version+1.
func (s *Service) SetNote(ctx context.Context, student value.ID, n d.HealthNote) error {
	me, err := s.School.Caller(ctx, WriteHealth)
	if err != nil {
		return err
	}
	n.Version++
	return s.Store.AsKeeper(ctx, me.Staff, func(tx HealthSession) error {
		if _, err := tx.StayOf(ctx, student); err != nil {
			return err
		}
		if err := tx.SaveNote(ctx, student, n, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "boarding.health_note.update", Target: "people.student", ID: student})
	})
}
