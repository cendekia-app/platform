package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

type bookingDouble struct {
	School
	Session
	authority value.ID
	denied    bool
}

func (f bookingDouble) Authority(context.Context, value.Date, value.ID, value.ID) (value.ID, error) {
	return f.authority, nil
}
func (f bookingDouble) Consent(context.Context, value.ID) error {
	if f.denied {
		return ErrStudent
	}
	return nil
}
func TestProgrammeMark(t *testing.T) {
	day, err := value.ParseDate("2026-11-21")
	if err != nil {
		t.Fatal(err)
	}
	student, authority, seat := value.NewID(), value.NewID(), value.NewID()
	for _, tc := range []struct {
		name            string
		day             value.Date
		denied, changed bool
		want            error
	}{
		{"approved", day, false, false, nil},
		{"too early", day.AddDays(-1), false, false, d.ErrStage},
		{"too late", day.AddDays(1), false, false, d.ErrStage},
		{"consent withdrawn", day, true, false, ErrStudent},
		{"changed authority", day, false, true, ErrStudent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := bookingDouble{authority: authority, denied: tc.denied}
			if tc.changed {
				f.authority = value.NewID()
			}
			p := d.Programme{Head: d.ProgrammeHead{Stage: d.Open, StartsOn: day, EndsOn: day}, Reservations: []d.Reservation{{Seat: d.ProgrammeSeat{StudentID: &student, ID: seat}, Authority: authority}}}
			s := Service{School: f}
			if got := s.register(t.Context(), f, Caller{Actor: d.Actor{Day: tc.day}}, Command{Body: d.SeatMark{SeatID: seat, Present: true}}, &p); !errors.Is(got, tc.want) {
				t.Fatalf("door check: %v", got)
			}
		})
	}
}
