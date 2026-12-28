package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// emailBouncedV1 mirrors notify.EmailBouncedV1 to avoid an import cycle
// (notify imports people).
type emailBouncedV1 struct {
	UnitID     value.ID  `json:"unit_id"`
	StaffID    value.ID  `json:"staff_id"`
	Kind       string    `json:"kind"`
	OccurredAt time.Time `json:"occurred_at"`
}

// EmailBounced consumes notify.email_bounced idempotently via people.inbox
// and flags the unit-assigned staff record (spec 0007, spec 0015).
func (s *StaffStore) EmailBounced(ctx context.Context, e event.Event) error {
	var p emailBouncedV1
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return event.Poison(fmt.Errorf("people email_bounced decode: %w", err))
	}
	if p.UnitID == (value.ID{}) || p.UnitID != e.UnitID || p.StaffID == (value.ID{}) {
		return event.Poison(fmt.Errorf("people email_bounced: invalid identifiers"))
	}
	if p.Kind != "hard_bounce" && p.Kind != "complaint" {
		return event.Poison(fmt.Errorf("people email_bounced: invalid kind %q", p.Kind))
	}
	at := p.OccurredAt
	if at.IsZero() {
		at = e.OccurredAt
	}
	return event.Once(ctx, s.pool, "people.mark_email_bounced", e, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT people.record_staff_email_bounce($1, $2, $3)`, p.StaffID, p.Kind, at); err != nil {
			return fmt.Errorf("record staff email bounce: %w", err)
		}
		return nil
	})
}
