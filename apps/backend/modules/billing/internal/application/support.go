package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type TicketFilter struct {
	Foundation     value.ID
	Status, Cursor string
	Limit          int
	From, Until    *time.Time
}
type TicketStore interface {
	List(context.Context, TicketFilter) (domain.SupportTicketPage, error)
	Get(context.Context, value.ID) (domain.SupportTicket, error)
	Create(context.Context, value.ID, string, domain.CreateSupportTicketRequest) (domain.SupportTicket, bool, error)
	Change(context.Context, value.ID, value.ID, int32, domain.TicketChange) (domain.SupportTicket, error)
}

// TicketDates converts inclusive school dates to a half-open instant range.
func TicketDates(from, to string) (*time.Time, *time.Time, error) {
	var start, end *time.Time
	for i, raw := range []string{from, to} {
		if raw == "" {
			continue
		}
		d, err := value.ParseDate(raw)
		if err != nil {
			return nil, nil, domain.ErrTicketInvalid
		}
		t := d.MidnightUTC().Add(-7 * time.Hour)
		if i == 0 {
			start = &t
		} else {
			t = t.Add(24 * time.Hour)
			end = &t
		}
	}
	if start != nil && end != nil && !start.Before(*end) {
		return nil, nil, domain.ErrTicketInvalid
	}
	return start, end, nil
}
