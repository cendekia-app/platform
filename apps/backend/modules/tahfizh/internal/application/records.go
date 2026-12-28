package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// writes returns the circle of a pupil the caller may record for (BR-003, BR-004).
func (s *Service) writes(ctx context.Context, student value.ID) (Caller, d.Halaqah, error) {
	me, h, err := s.circle(ctx, student, UpdateProgress)
	if err == nil && !me.teaches(h) {
		err = d.ErrNotFound
	}
	return me, h, err
}

// Hear records a deposit (FR-002).
func (s *Service) Hear(ctx context.Context, r d.Deposit, verses *d.Passage, key string) (d.Deposit, bool, error) {
	me, h, err := s.writes(ctx, r.Student)
	if err != nil {
		return r, false, err
	}
	books, err := s.books(ctx)
	if err != nil {
		return r, false, err
	}
	if r, err = d.Heard(r, verses, books, me.Today); err != nil {
		return r, false, err
	}
	r.ID, r.Halaqah, r.Staff, r.RecordedAt = value.NewID(), h.ID, optional(me.Staff), me.At
	replay := false
	err = s.Store.Within(ctx, func(tx Session) error {
		added, err := tx.AddDeposit(ctx, r, me.Account, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "tahfizh.deposit.create", Target: "people.student", ID: r.Student, Fields: map[string]any{"kind": r.Kind}})
		}
		before, err := tx.DepositByKey(ctx, r.Student, key)
		if err == nil && !before.SameAs(r) {
			err = d.ErrKeyReused
		}
		r, replay = before, true
		return err
	})
	return r, replay, err
}

// Examine records an exam of one or more juz, or of a book (FR-006, FR-014).
func (s *Service) Examine(ctx context.Context, e d.Exam, key string) (d.Exam, bool, error) {
	me, h, err := s.writes(ctx, e.Student)
	if err != nil {
		return e, false, err
	}
	books, err := s.books(ctx)
	if err != nil {
		return e, false, err
	}
	if e, err = e.Clean(books, me.Today); err != nil {
		return e, false, err
	}
	e.ID, e.Halaqah, e.Staff, e.RecordedAt = value.NewID(), h.ID, optional(me.Staff), me.At
	replay := false
	err = s.Store.Within(ctx, func(tx Session) error {
		added, err := tx.AddExam(ctx, e, me.Account, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "tahfizh.exam.create", Target: "people.student", ID: e.Student, Fields: map[string]any{"passed": e.Passed}})
		}
		before, err := tx.ExamByKey(ctx, e.Student, key)
		if err == nil && !before.SameAs(e) {
			err = d.ErrKeyReused
		}
		e, replay = before, true
		return err
	})
	return e, replay, err
}

// VoidDeposit takes a wrong deposit out of every sum (FR-008).
func (s *Service) VoidDeposit(ctx context.Context, id value.ID, reason string) error {
	var r d.Deposit
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		r, err = tx.Deposit(ctx, id)
		return err
	}); err != nil {
		return err
	}
	return s.void(ctx, r.Student, r.Voided, "tahfizh.deposit.void", reason, func(tx Session, me Caller, reason string) error {
		return tx.VoidDeposit(ctx, id, reason, me.Account, me.At)
	})
}

// VoidExam takes a wrong exam back (FR-008).
func (s *Service) VoidExam(ctx context.Context, id value.ID, reason string) error {
	var e d.Exam
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		e, err = tx.Exam(ctx, id)
		return err
	}); err != nil {
		return err
	}
	return s.void(ctx, e.Student, e.Voided, "tahfizh.exam.void", reason, func(tx Session, me Caller, reason string) error {
		return tx.VoidExam(ctx, id, reason, me.Account, me.At)
	})
}

func (s *Service) void(ctx context.Context, student value.ID, voided bool, action, reason string, write func(Session, Caller, string) error) error {
	me, _, err := s.writes(ctx, student)
	if err != nil {
		return err
	}
	if voided {
		return d.ErrVoided
	}
	if reason, err = d.VoidText(reason); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := write(tx, me, reason); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "people.student", ID: student})
	})
}

// Aim is a goal as a person types it.
type Aim struct {
	Learn *d.Passage
	Read  *d.Bookmark
	By    value.Date
}

// SetGoals gives pupils of the caller's circles one goal, or takes theirs away with nil (FR-007).
func (s *Service) SetGoals(ctx context.Context, students []value.ID, aim *Aim) error {
	me, err := s.School.Caller(ctx, UpdateProgress)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := mayAim(ctx, tx, me, students); err != nil {
			return err
		}
		var goal *d.Goal
		if aim != nil {
			books, err := tx.Books(ctx)
			if err != nil {
				return err
			}
			g, err := d.Aim(aim.Learn, aim.Read, aim.By, me.Today, books)
			if err != nil {
				return err
			}
			goal = &g
		}
		if err := tx.SaveGoals(ctx, students, goal, me.Account, me.At); err != nil {
			return err
		}
		for _, student := range students {
			if err := tx.Record(ctx, Change{Action: "tahfizh.goal.update", Target: "people.student", ID: student, Fields: map[string]any{"removed": goal == nil}}); err != nil {
				return err
			}
		}
		return nil
	})
}

// mayAim refuses a pupil without a circle and one of another teacher.
func mayAim(ctx context.Context, tx Session, me Caller, students []value.ID) error {
	circles, err := tx.Halaqahs(ctx)
	if err != nil {
		return err
	}
	for _, student := range students {
		i := slices.IndexFunc(circles, func(h d.Halaqah) bool { return slices.Contains(h.Pupils, student) })
		if i < 0 {
			return d.ErrNoHalaqah
		}
		if !me.teaches(circles[i]) {
			return d.ErrNotFound
		}
	}
	return nil
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}
