package application

import (
	"bytes"
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// MoveSeats gives free seats of one track to another track of the same wave (0059/FR-022). A proposal that waits for either of them
// is stale after it, because its places no longer fit.
func (s *Service) MoveSeats(ctx context.Context, id value.ID, version int32, to value.ID, seats int32, reason string) (d.Intake, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return d.Intake{}, err
	}
	if reason, err = d.Reason(reason, "body.reason"); err != nil {
		return d.Intake{}, err
	}
	var out d.Intake
	err = s.Store.Within(ctx, true, func(q Session) error {
		// Held in one order, so two moves in opposite directions never wait for each other.
		pair := []value.ID{id, to}
		slices.SortFunc(pair, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
		held := make(map[value.ID]*d.Intake, len(pair))
		for _, one := range pair {
			i, err := q.Hold(ctx, one, s.today())
			if err != nil {
				return err
			}
			held[one] = &i
		}
		if v := held[id].Version; v != version {
			return &d.VersionError{Current: v}
		}
		if err := d.MoveSeats(held[id], held[to], seats); err != nil {
			return err
		}
		move := d.SeatMove{ID: value.NewID(), From: id, To: to, Seats: seats, Reason: reason, By: by}
		if err := q.AddSeatMove(ctx, move); err != nil {
			return err
		}
		for _, one := range pair {
			if err := q.SaveIntake(ctx, *held[one]); err != nil {
				return err
			}
			if err := q.Record(ctx, intakeChange("admission.intake.publish", *held[one])); err != nil {
				return err
			}
		}
		out, err = one(q.Intakes(ctx, id, s.today()))
		return err
	})
	return out, err
}
