package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrInvalid = errors.New("invalid shuttle plan or passenger")
	ErrPapers  = errors.New("expired vehicle or licence")
	ErrOngoing = errors.New("still travelling")
	ErrClosed  = errors.New("no active journey")
	ErrMark    = errors.New("invalid passenger transition")
	ErrCount   = errors.New("passengers not accounted for")
	ErrCrew    = errors.New("wrong attendant")
	ErrBusy    = errors.New("another journey is using this crew, vehicle or pupil")
)

func (p ShuttlePlan) Students() []value.ID {
	ids := make([]value.ID, len(p.Riders))
	for i, r := range p.Riders {
		ids[i] = r.StudentID
	}
	return ids
}

func (p ShuttlePlan) Valid() bool {
	if strings.TrimSpace(p.Label) == "" || plate(p.Plate) == "" || p.DriverID == p.AttendantID || p.DriverID == (value.ID{}) || p.AttendantID == (value.ID{}) {
		return false
	}
	if len(p.Riders) == 0 || len(p.Riders) > int(p.Seats) || p.Seats > 100 {
		return false
	}
	seen := map[value.ID]bool{}
	for _, r := range p.Riders {
		if seen[r.StudentID] || r.StudentID == (value.ID{}) || strings.TrimSpace(r.Stop) == "" {
			return false
		}
		seen[r.StudentID] = true
	}
	return true
}

func plate(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), "")) }

func (p ShuttlePlan) Overlaps(q ShuttlePlan) bool {
	if plate(p.Plate) == plate(q.Plate) {
		return true
	}
	for _, id := range []value.ID{p.DriverID, p.AttendantID} {
		if id == q.DriverID || id == q.AttendantID {
			return true
		}
	}
	seen := map[value.ID]bool{}
	for _, r := range p.Riders {
		seen[r.StudentID] = true
	}
	for _, r := range q.Riders {
		if seen[r.StudentID] {
			return true
		}
	}
	return false
}

func (r ShuttleRoute) Open() bool { return r.Trip != nil && r.Trip.Finished == nil }

func (r *ShuttleRoute) Schedule(p ShuttlePlan) error {
	if r.Open() {
		return ErrOngoing
	}
	if !p.Valid() || (r.Version == 0 && p.Archived) {
		return ErrInvalid
	}
	if p.Archived {
		r.Plan.Archived = true
	} else {
		r.Plan = p
	}
	r.Trip = nil
	return nil
}

func (r *ShuttleRoute) Depart(input ShuttleDeparture, day value.Date, now time.Time) error {
	if r.Open() {
		return ErrOngoing
	}
	p := r.Plan
	if p.Archived || !p.Valid() {
		return ErrInvalid
	}
	if p.Licence.Before(day) || p.Inspection.Before(day) || p.Registration.Before(day) {
		return ErrPapers
	}
	trip := &ShuttleTrip{ID: value.NewID(), ShuttleDeparture: input, Day: day, Began: now}
	for _, rider := range p.Riders {
		trip.Roll = append(trip.Roll, Riding{StudentID: rider.StudentID})
	}
	r.Trip = trip
	return nil
}

// Observed comes from the phone. Allow small clock differences, never an observation from before this run.
func (r ShuttleRoute) Mark(input RiderMark, now time.Time) error {
	if !r.Open() {
		return ErrClosed
	}
	const skew = 5 * time.Minute
	if input.Observed.Before(r.Trip.Began.Add(-skew)) || input.Observed.After(now.Add(skew)) {
		return ErrMark
	}
	for i, passenger := range r.Trip.Roll {
		if passenger.StudentID == input.StudentID {
			return r.Trip.Roll[i].mark(input)
		}
	}
	return ErrInvalid
}

func (p *Riding) mark(m RiderMark) error {
	switch {
	case m.Event == "board" && p.Aboard == nil && !p.Absent:
		p.Aboard = &m.Observed
	case m.Event == "absent" && p.Aboard == nil && !p.Absent:
		p.Absent = true
	case m.Event == "alight" && p.Aboard != nil && p.Alighted == nil && !m.Observed.Before(*p.Aboard):
		p.Alighted = &m.Observed
	case m.Event == "reset" && (p.Aboard != nil || p.Absent):
		*p = Riding{StudentID: p.StudentID}
	default:
		return ErrMark
	}
	return nil
}

func (r ShuttleRoute) Finish(check ShuttleCheck, now time.Time) error {
	if !r.Open() {
		return ErrClosed
	}
	if !check.Swept {
		return ErrCount
	}
	for _, p := range r.Trip.Roll {
		if p.Alighted == nil && !p.Absent {
			return ErrCount
		}
	}
	r.Trip.Finished = &now
	return nil
}
