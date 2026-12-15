package notify

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// EmailQueued is published when Enqueue writes an email delivery. Consumer: notify's own sender.
const EmailQueued = "notify.email_queued"

// EmailBounced is published when a hard bounce or a complaint suppresses an address. Consumer: people (staff
// record flag).
const EmailBounced = "notify.email_bounced"

// EmailQueuedV1 is the payload of EmailQueued.
type EmailQueuedV1 struct {
	DeliveryID value.ID `json:"delivery_id"`
	UnitID     value.ID `json:"unit_id"`
}

// EmailBouncedV1 is the payload of EmailBounced. Kind is "hard_bounce" or "complaint".
type EmailBouncedV1 struct {
	UnitID     value.ID  `json:"unit_id"`
	StaffID    value.ID  `json:"staff_id"`
	Kind       string    `json:"kind" enum:"hard_bounce,complaint"`
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
}
