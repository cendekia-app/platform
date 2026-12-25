package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// leaveDaysShown is how long a leave that ended stays in the lists of the staff.
const leaveDaysShown = 30

func ignoreNotResident(err error) error {
	if errors.Is(err, d.ErrNotResident) {
		return nil
	}
	return err
}

type (
	// LeaveOf is a leave with the pupil it is about.
	LeaveOf struct {
		d.Leave
		Pupil Named
	}
	Leaves struct {
		Items    []LeaveOf
		Holidays []d.Holiday // that reach the caller's residents
		At       time.Time
		Today    value.Date
	}
)

// Leaves lists the open leaves of the residents the caller takes care of, and those that ended in the last 30 days.
func (s *Service) Leaves(ctx context.Context) (Leaves, error) {
	me, err := s.School.Caller(ctx, ReadLeave)
	if err != nil {
		return Leaves{}, err
	}
	out := Leaves{At: me.At, Today: me.Today, Items: []LeaveOf{}}
	var rows []d.Leave
	if err := s.Store.Within(ctx, func(tx Session) error {
		mine, err := caredFor(ctx, tx, me)
		if err != nil {
			return err
		}
		since := me.At.AddDate(0, 0, -leaveDaysShown)
		if rows, err = tx.Leaves(ctx, since); err != nil {
			return err
		}
		if out.Holidays, err = holidaysFor(ctx, tx, me, since); err != nil {
			return err
		}
		rows = slices.DeleteFunc(rows, func(l d.Leave) bool { return !mine(l.Student) })
		return nil
	}); err != nil {
		return out, err
	}
	var pupils []value.ID
	for _, l := range rows {
		if !slices.Contains(pupils, l.Student) {
			pupils = append(pupils, l.Student)
		}
	}
	names, err := s.School.Students(ctx, pupils)
	if err != nil {
		return out, err
	}
	for _, l := range rows {
		if i := slices.IndexFunc(names, func(n Named) bool { return n.ID == l.Student }); i >= 0 {
			out.Items = append(out.Items, LeaveOf{Leave: l, Pupil: names[i]})
		}
	}
	return out, s.School.Seen(ctx, "listLeaves", "people.student", pupils)
}

// caredFor tells which pupils a caller reaches: everybody, or the residents of their dormitories.
func caredFor(ctx context.Context, tx DormitorySession, me Caller) (func(value.ID) bool, error) {
	if me.All {
		return func(value.ID) bool { return true }, nil
	}
	houses, err := tx.Dormitories(ctx)
	if err != nil {
		return nil, err
	}
	stays, err := tx.Stays(ctx)
	if err != nil {
		return nil, err
	}
	mine := map[value.ID]bool{}
	for _, x := range stays {
		mine[x.Student] = slices.ContainsFunc(houses, func(h d.Dormitory) bool { return h.ID == x.Dormitory && me.caresFor(h.Staff) })
	}
	return func(student value.ID) bool { return mine[student] }, nil
}

// resident answers ErrNotFound for a pupil the caller does not take care of, and ErrNotResident for one without a room.
func resident(ctx context.Context, tx DormitorySession, me Caller, student value.ID) error {
	mine, err := caredFor(ctx, tx, me)
	if err != nil {
		return err
	}
	if !mine(student) {
		return d.ErrNotFound
	}
	_, err = tx.StayOf(ctx, student)
	return err
}

// Agreeing lists the guardians of a resident; only the verified ones may agree to a leave.
func (s *Service) Agreeing(ctx context.Context, student value.ID) ([]Guardian, error) {
	me, err := s.School.Caller(ctx, AskLeave)
	if err != nil {
		return nil, err
	}
	if err := s.Store.Within(ctx, func(tx Session) error { return resident(ctx, tx, me, student) }); err != nil {
		return nil, err
	}
	out, err := s.School.Guardians(ctx, student, me.Today)
	if err != nil {
		return nil, err
	}
	return out, s.School.Seen(ctx, "getLeaveOptions", "people.student", []value.ID{student})
}

func (s *Service) verified(ctx context.Context, l d.Leave, today value.Date) (bool, error) {
	if l.Guardian == nil {
		return false, nil
	}
	guardians, err := s.School.Guardians(ctx, l.Student, today)
	return slices.ContainsFunc(guardians, func(g Guardian) bool { return g.ID == *l.Guardian && g.Verified }), err
}

// agreed asks for the word of a verified guardian, except for a child who is ill and goes with staff.
func (s *Service) agreed(ctx context.Context, l d.Leave, today value.Date) error {
	if l.Company == d.WithStaff {
		return nil
	}
	ok, err := s.verified(ctx, l, today)
	if err == nil && !ok {
		err = d.ErrUnverified
	}
	return err
}

// Ask records a leave on a guardian's word (FR-006), or a trip to a health facility that begins at once (FR-010).
func (s *Service) Ask(ctx context.Context, l d.Leave, key string) (d.Leave, bool, error) {
	me, err := s.School.Caller(ctx, AskLeave)
	if err != nil {
		return l, false, err
	}
	l.State = d.Asked
	if l.Company == d.WithStaff {
		l.Guardian, l.Via, l.Begins, l.State, l.WentAt = nil, "", me.Today, d.Outside, &me.At
	}
	if l, err = l.Clean(me.At, me.Today); err != nil {
		return l, false, err
	}
	var replay bool
	err = s.Store.Within(ctx, func(tx Session) error {
		if err := resident(ctx, tx, me, l.Student); err != nil {
			return err
		}
		if err := s.agreed(ctx, l, me.Today); err != nil {
			return err
		}
		l, replay, err = addLeave(ctx, tx, l, me.Account, me, key)
		return err
	})
	return l, replay, err
}

// addLeave writes a new leave once per key, for staff and guardians alike.
func addLeave(ctx context.Context, tx interface {
	LeaveSession
	Recorder
}, l d.Leave, by value.ID, me Caller, key string) (d.Leave, bool, error) {
	before, err := tx.LeaveByKey(ctx, l.Student, key)
	if err == nil {
		if before.Kind != l.Kind || before.Begins != l.Begins || !before.Due.Equal(l.Due) || before.Company != l.Company || before.Reason != l.Reason {
			return l, false, d.ErrKeyReused
		}
		return before, true, nil
	}
	if !errors.Is(err, d.ErrNotFound) {
		return l, false, err
	}
	l.ID, l.AskedAt = value.NewID(), me.At
	if err := tx.AddLeave(ctx, l, by, key); err != nil {
		return l, false, err
	}
	return l, false, tx.Record(ctx, Change{Action: "boarding.leave.create", Target: "boarding.leave", ID: l.ID, Fields: map[string]any{"kind": l.Kind, "company": l.Company}})
}

// Decide approves or refuses a request (FR-007).
func (s *Service) Decide(ctx context.Context, id value.ID, approved bool, note string) error {
	m := Mark{To: d.Approved, Note: note}
	if !approved {
		m.To = d.Refused
		if note == "" {
			return &d.FieldError{Field: "body.note", Message: "Isi alasan penolakan untuk wali"}
		}
	}
	return s.move(ctx, DecideLeave, id, m, func(_ Session, me Caller, l d.Leave) error { return in(me.At, l, d.Asked) })
}

// Go lets the pupil out after checking once more that they may (FR-008, FR-009).
func (s *Service) Go(ctx context.Context, id value.ID, checked bool) error {
	return s.move(ctx, PassGate, id, Mark{To: d.Outside, Checked: checked}, s.mayGo(ctx, checked))
}

func (s *Service) mayGo(ctx context.Context, checked bool) func(Session, Caller, d.Leave) error {
	return func(tx Session, me Caller, l d.Leave) error {
		if l.Holiday != nil {
			if _, err := holidayOf(ctx, tx, *l.Holiday, l.Student); err != nil {
				return err
			}
		}
		ok, err := s.verified(ctx, l, me.Today)
		if err != nil {
			return err
		}
		return l.MayGo(me.At, ok, checked)
	}
}

// Back records the return (FR-011).
func (s *Service) Back(ctx context.Context, id value.ID) error {
	return s.move(ctx, PassGate, id, Mark{To: d.Returned}, func(_ Session, me Caller, l d.Leave) error { return in(me.At, l, d.Outside) })
}

// Cancel ends a leave nobody used (FR-012).
func (s *Service) Cancel(ctx context.Context, id value.ID) error {
	return s.move(ctx, CancelLeave, id, Mark{To: d.Cancelled}, func(_ Session, me Caller, l d.Leave) error { return in(me.At, l, d.Asked, d.Approved) })
}

func in(now time.Time, l d.Leave, states ...string) error {
	if slices.Contains(states, l.Standing(now)) {
		return nil
	}
	return d.ErrMovedOn
}

// move takes one step with a leave the caller reaches, if may allows it.
func (s *Service) move(ctx context.Context, permission string, id value.ID, m Mark, may func(Session, Caller, d.Leave) error) error {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return err
	}
	m.By, m.At = me.Account, me.At
	return s.Store.Within(ctx, func(tx Session) error {
		l, err := tx.Leave(ctx, id)
		if err != nil {
			return err
		}
		if err := resident(ctx, tx, me, l.Student); err != nil {
			return err
		}
		if err := may(tx, me, l); err != nil {
			return err
		}
		return moveLeave(ctx, tx, l, m)
	})
}

// moveLeave takes one step and records it, for staff and guardians alike.
func moveLeave(ctx context.Context, tx interface {
	LeaveSession
	Recorder
}, l d.Leave, m Mark) error {
	if err := tx.MoveLeave(ctx, l, m); err != nil {
		return err
	}
	return tx.Record(ctx, Change{Action: "boarding.leave." + m.To, Target: "boarding.leave", ID: l.ID, Fields: map[string]any{"kind": l.Kind}})
}
