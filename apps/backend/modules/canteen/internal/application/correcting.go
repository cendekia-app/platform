package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

type (
	// Asked is a request with the movement it is about.
	Asked struct {
		d.Correction
		Movement Kept
	}
	// Requests is what waits for a decision and what was decided lately.
	Requests struct {
		Items  []Asked
		Me     value.ID
		Pupils map[value.ID]Pupil
		Staff  map[value.ID]string
		Stalls map[value.ID]string
	}
)

// Corrections lists the requests of the unit for who decides, and a keeper's own (FR-008).
func (s *Service) Corrections(ctx context.Context) (Requests, error) {
	me, err := s.School.Caller(ctx, ReadCorrections)
	if err != nil {
		return Requests{}, err
	}
	out := Requests{Me: me.Staff, Items: []Asked{}, Stalls: map[value.ID]string{}}
	if err := s.Store.Within(ctx, func(tx Session) error {
		if err := keeper(ctx, tx, me); err != nil {
			return err
		}
		rows, err := tx.Corrections(ctx, me.At.AddDate(0, 0, -daysShown))
		if err != nil {
			return err
		}
		for _, c := range rows {
			if !me.All && c.RequestedBy != me.Staff {
				continue
			}
			m, err := tx.Movement(ctx, c.Movement)
			if err != nil {
				return err
			}
			out.Items = append(out.Items, Asked{c, m})
		}
		stalls, err := tx.Stalls(ctx)
		for _, x := range stalls {
			out.Stalls[x.ID] = x.Name
		}
		return err
	}); err != nil {
		return out, err
	}
	return out, s.name(ctx, &out)
}

// name fills in who the requests are about and who handled them, and logs the read.
func (s *Service) name(ctx context.Context, out *Requests) (err error) {
	var students, staff []value.ID
	seen := make([]value.ID, 0, len(out.Items))
	for _, x := range out.Items {
		seen = append(seen, x.ID)
		staff = append(staff, x.RequestedBy, x.Movement.Staff)
		if x.Movement.Student != nil {
			students = append(students, *x.Movement.Student)
		}
		if x.Movement.From != nil {
			staff = append(staff, *x.Movement.From)
		}
		if x.DecidedBy != nil {
			staff = append(staff, *x.DecidedBy)
		}
	}
	if out.Pupils, err = s.School.PupilsByID(ctx, students); err != nil {
		return err
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return err
	}
	return s.School.Seen(ctx, "listPocketCorrections", "canteen.correction", seen)
}

// AskCorrection asks somebody else to reverse a wrong record.
func (s *Service) AskCorrection(ctx context.Context, movement value.ID, reason string) error {
	me, err := s.writer(ctx, AskCorrection)
	if err != nil {
		return err
	}
	c := d.Correction{ID: value.NewID(), Movement: movement, Reason: reason, RequestedBy: me.Staff, RequestedAt: me.At, State: d.Asked}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := keeper(ctx, tx, me); err != nil {
			return err
		}
		m, err := tx.Movement(ctx, movement)
		if err != nil {
			return err
		}
		if !m.Correctable() {
			return d.ErrUncorrectable
		}
		if err := tx.AddCorrection(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "canteen.correction.create", Target: "canteen.correction", ID: c.ID, Fields: map[string]any{"movement": movement}})
	})
}

// DecideCorrection reverses the record, or leaves it as it is.
func (s *Service) DecideCorrection(ctx context.Context, id value.ID, approve bool) error {
	me, err := s.writer(ctx, DecideCorrections)
	if err != nil {
		return err
	}
	return s.Store.Moving(ctx, func(tx Session) error {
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
			m, err := tx.Movement(ctx, c.Movement)
			if err != nil {
				return err
			}
			if err := tx.Undo(ctx, m.Movement, c); err != nil {
				return err
			}
		}
		if err := tx.Decide(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "canteen.correction." + c.State, Target: "canteen.correction", ID: c.ID, Fields: map[string]any{"movement": c.Movement}})
	})
}
