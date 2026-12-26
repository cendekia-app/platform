package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

type (
	// Asked is a request with the movement it is about, and the member that has it.
	Asked struct {
		d.Correction
		Movement Kept
		Member   string
	}
	// Requests is what waits for a decision and what was decided lately.
	Requests struct {
		Items     []Asked
		Me        value.ID
		MayDecide bool
		Staff     map[value.ID]string
	}
)

// Corrections lists the requests of the cooperative (FR-009).
func (s *Service) Corrections(ctx context.Context) (Requests, error) {
	var out Requests
	var me Caller
	var members []Member
	if err := s.reading(ctx, func(caller Caller, tx Session) error {
		me = caller
		out.Me = me.Staff
		out.MayDecide = me.Staff != (value.ID{}) && me.may(ctx, tx, Caller.watches) == nil
		rows, err := tx.Corrections(ctx, me.At.AddDate(0, 0, -daysShown))
		if err != nil {
			return err
		}
		for _, c := range rows {
			m, err := tx.Movement(ctx, c.Movement)
			if err != nil {
				return err
			}
			out.Items = append(out.Items, Asked{Correction: c, Movement: m})
		}
		members, err = tx.Members(ctx)
		return err
	}); err != nil {
		return out, err
	}
	return out, s.nameRequests(ctx, me, members, &out)
}

func (s *Service) nameRequests(ctx context.Context, me Caller, members []Member, out *Requests) error {
	about := make([]Saver, 0, len(out.Items))
	at := make([]int, 0, len(out.Items))
	seen := make([]value.ID, len(out.Items))
	kept := make([]Kept, len(out.Items))
	for i, x := range out.Items {
		seen[i], kept[i] = x.ID, x.Movement
		for _, m := range members {
			if x.Movement.Member != nil && m.ID == *x.Movement.Member {
				about, at = append(about, Saver{Member: m}), append(at, i)
			}
		}
	}
	if err := s.name(ctx, me, about); err != nil {
		return err
	}
	for j, i := range at {
		out.Items[i].Member = about[j].Name
	}
	staff := recorders(kept)
	for _, x := range out.Items {
		staff = append(staff, x.RequestedBy)
		if x.DecidedBy != nil {
			staff = append(staff, *x.DecidedBy)
		}
	}
	var err error
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return err
	}
	return s.School.Seen(ctx, "listCoopCorrections", "coop.correction", seen)
}

// AskCorrection asks somebody else to reverse a wrong record.
func (s *Service) AskCorrection(ctx context.Context, movement value.ID, reason string) error {
	me, err := s.writer(ctx, AskCorrection)
	if err != nil {
		return err
	}
	c := d.Correction{ID: value.NewID(), Movement: movement, Reason: reason, RequestedBy: me.Staff, RequestedAt: me.At, State: d.Asked}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		if _, err := correctable(ctx, tx, movement); err != nil {
			return err
		}
		if err := tx.AddCorrection(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.correction.create", Target: "coop.correction", ID: c.ID, Fields: map[string]any{"movement": movement}})
	})
}

// correctable refuses a sale, and goods that moved again since they came in.
func correctable(ctx context.Context, tx Session, movement value.ID) (d.Movement, error) {
	m, err := tx.Movement(ctx, movement)
	if err != nil {
		return m.Movement, err
	}
	if !m.Correctable() {
		return m.Movement, d.ErrUncorrectable
	}
	if m.Kind != d.Goods {
		return m.Movement, nil
	}
	moved, err := tx.MovedAfter(ctx, m.Movement)
	if err == nil && moved {
		err = d.ErrUncorrectable
	}
	return m.Movement, err
}

// DecideCorrection reverses the record, or leaves it as it is.
func (s *Service) DecideCorrection(ctx context.Context, id value.ID, approve bool) error {
	me, err := s.writer(ctx, DecideCorrections)
	if err != nil {
		return err
	}
	return s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.watches); err != nil {
			return err
		}
		c, err := tx.Correction(ctx, id)
		if err != nil {
			return err
		}
		if c.State != d.Asked {
			return d.ErrDecided
		}
		if c.RequestedBy == me.Staff {
			return d.ErrOwnRequest
		}
		c.State, c.DecidedBy, c.DecidedAt = d.Refused, &me.Staff, &me.At
		if approve {
			c.State = d.Approved
			m, err := correctable(ctx, tx, c.Movement)
			if err != nil {
				return err
			}
			if err := tx.Undo(ctx, m, c); err != nil {
				return err
			}
		}
		if err := tx.Decide(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.correction." + c.State, Target: "coop.correction", ID: c.ID, Fields: map[string]any{"movement": c.Movement}})
	})
}
