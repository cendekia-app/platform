package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const supportAnsweredEvent = "billing.support_answered"

// supportAnsweredPayload mirrors billing.SupportAnsweredV1.
type supportAnsweredPayload struct {
	AccountID  value.ID `json:"accountId"`
	QuestionID value.ID `json:"questionId"`
}

func (s *Tickets) Messages(ctx context.Context, id value.ID) ([]domain.SupportMessage, error) {
	var out []domain.SupportMessage
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		if _, err := scanTicket(tx.QueryRow(ctx, ticketSelect+"WHERE id=$1", id)); err != nil {
			return err
		}
		var err error
		out, err = db.List(ctx, db.TenantTx{Tx: tx}, "read messages", messagesOf, []any{id}, scanSupportMessage)
		return err
	})
	return out, err
}

func (s *Tickets) Answer(ctx context.Context, actor, id value.ID, key, text string) (r domain.SupportTicket, again bool, err error) {
	if err = domain.CheckMessage(text, 1); err != nil {
		return r, false, err
	}
	err = db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		if r, err = scanTicket(tx.QueryRow(ctx, ticketSelect+"WHERE id=$1 FOR UPDATE", id)); err != nil {
			return err
		}
		var before string
		err = tx.QueryRow(ctx, `SELECT body FROM billing.support_message WHERE ticket_id=$1 AND account_id=$2 AND submission_key=$3`, id, actor, key).Scan(&before)
		switch {
		case err == nil && before != text:
			return domain.ErrTicketKey
		case err == nil:
			again = true
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("find request key: %w", err)
		}
		now := s.Clock.Now()
		since, err := waitingSince(ctx, tx, r)
		if err != nil {
			return err
		}
		if err := r.Answer(since, now); err != nil {
			return err
		}
		if err := s.save(ctx, tx, r, actor, domain.TicketChange{Action: "respond"}, now); err != nil {
			return err
		}
		return s.tell(ctx, tx, r, actor, key, text, now)
	})
	return r, again, err
}

// waitingSince is when the person sent the first message that Cendekia has not answered. A ticket from another channel
// waits since the contact.
func waitingSince(ctx context.Context, tx pgx.Tx, r domain.SupportTicket) (time.Time, error) {
	since := r.ReceivedAt
	if r.Channel != domain.ChannelApp {
		return since, nil
	}
	err := tx.QueryRow(ctx, `SELECT coalesce(min(m.sent_at),$2) FROM billing.support_message m WHERE m.ticket_id=$1 AND m.from_school
 AND NOT EXISTS (SELECT FROM billing.support_message a WHERE a.ticket_id=$1 AND NOT a.from_school AND a.sent_at>=m.sent_at)`, r.ID, since).Scan(&since)
	if err != nil {
		return since, fmt.Errorf("find how long the school waits: %w", err)
	}
	return since, nil
}

// tell writes a message of Cendekia and lets the person who asked know (FR-014).
func (s *Tickets) tell(ctx context.Context, tx pgx.Tx, r domain.SupportTicket, actor value.ID, key, text string, now time.Time) error {
	if _, err := tx.Exec(ctx, `INSERT INTO billing.support_message(id,ticket_id,unit_id,from_school,account_id,body,submission_key,sent_at)
 VALUES($1,$2,$3,false,$4,$5,$6,$7)`, value.NewID(), r.ID, r.UnitID, actor, text, key, now); err != nil {
		return fmt.Errorf("save answer: %w", err)
	}
	// Whoever asked is who created the ticket.
	ev, err := event.New(supportAnsweredEvent, *r.UnitID, now, supportAnsweredPayload{AccountID: r.CreatedBy, QuestionID: r.ID})
	if err != nil {
		return fmt.Errorf("tell about an answer: %w", err)
	}
	return event.Publish(ctx, tx, billingSchema, ev)
}
