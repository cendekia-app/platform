package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// The lists below a pupil's progress are limited; the sums always cover everything.
const (
	depositsShown = 100
	examsShown    = 200
)

// Records are what the school wrote down about pupils, newest first, and the books they are about.
type Records struct {
	Certified map[value.ID]bool
	Deposits  []d.Deposit
	Exams     []d.Exam
	Books     []d.Book
}

// Learned is what the records of one pupil add up to, for staff and family alike.
type Learned struct {
	d.Progress
	Records
	Read   *d.Deposit // the last time they read from a book or the Quran
	ReadOn d.Place
	Goal   *d.Goal
	Today  value.Date
}

func (r Records) sum(goal *d.Goal, today value.Date) Learned {
	out := Learned{Progress: d.Sum(r.Deposits), Records: r, Goal: goal, Today: today}
	out.Read, out.ReadOn = d.ReadOn(r.Deposits, r.Exams, r.Books)
	out.Deposits, out.Exams = r.Deposits[:min(len(r.Deposits), depositsShown)], r.Exams[:min(len(r.Exams), examsShown)]
	return out
}

// records reads those of each pupil with their goals.
func records(ctx context.Context, tx Session, students []value.ID, books []d.Book) (func(value.ID, value.Date) Learned, error) {
	deposits, err := tx.Deposits(ctx, students)
	if err != nil {
		return nil, err
	}
	exams, err := tx.Exams(ctx, students)
	if err != nil {
		return nil, err
	}
	goals, err := tx.Goals(ctx, students)
	per := map[value.ID]Records{}
	for _, r := range deposits {
		of := per[r.Student]
		of.Deposits = append(of.Deposits, r)
		per[r.Student] = of
	}
	for _, e := range exams {
		of := per[e.Student]
		of.Exams = append(of.Exams, e)
		per[e.Student] = of
	}
	return func(student value.ID, today value.Date) Learned {
		of := per[student]
		of.Books = books
		var goal *d.Goal
		if g, ok := goals[student]; ok {
			goal = &g
		}
		return of.sum(goal, today)
	}, err
}

// Standing is a pupil with what they learned.
type Standing struct {
	Named
	Learned
}

// Standings is one circle or class.
type Standings struct {
	Named
	Pupils []Standing
	Books  []d.Book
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
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Books, err = tx.Books(ctx); err != nil {
			return err
		}
		of, err := records(ctx, tx, ids, out.Books)
		if err != nil {
			return err
		}
		for i, p := range pupils {
			out.Pupils[i] = Standing{Named: p, Learned: of(p.ID, me.Today)}
		}
		return nil
	}); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "listTahfizhProgress", ids)
}

// PupilProgress is everything about one pupil.
type PupilProgress struct {
	Standing
	Circle  *Named
	Teacher *value.ID // of the circle
	Staff   map[value.ID]string
	Mine    bool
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
	out := PupilProgress{Standing: Standing{Named: names[0]}}
	if h != nil {
		out.Circle, out.Teacher, out.Mine = &Named{ID: h.ID, Name: h.Name}, &h.Staff, me.teaches(*h)
	}
	if err := s.Store.Within(ctx, func(tx Session) error {
		books, err := tx.Books(ctx)
		if err != nil {
			return err
		}
		of, err := records(ctx, tx, []value.ID{student}, books)
		if err == nil {
			out.Learned = of(student, me.Today)
		}
		return err
	}); err != nil {
		return out, err
	}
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
	me, circle, err := s.circle(ctx, student, ReadProgress)
	var h *d.Halaqah
	switch {
	case err == nil:
		h = &circle
	case !errors.Is(err, d.ErrNoHalaqah):
		return me, nil, err
	}
	if h != nil && me.teaches(*h) {
		return me, h, nil
	}
	class, classErr := s.School.ClassOf(ctx, student, me.Today)
	if classErr != nil {
		return me, nil, classErr
	}
	if !me.leads(class) {
		return me, nil, d.ErrNotFound
	}
	return me, h, nil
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
