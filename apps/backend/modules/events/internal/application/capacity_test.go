package application

import (
	"errors"
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

func TestProgrammeCapacity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := d.Programme{Head: d.ProgrammeHead{Stage: d.Open, Capacity: rapid.Int32Range(1, 20).Draw(t, "quota")}}
		for i := range 50 {
			if p.Head.Seats > 0 && rapid.Bool().Draw(t, "withdraw") {
				if err := p.Withdraw(p.Reservations[0].Seat.ID); err != nil {
					t.Fatal(err)
				}
			} else {
				ticket := fmt.Sprint(i)
				r, err := d.NewReservation(d.SeatRequest{Ticket: &ticket}, value.ID{})
				if err != nil {
					t.Fatal(err)
				}
				full := p.Head.Seats == p.Head.Capacity
				err = p.Book(p.Head.EndsOn, r)
				if !full && err != nil || full && !errors.Is(err, d.ErrFull) {
					t.Fatal("capacity mismatch")
				}
			}
			if int(p.Head.Seats) != len(p.Reservations) || p.Head.Seats > p.Head.Capacity {
				t.Fatal("overbooked")
			}
		}
	})
}
