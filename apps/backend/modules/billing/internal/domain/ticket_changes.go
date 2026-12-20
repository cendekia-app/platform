package domain

import (
	"errors"
	"regexp"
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
	contact             = regexp.MustCompile(`(?i)[^\s@]+@[^\s@]+|(?:\+?62|0)[ .()\-]*[2-9](?:[ .()\-]*[0-9]){6,}|[0-9](?:[ .()\-]*[0-9]){9,}`)
)

func CheckSupportText(s string) error {
	if contact.MatchString(s) {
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
		if r.RespondedAt != nil {
			return ErrAlreadyResponded
		}
		if c.At.After(now) || c.At.Before(r.ReceivedAt) {
			return ErrTicketTime
		}
		if err := r.respond(c.At); err != nil {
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
func (r *SupportTicket) respond(at time.Time) error {
	minutes := value.WorkingMinutesBetween(r.ReceivedAt, at, 8*time.Hour, 16*time.Hour)
	if minutes < 0 {
		return ErrCalendar
	}
	r.Status, r.RespondedAt, r.FirstResponseWorkingMinutes = "responded", &at, &minutes
	return nil
}

func (r *SupportTicket) edit(p UpdateSupportTicketRequest) error {
	if p == (UpdateSupportTicketRequest{}) {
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
		if err := r.respond(now); err != nil {
			return err
		}
	}
	r.Status, r.ResolvedAt = "resolved", &now
	return nil
}
