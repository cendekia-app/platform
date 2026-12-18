// Package domain defines the prepaid credit rules of spec 0032.
package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrInsufficientCredit  = errors.New("billing: insufficient credit")
	ErrServiceUnavailable  = errors.New("billing: service has no current tariff")
	ErrOverConsume         = errors.New("billing: consumed quantity exceeds reservation")
	ErrReservationSettled  = errors.New("billing: reservation already settled differently")
	ErrInvalidQuantity     = errors.New("billing: quantity out of range")
	ErrReservationNotFound = errors.New("billing: reservation not found")
)

// Feature is a paid service sold as prepaid credit.
type Feature string

// The services credit pays for.
const (
	FeatureAI       Feature = "ai"
	FeatureWhatsApp Feature = "whatsapp"
	FeatureSMS      Feature = "sms"
)

// Reservation is credit held for a service before it is delivered.
type Reservation struct {
	ID       value.ID
	Feature  Feature
	Quantity int32
	Amount   value.Rupiah
}

// SettlementKind is how a reservation was settled.
type SettlementKind string

// The two ways a reservation is settled.
const (
	SettlementConsume SettlementKind = "consume"
	SettlementRelease SettlementKind = "release"
)

// Settlement is the single disposition of a reservation, returned again when
// the same disposition is replayed.
type Settlement struct {
	ID          value.ID // the consume or release entry
	Reservation value.ID
	Kind        SettlementKind
	Quantity    int32 // 0 for a release
	Amount      value.Rupiah
	EvidenceRef string
}

// Match enforces one disposition per reservation, including the provider evidence.
func (s Settlement) Match(kind SettlementKind, quantity int32, evidence string) error {
	if s.Kind != kind || s.Quantity != quantity || s.EvidenceRef != evidence {
		return ErrReservationSettled
	}
	return nil
}
