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
	// Messages are the conversation of a question from the app. Other tickets have none.
	Messages(ctx context.Context, id value.ID) ([]domain.SupportMessage, error)
	// Answer writes to the person who asked, as actor. The key makes a retry return the ticket without writing again.
	Answer(ctx context.Context, actor, id value.ID, key, text string) (ticket domain.SupportTicket, again bool, err error)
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
