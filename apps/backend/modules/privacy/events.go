package privacy

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// RequestDueSoon is published when a data subject request nears or passes its due time (FR-023).
const RequestDueSoon = "privacy.request_due_soon"

// RequestDueSoonV1 is the payload of RequestDueSoon. Consumers: notify (principal and operator).
type RequestDueSoonV1 struct {
	UnitID    value.ID  `json:"unitId"`
	RequestID value.ID  `json:"requestId"`
	DueAt     time.Time `json:"dueAt"`
	Overdue   bool      `json:"overdue"`
}
