package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func NewReservation(req SeatRequest, authority value.ID) (Reservation, error) {
	r := Reservation{Seat: ProgrammeSeat{ID: value.NewID(), Status: "waiting"}}
	if req.Ticket != nil {
		if blank(*req.Ticket) || req.StudentID != nil || req.GuardianID != nil || req.Slip != nil || req.Signed {
			return Reservation{}, ErrInvalid
		}
		code := strings.TrimSpace(*req.Ticket)
		r.Seat.Ticket = &code
		return r, nil
	}
	if req.StudentID == nil || req.GuardianID == nil || !req.Signed || req.Slip == nil || blank(*req.Slip) || authority == (value.ID{}) {
		return Reservation{}, ErrInvalid
	}
	r.Seat.StudentID, r.Seat.Slip = req.StudentID, req.Slip
	r.Guardian, r.Authority = *req.GuardianID, authority
	return r, nil
}

func (p *Programme) Book(day value.Date, r Reservation) error {
	if p.Head.Stage != Open || day.After(p.Head.EndsOn) {
		return ErrStage
	}
	for _, other := range p.Reservations {
		a, b := other.Seat, r.Seat
		if a.StudentID != nil && b.StudentID != nil && *a.StudentID == *b.StudentID {
			return ErrDuplicate
		}
		if a.Ticket != nil && b.Ticket != nil && strings.EqualFold(*a.Ticket, *b.Ticket) {
			return ErrDuplicate
		}
	}
	if p.Head.Seats >= p.Head.Capacity {
		return ErrFull
	}
	p.Reservations = append(p.Reservations, r)
	p.Head.Seats++
	return nil
}

func (p *Programme) Withdraw(id value.ID) error {
	if p.Head.Stage != Open {
		return ErrStage
	}
	for i, r := range p.Reservations {
		if r.Seat.ID != id {
			continue
		}
		if r.Seat.Status == "present" {
			return ErrStage
		}
		p.Reservations = slices.Delete(p.Reservations, i, i+1)
		p.Head.Seats--
		return nil
	}
	return ErrInvalid
}

func (p *Programme) Mark(day value.Date, mark SeatMark) (Reservation, error) {
	if p.Head.Stage != Open || day.Before(p.Head.StartsOn) || day.After(p.Head.EndsOn) {
		return Reservation{}, ErrStage
	}
	for i, r := range p.Reservations {
		if r.Seat.ID != mark.SeatID {
			continue
		}
		status := "absent"
		if mark.Present {
			status = "present"
		}
		p.Reservations[i].Seat.Status = status
		return r, nil
	}
	return Reservation{}, ErrInvalid
}
