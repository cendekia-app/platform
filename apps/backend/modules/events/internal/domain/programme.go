package domain

import (
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrCommittee = errors.New("not on this committee")
	ErrInvalid   = errors.New("invalid plan or booking")
	ErrSelf      = errors.New("cannot approve own plan")
	ErrCalendar  = errors.New("schedule changed")
	ErrFull      = errors.New("no places left")
	ErrDuplicate = errors.New("already registered")
	ErrLinked    = errors.New("schedule already has a programme")
	ErrStage     = errors.New("outside event window")
	ErrPending   = errors.New("incomplete roll or committee work")
)

const (
	Draft     = "draft"
	Open      = "open"
	Cancelled = "cancelled"
	Reported  = "reported"
)

type Schedule struct {
	Title      string
	Start, End value.Date
	Version    int32
}
type Actor struct {
	Account, Staff value.ID
	Day            value.Date
	All            bool
}
type Reservation struct {
	Seat                ProgrammeSeat
	Guardian, Authority value.ID
}

type Programme struct {
	Head         ProgrammeHead
	Plan         ProgrammeDraft
	Authors      []value.ID
	Done         []bool
	Reservations []Reservation
	ApprovedBy   value.ID
	Reason       *string
	Report       *ProgrammeReport
}

func blank(text string) bool { return strings.TrimSpace(text) == "" }

func (p Programme) Team() []value.ID {
	ids := make([]value.ID, 0, len(p.Plan.Tasks))
	for _, task := range p.Plan.Tasks {
		if !slices.Contains(ids, task.StaffID) {
			ids = append(ids, task.StaffID)
		}
	}
	return ids
}

func (plan ProgrammeDraft) validate(slot Schedule, eligible map[value.ID]bool) error {
	if blank(plan.Venue) || blank(plan.Proposal) || blank(plan.Funding) || plan.Capacity <= 0 || len(plan.Tasks) == 0 || plan.Budget < 0 {
		return ErrInvalid
	}
	for _, task := range plan.Tasks {
		if blank(task.Work) || task.Due.After(slot.End) || !eligible[task.StaffID] {
			return ErrInvalid
		}
	}

	return nil
}

func (p *Programme) Draft(by Actor, slot Schedule, plan ProgrammeDraft, eligible map[value.ID]bool) error {
	if !by.All {
		return ErrCommittee
	}
	if p.Head.Version > 0 && p.Head.Stage != Draft {
		return ErrStage
	}
	if slot.Version == 0 || slot.Version != plan.CalendarVersion || by.Day.After(slot.End) {
		return ErrCalendar
	}
	if err := plan.validate(slot, eligible); err != nil {
		return err
	}
	if p.Head.Version == 0 {
		p.Head.ID = value.NewID()
	}
	p.Head.Stage = Draft
	p.Head.Title, p.Head.StartsOn, p.Head.EndsOn = slot.Title, slot.Start, slot.End
	p.Head.Capacity = plan.Capacity
	p.Plan = plan
	p.Done = make([]bool, len(plan.Tasks))
	for _, id := range []value.ID{by.Staff, by.Account} {
		if !slices.Contains(p.Authors, id) {
			p.Authors = append(p.Authors, id)
		}
	}
	return nil
}

func (p *Programme) Approve(by Actor, confirmed bool) error {
	if !by.All || !confirmed {
		return ErrInvalid
	}
	if p.Head.Stage != Draft || by.Day.After(p.Head.EndsOn) {
		return ErrStage
	}
	if slices.Contains(p.Authors, by.Account) || slices.Contains(p.Authors, by.Staff) {
		return ErrSelf
	}
	p.Head.Stage = Open
	p.ApprovedBy = by.Staff
	return nil
}

func (p *Programme) Cancel(reason string) error {
	if p.Head.Stage != Draft && p.Head.Stage != Open {
		return ErrStage
	}
	if blank(reason) {
		return ErrInvalid
	}
	p.Head.Stage = Cancelled
	p.Reason = &reason
	return nil
}

func (p *Programme) Task(by Actor, task TaskProgress) error {
	if p.Head.Stage != Open {
		return ErrStage
	}
	if task.Index < 0 || int(task.Index) >= len(p.Done) {
		return ErrInvalid
	}
	if p.Plan.Tasks[task.Index].StaffID != by.Staff && !by.All {
		return ErrCommittee
	}
	p.Done[task.Index] = task.Done
	return nil
}
func (p *Programme) Close(day value.Date, summary ProgrammeReport) error {
	if p.Head.Stage != Open || day.Before(p.Head.EndsOn) {
		return ErrStage
	}
	if slices.Contains(p.Done, false) || slices.ContainsFunc(p.Reservations, func(r Reservation) bool { return r.Seat.Status == "waiting" }) {
		return ErrPending
	}
	if summary.Spent < 0 || blank(summary.Evidence) || blank(summary.Results) || blank(summary.Obstacles) || blank(summary.Next) {
		return ErrInvalid
	}
	p.Head.Stage = Reported
	p.Report = &summary
	return nil
}
