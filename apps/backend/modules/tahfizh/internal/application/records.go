package application

import (
	"context"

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
func (s *Service) Hear(ctx context.Context, r d.Deposit, first, last d.Verse, key string) (d.Deposit, bool, error) {
	me, h, err := s.writes(ctx, r.Student)
	if err != nil {
		return r, false, err
	}
	if r, err = d.Heard(r, first, last, me.Today); err != nil {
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

// Examine records an exam of one or more juz (FR-006).
func (s *Service) Examine(ctx context.Context, e d.Exam, key string) (d.Exam, bool, error) {
	me, h, err := s.writes(ctx, e.Student)
	if err != nil {
		return e, false, err
	}
	if e, err = e.Clean(me.Today); err != nil {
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

// SetGoal sets what the pupil aims for, or removes it with nil (FR-007).
func (s *Service) SetGoal(ctx context.Context, student value.ID, g *Goal) error {
	me, _, err := s.writes(ctx, student)
	if err != nil {
		return err
	}
	fields := map[string]any{}
	if g != nil {
		if g.By.Before(me.Today) {
			return &d.FieldError{Field: "body.goal", Message: "Pilih hari ini atau setelahnya"}
		}
		fields["juz"] = g.Juz
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SaveGoal(ctx, student, g, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "tahfizh.goal.update", Target: "people.student", ID: student, Fields: fields})
	})
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}
