package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kinds of gate records.
const (
	Arrival = "arrival"
	Pickup  = "pickup"
)

// GateRecord is one arrival or one pickup. It is never changed, only voided.
type GateRecord struct {
	ID, Student, Class value.ID
	Day                value.Date
	Kind               string
	At                 time.Time
	Staff              *value.ID
	Collector          Collector
	IdentityChecked    bool
	Voided             bool
	VoidReason         string
}

// Void refuses a record that is already void or of another day (FR-008).
func (r GateRecord) Void(today value.Date, reason string) (GateRecord, error) {
	if r.Voided || r.Day != today {
		return r, ErrRecordDone
	}
	r.Voided, r.VoidReason = true, strings.TrimSpace(reason)
	if r.VoidReason == "" {
		return r, &FieldError{"body.reason", "Isi alasan pembatalan"}
	}
	return r, nil
}

// SamePickup reports whether a repeated request asks for the same pickup.
func (r GateRecord) SamePickup(student value.ID, guardian, permit *value.ID) bool {
	return r.Student == student && same(r.Collector.Guardian, guardian) && same(r.Collector.Permit, permit)
}
