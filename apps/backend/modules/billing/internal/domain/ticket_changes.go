package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrTicketOpen       = errors.New("ticket is open")
	ErrTicketResolved   = errors.New("ticket resolved")
	ErrAlreadyResponded = errors.New("response already recorded")
	ErrPersonalData     = errors.New("personal data in support text")
	ErrTicketTime       = errors.New("invalid ticket time")
	ErrCalendar         = errors.New("support calendar unavailable")
	ErrTicketInvalid    = errors.New("invalid ticket")
	ErrTicketMissing    = errors.New("ticket missing")
	ErrTicketUnit       = errors.New("invalid ticket unit")
	ErrTicketKey        = errors.New("ticket key reused")
)

func CheckSupportText(s string) error {
	if value.HasContactOrID(s) {
		return ErrPersonalData
	}
	if utf8.RuneCountInString(strings.TrimSpace(s)) < 5 || utf8.RuneCountInString(s) > 500 {
		return ErrTicketInvalid
	}
	return nil
}

func (r CreateSupportTicketRequest) Validate(now time.Time) error {
	if r.ReceivedAt.After(now) || r.ReceivedAt.Before(now.Add(-7*24*time.Hour)) {
		return ErrTicketTime
	}
	if value.WorkingDaysBetween(value.DayOf(r.ReceivedAt), value.DayOf(now)) < 0 {
		return ErrCalendar
	}
	return CheckSupportText(r.Summary)
}

type TicketChange struct {
	Action     string
	Patch      UpdateSupportTicketRequest
	At         time.Time
	Resolution string
	// Since is when the school started to wait. Zero means since the contact.
	Since time.Time
}

func (r *SupportTicket) Apply(c TicketChange, now time.Time) error {
	if r.Status == "resolved" && c.Action != "reopen" {
		return ErrTicketResolved
	}
	switch c.Action {
	case "reopen":
		if r.Status != "resolved" {
			return ErrTicketOpen
		}
		r.Status, r.RespondedAt, r.ResolvedAt, r.FirstResponseWorkingMinutes = "open", nil, nil, nil
	case "update":
		if err := r.edit(c.Patch); err != nil {
			return err
		}
	case "respond":
		if r.Channel == ChannelApp {
			return ErrAnswerInApp
		}
		if r.RespondedAt != nil {
			return ErrAlreadyResponded
		}
		if c.At.After(now) || c.At.Before(r.ReceivedAt) {
			return ErrTicketTime
		}
		if err := r.respond(r.ReceivedAt, c.At); err != nil {
			return err
		}
	case "resolve":
		if err := r.resolve(c, now); err != nil {
			return err
		}
	default:
		return ErrTicketInvalid
	}
	r.Version++
	return nil
}
func (r *SupportTicket) respond(since, at time.Time) error {
	minutes := value.WorkingMinutesBetween(since, at, 8*time.Hour, 16*time.Hour)
	if minutes < 0 {
		return ErrCalendar
	}
	r.Status, r.RespondedAt, r.FirstResponseWorkingMinutes = "responded", &at, &minutes
	return nil
}

func (r *SupportTicket) edit(p UpdateSupportTicketRequest) error {
	// A question stays in the unit of the person who asked: only there they read it.
	if p == (UpdateSupportTicketRequest{}) || p.UnitID != nil && r.Channel == ChannelApp {
		return ErrTicketInvalid
	}
	if p.Summary != nil {
		if err := CheckSupportText(*p.Summary); err != nil {
			return err
		}
		r.Summary = *p.Summary
	}
	if p.UnitID != nil {
		r.UnitID = p.UnitID
	}
	if p.Category != nil {
		r.Category = *p.Category
	}
	if p.IncidentID != nil {
		r.IncidentID = p.IncidentID
	}
	return nil
}

func (r *SupportTicket) resolve(c TicketChange, now time.Time) error {
	if err := CheckSupportText(c.Resolution); err != nil {
		return err
	}
	if r.RespondedAt == nil {
		since := r.ReceivedAt
		if !c.Since.IsZero() {
			since = c.Since
		}
		if err := r.respond(since, now); err != nil {
			return err
		}
	}
	r.Status, r.ResolvedAt = "resolved", &now
	return nil
}
