package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// holidaysFor lists the holidays of the dormitories a caller takes care of.
func holidaysFor(ctx context.Context, tx Session, me Caller, after time.Time) ([]d.Holiday, error) {
	out, err := tx.Holidays(ctx, after)
	if err != nil || me.All {
		return out, err
	}
	houses, err := tx.Dormitories(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(h d.Holiday) bool {
		return !slices.ContainsFunc(houses, func(x d.Dormitory) bool { return h.Covers(x.ID) && me.caresFor(x.Staff) })
	}), nil
}

// holidayOf answers ErrMayNotGo for a pupil whose dormitory the holiday does not reach.
func holidayOf(ctx context.Context, tx Session, id, student value.ID) (d.Holiday, error) {
	h, err := tx.Holiday(ctx, id)
	if err != nil {
		return h, err
	}
	stay, err := tx.StayOf(ctx, student)
	if err == nil && !h.Covers(stay.Dormitory) {
		err = d.ErrMayNotGo
	}
	return h, err
}

// SaveHoliday makes a holiday, or changes the one with h.ID at version h.Version (FR-019, FR-023).
func (s *Service) SaveHoliday(ctx context.Context, h d.Holiday) (value.ID, error) {
	me, err := s.School.Caller(ctx, ManageDormitory)
	if err != nil {
		return h.ID, err
	}
	if !me.All {
		return h.ID, d.ErrNotFound
	}
	if h, err = h.Clean(me.At); err != nil {
		return h.ID, err
	}
	action := "boarding.holiday.update"
	if h.Version == 0 {
		h.ID, action = value.NewID(), "boarding.holiday.create"
	}
	h.Version++
	return h.ID, s.Store.Within(ctx, func(tx Session) error {
		houses, err := tx.Dormitories(ctx)
		if err != nil {
			return err
		}
		if !h.Cancelled && slices.ContainsFunc(h.Dormitories, func(id value.ID) bool {
			return !slices.ContainsFunc(houses, func(x d.Dormitory) bool { return x.ID == id })
		}) {
			return d.ErrNotFound
		}
		if err := tx.SaveHoliday(ctx, h, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "boarding.holiday", ID: h.ID, Fields: map[string]any{"dormitories": len(h.Dormitories), "cancelled": h.Cancelled}})
	})
}

// GoHome records that a resident goes on a holiday with somebody the portal did not name before: with whom, and on which
// guardian's word (FR-021).
func (s *Service) GoHome(ctx context.Context, holiday value.ID, l d.Leave, key string) (d.Leave, bool, error) {
	me, err := s.School.Caller(ctx, PassGate)
	if err != nil {
		return l, false, err
	}
	var replay bool
	err = s.Store.Within(ctx, func(tx Session) error {
		if err := resident(ctx, tx, me, l.Student); err != nil {
			return err
		}
		h, err := holidayOf(ctx, tx, holiday, l.Student)
		if err != nil {
			return err
		}
		if l, err = h.Leave(l).Accompanied(); err != nil {
			return err
		}
		ok, err := s.verified(ctx, l, me.Today)
		if err != nil {
			return err
		}
		if err := l.MayGo(me.At, ok, l.Checked); err != nil {
			return err
		}
		l.State, l.WentAt = d.Outside, &me.At
		l, replay, err = replacePickup(ctx, tx, l, me.Account, me, key)
		return err
	})
	return l, replay, err
}

// replacePickup writes a leave of a holiday in place of the one that waits, if the pupil is not away on it already.
func replacePickup(ctx context.Context, tx interface {
	LeaveSession
	Recorder
}, l d.Leave, by value.ID, me Caller, key string) (d.Leave, bool, error) {
	open, err := tx.Leaves(ctx, me.At)
	if err != nil {
		return l, false, err
	}
	for _, x := range open {
		if x.Student != l.Student || x.Holiday == nil || *x.Holiday != *l.Holiday {
			continue
		}
		switch x.State {
		case d.Outside:
			if l.State == d.Asked {
				return l, false, d.ErrMovedOn
			}
		case d.Asked:
			if err := moveLeave(ctx, tx, x, Mark{To: d.Cancelled, By: by, At: me.At}); err != nil {
				return l, false, err
			}
		}
	}
	return addLeave(ctx, tx, l, by, me, key)
}

// TravelTogether records that pupils leave in a group, all of them or none. It follows what their guardians said in the
// portal. A pupil somebody fetches goes one by one, so that staff see who takes them along (FR-021).
func (s *Service) TravelTogether(ctx context.Context, holiday value.ID, students []value.ID) error {
	may := s.mayGo(ctx, false)
	return s.together(ctx, holiday, students, d.Asked, d.Outside, func(tx Session, me Caller, l d.Leave) error {
		if l.Company != d.Alone {
			return d.ErrMayNotGo
		}
		return may(tx, me, l)
	})
}

// HomeAgain records that pupils are back from a holiday, all of them or none (FR-022).
func (s *Service) HomeAgain(ctx context.Context, holiday value.ID, students []value.ID) error {
	return s.together(ctx, holiday, students, d.Outside, d.Returned, func(Session, Caller, d.Leave) error { return nil })
}

func (s *Service) together(ctx context.Context, holiday value.ID, students []value.ID, from, to string, may func(Session, Caller, d.Leave) error) error {
	me, err := s.School.Caller(ctx, PassGate)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		mine, err := caredFor(ctx, tx, me)
		if err != nil {
			return err
		}
		open, err := tx.Leaves(ctx, me.At)
		if err != nil {
			return err
		}
		for _, student := range students {
			if !mine(student) {
				return d.ErrNotFound
			}
			i := slices.IndexFunc(open, func(l d.Leave) bool {
				return l.Student == student && l.State == from && l.Holiday != nil && *l.Holiday == holiday
			})
			if i < 0 {
				return d.ErrMovedOn
			}
			if err := may(tx, me, open[i]); err != nil {
				return err
			}
			if err := moveLeave(ctx, tx, open[i], Mark{To: to, By: me.Account, At: me.At}); err != nil {
				return err
			}
		}
		return nil
	})
}
