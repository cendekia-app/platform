package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// FR-022: moving seats never makes or loses one, and never takes a seat somebody has.
func TestMovedSeatsKeepTheirSum(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		track := func(name string) d.Intake {
			i := d.Intake{ID: value.NewID(), Name: "Gelombang 1", Track: name, Status: d.IntakeOpen, Seats: rapid.Int32Range(1, 2000).Draw(t, name)}
			i.Counts.Enrolled = rapid.Int32Range(0, i.Seats).Draw(t, name+" taken")
			return i
		}
		from, to := track("Zonasi"), track("Prestasi")
		seats, before := rapid.Int32Range(-1, 2001).Draw(t, "seats"), from.Seats+to.Seats
		err := d.MoveSeats(&from, &to, seats)
		if from.Seats+to.Seats != before || from.Seats < 1 || to.Seats > 2000 || from.Seats < from.Counts.Enrolled {
			t.Fatalf("%d and %d after moving %d (%v)", from.Seats, to.Seats, seats, err)
		}
	})
}
