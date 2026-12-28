package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// maxSeats is the largest wave.
const maxSeats = 2000

// SeatMove is free seats that went from one track of a wave to another (0059/FR-022).
type SeatMove struct {
	ID, From, To value.ID
	Seats        int32
	Reason       string
	By           Person
	Track        string // of the other side, when one wave is read
}

// SameWave reports whether two intakes are tracks of one wave (0059/FR-004).
func (i Intake) SameWave(o Intake) bool {
	return i.ID != o.ID && i.Name == o.Name && i.Year.ID == o.Year.ID && i.Year.Grade == o.Year.Grade
}

// MoveSeats takes seats nobody has from one track and gives them to another. A track keeps at least one seat.
func MoveSeats(from, to *Intake, seats int32) error {
	switch {
	case !from.SameWave(*to):
		return &FieldError{"body.toIntakeId", "Pilih jalur lain dari gelombang yang sama"}
	case from.Status == IntakeDraft || to.Status == IntakeDraft: // the operator still changes the seats of a draft
		return ErrIntakeState
	case seats < 1 || to.Seats+seats > maxSeats:
		return &FieldError{"body.seats", "Isi jumlah kursi yang dipindahkan"}
	case seats > min(from.Free(), from.Seats-1):
		return ErrNoSeatToMove
	}
	from.Seats, to.Seats = from.Seats-seats, to.Seats+seats
	return nil
}
