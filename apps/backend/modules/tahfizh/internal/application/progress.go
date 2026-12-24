package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// depositsShown limits the list below a pupil's progress; the sums always cover all of them.
const depositsShown = 100

// Standing is a pupil with what their deposits add up to.
type Standing struct {
	Named
	d.Progress
	Goal *Goal
}

// Standings is one circle or class.
type Standings struct {
	Named
	Pupils []Standing
	Mine   bool // the caller may record for them
	Today  value.Date
}

// Halaqah shows a circle, for its teacher (FR-004).
func (s *Service) Halaqah(ctx context.Context, id value.ID) (Standings, error) {
	me, err := s.School.Caller(ctx, ReadProgress)
	if err != nil {
		return Standings{}, err
	}
	var h d.Halaqah
	if err := s.Store.Within(ctx, func(tx Session) error {
		all, err := tx.Halaqahs(ctx)
		for _, row := range all {
			if row.ID == id && me.teaches(row) {
				h = row
			}
		}
		return err
	}); err != nil {
		return Standings{}, err
	}
	if h.ID != id {
		return Standings{}, d.ErrNotFound
	}
	pupils, err := s.School.Students(ctx, h.Pupils)
	if err != nil {
		return Standings{}, err
	}
	return s.standings(ctx, me, Standings{Named: Named{ID: id, Name: h.Name}, Mine: true}, pupils)
}

// Class shows a class to the teacher who leads it.
func (s *Service) Class(ctx context.Context, id value.ID) (Standings, error) {
	me, err := s.School.Caller(ctx, ReadProgress)
	if err != nil {
		return Standings{}, err
	}
	led, err := s.School.Led(ctx, me)
	if err != nil {
		return Standings{}, err
	}
	for _, c := range led {
		if c.ID != id {
			continue
		}
		pupils, err := s.School.Pupils(ctx, id, me.Today)
		if err != nil {
			return Standings{}, err
		}
		return s.standings(ctx, me, Standings{Named: c}, pupils)
	}
	return Standings{}, d.ErrNotFound
}

func (s *Service) standings(ctx context.Context, me Caller, out Standings, pupils []Named) (Standings, error) {
	out.Today, out.Pupils = me.Today, make([]Standing, len(pupils))
	ids := make([]value.ID, len(pupils))
	for i, p := range pupils {
		ids[i] = p.ID
	}
	per := map[value.ID][]d.Deposit{}
	var goals map[value.ID]Goal
	if err := s.Store.Within(ctx, func(tx Session) error {
		rows, err := tx.Deposits(ctx, ids)
		if err != nil {
			return err
		}
		for _, r := range rows {
			per[r.Student] = append(per[r.Student], r)
		}
		goals, err = tx.Goals(ctx, ids)
		return err
	}); err != nil {
		return out, err
	}
	for i, p := range pupils {
		out.Pupils[i] = Standing{Named: p, Progress: d.Sum(per[p.ID])}
		if g, ok := goals[p.ID]; ok {
			out.Pupils[i].Goal = &g
		}
	}
	return out, s.School.Seen(ctx, "listTahfizhProgress", ids)
}

// PupilProgress is everything about one pupil.
type PupilProgress struct {
	Standing
	Circle   *Named
	Teacher  *value.ID // of the circle
	Deposits []d.Deposit
	Exams    []d.Exam
	Staff    map[value.ID]string
	Mine     bool
	Today    value.Date
}

// Pupil shows one pupil (FR-005).
func (s *Service) Pupil(ctx context.Context, student value.ID) (PupilProgress, error) {
	me, h, err := s.reads(ctx, student)
	if err != nil {
		return PupilProgress{}, err
	}
	names, err := s.School.Students(ctx, []value.ID{student})
	if err != nil {
		return PupilProgress{}, err
	}
	if len(names) != 1 {
		return PupilProgress{}, d.ErrNotFound
	}
	out := PupilProgress{Standing: Standing{Named: names[0]}, Today: me.Today}
	if h != nil {
		out.Circle, out.Teacher, out.Mine = &Named{ID: h.ID, Name: h.Name}, &h.Staff, me.teaches(*h)
	}
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Deposits, err = tx.Deposits(ctx, []value.ID{student}); err != nil {
			return err
		}
		if out.Exams, err = tx.Exams(ctx, student); err != nil {
			return err
		}
		goals, err := tx.Goals(ctx, []value.ID{student})
		if g, ok := goals[student]; ok {
			out.Goal = &g
		}
		return err
	}); err != nil {
		return out, err
	}
	out.Progress = d.Sum(out.Deposits)
	out.Deposits = out.Deposits[:min(len(out.Deposits), depositsShown)]
	if out.Staff, err = s.School.StaffNames(ctx, heardBy(out)); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getStudentTahfizh", []value.ID{student})
}

func heardBy(p PupilProgress) []value.ID {
	var out []value.ID
	if p.Teacher != nil {
		out = append(out, *p.Teacher)
	}
	for _, r := range p.Deposits {
		if r.Staff != nil {
			out = append(out, *r.Staff)
		}
	}
	for _, e := range p.Exams {
		if e.Staff != nil {
			out = append(out, *e.Staff)
		}
	}
	return out
}

// reads lets in the teacher of the pupil's circle and the teacher who leads their class. The circle is nil without one.
func (s *Service) reads(ctx context.Context, student value.ID) (Caller, *d.Halaqah, error) {
	me, h, err := s.circle(ctx, student, ReadProgress)
	switch {
	case err == nil && me.teaches(h):
		return me, &h, nil
	case err != nil && !errors.Is(err, d.ErrNoHalaqah):
		return me, nil, err
	}
	class, classErr := s.School.ClassOf(ctx, student, me.Today)
	if classErr != nil {
		return me, nil, classErr
	}
	if !me.leads(class) {
		return me, nil, d.ErrNotFound
	}
	if err != nil {
		return me, nil, nil
	}
	return me, &h, nil
}

func (s *Service) circle(ctx context.Context, student value.ID, permission string) (Caller, d.Halaqah, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return me, d.Halaqah{}, err
	}
	var h d.Halaqah
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		h, err = tx.HalaqahOf(ctx, student)
		return err
	})
	return me, h, err
}
