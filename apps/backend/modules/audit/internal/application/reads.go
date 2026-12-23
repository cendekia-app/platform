package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Read describes a sensitive response. Only the first 200 identifiers are retained.
type Read struct {
	Operation, Purpose, TargetType string
	TargetIDs                      []value.ID
	SupportGrantID                 *value.ID
	TargetCount                    int32
}

type ReadEntry struct {
	ID    value.ID
	At    time.Time
	Actor Actor
	Read
}

type ReadFilter struct {
	From, To, Subject string
	Target            *value.ID
	Before            *ReadEntry
	Limit             int32
}
