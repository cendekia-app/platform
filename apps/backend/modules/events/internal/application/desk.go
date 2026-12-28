package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

var (
	ErrAccount  = errors.New("staff record required")
	ErrOff      = errors.New("event plans unavailable to this account")
	ErrStudent  = errors.New("student not cleared")
	ErrConflict = errors.New("different event command")
	ErrMissing  = errors.New("unknown event")
)

type Stale struct{ Current int32 }

func (e *Stale) Error() string { return "the plan changed" }

type Caller struct {
	d.Actor
	Now time.Time
}
type School interface {
	Caller(context.Context, string) (Caller, error)
	Committee(context.Context, value.Date) ([]d.ProgrammeStaff, error)
	Authority(context.Context, value.Date, value.ID, value.ID) (value.ID, error)
	Pupils(context.Context, []value.ID) (map[value.ID]string, error)
	Seen(context.Context, string, []value.ID) error
}
type Store interface {
	Plans(context.Context, d.Actor) ([]d.ProgrammeHead, error)
	Within(context.Context, bool, func(Session) error) error
}
type Session interface {
	Retry(context.Context, string, []byte, time.Time) (d.ProgrammeSaved, bool, error)
	Current(context.Context, value.ID) (d.Programme, error)
	Slot(context.Context, value.ID) (d.Schedule, error)
	Consent(context.Context, value.ID) error
	Record(context.Context, Revision) error
}
type Service struct {
	School School
	Store  Store
}
type Command struct {
	ID          value.ID
	Version     int32
	Key, Action string
	Body        any
}
type Revision struct {
	Plan        d.Programme
	Caller      Caller
	Key, Action string
	Digest      []byte
}

func (s Service) ListEventPlans(ctx context.Context) (d.ProgrammeList, error) {
	by, err := s.School.Caller(ctx, ListEventPlans)
	out := d.ProgrammeList{Today: by.Day, Staff: []d.ProgrammeStaff{}}
	if err != nil {
		return out, err
	}
	out.Items, err = s.Store.Plans(ctx, by.Actor)
	if err != nil {
		return out, err
	}
	if by.All {
		out.Staff, err = s.School.Committee(ctx, by.Day)
		if err != nil {
			return out, err
		}
	}
	ids := make([]value.ID, 0, len(out.Items))
	for _, h := range out.Items {
		ids = append(ids, h.ID)
	}
	return out, s.School.Seen(ctx, "listEventPlans", ids)
}

func (s Service) ReadProgramme(ctx context.Context, id value.ID) (d.ProgrammeDesk, error) {
	by, err := s.School.Caller(ctx, ReadProgramme)
	var out d.ProgrammeDesk
	if err != nil {
		return out, err
	}
	var p d.Programme
	err = s.Store.Within(ctx, false, func(tx Session) error {
		var e error
		p, e = visible(ctx, tx, by, id)
		if e != nil {
			return e
		}
		slot, e := tx.Slot(ctx, p.Plan.CalendarID)
		out.Changed = slot.Version != p.Plan.CalendarVersion
		return e
	})
	if err != nil {
		return out, err
	}
	out.Me, out.Today = by.Staff, by.Day
	out.Head, out.Plan, out.Done, out.Reason, out.Report = p.Head, p.Plan, p.Done, p.Reason, p.Report
	out.Staff, err = s.team(ctx, by, p)
	if err != nil {
		return out, err
	}
	out.Seats, err = s.attendees(ctx, p, by.All)
	if err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "readProgramme", []value.ID{id})
}

func (s Service) team(ctx context.Context, by Caller, p d.Programme) ([]d.ProgrammeStaff, error) {
	staff, err := s.School.Committee(ctx, by.Day)
	if err != nil {
		return nil, err
	}
	ids := p.Team()
	return slices.DeleteFunc(staff, func(row d.ProgrammeStaff) bool { return !slices.Contains(ids, row.ID) }), nil
}

func (s Service) attendees(ctx context.Context, p d.Programme, office bool) ([]d.ProgrammeSeat, error) {
	ids := []value.ID{}
	for _, r := range p.Reservations {
		if r.Seat.StudentID != nil {
			ids = append(ids, *r.Seat.StudentID)
		}
	}
	var pupils map[value.ID]string
	if len(ids) > 0 {
		var err error
		pupils, err = s.School.Pupils(ctx, ids)
		if err != nil {
			return nil, err
		}
	}
	seats := make([]d.ProgrammeSeat, 0, len(p.Reservations))
	for _, r := range p.Reservations {
		seat := r.Seat
		if !office {
			seat.Slip = nil
		}
		if seat.StudentID != nil {
			if name := pupils[*seat.StudentID]; name != "" {
				seat.Pupil = &name
			}
		}
		seats = append(seats, seat)
	}
	return seats, nil
}

func visible(ctx context.Context, tx Session, by Caller, id value.ID) (d.Programme, error) {
	p, err := tx.Current(ctx, id)
	if err != nil {
		return p, err
	}
	if !by.All && !slices.Contains(p.Team(), by.Staff) {
		return d.Programme{}, ErrMissing
	}
	return p, nil
}
