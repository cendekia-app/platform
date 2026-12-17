package domain

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrEffectiveDatePassed = errors.New("billing: effective date must be after today")
	ErrTariffExists        = errors.New("billing: tariff already exists for service and date")
	ErrInvalidTariff       = errors.New("billing: invalid credit tariff")
)

// Unit labels for credit tariffs (spec 0032).
const (
	UnitMessage  = "message"
	UnitSegment  = "segment"
	Unit1kTokens = "1k_tokens"
)

const MaxTariffUnitPrice value.Rupiah = 10_000_000

// ValidFeature reports whether f is one of the prepaid credit services.
func ValidFeature(f Feature) bool {
	switch f {
	case FeatureAI, FeatureWhatsApp, FeatureSMS:
		return true
	default:
		return false
	}
}

// ValidUnitLabel reports whether u is one of the allowed tariff unit labels.
func ValidUnitLabel(u string) bool {
	switch u {
	case UnitMessage, UnitSegment, Unit1kTokens:
		return true
	default:
		return false
	}
}

// CreditTariff is a service's unit price in rupiah from an effective date (FR-003, FR-004).
type CreditTariff struct {
	ID            value.ID
	Feature       Feature
	UnitLabel     string
	UnitPrice     value.Rupiah
	EffectiveFrom value.Date
}

// Validate checks all invariants of a CreditTariff against today in Asia/Jakarta.
func (t CreditTariff) Validate(today value.Date) error {
	if !ValidFeature(t.Feature) {
		return fmt.Errorf("%w: feature", ErrInvalidTariff)
	}
	if !ValidUnitLabel(t.UnitLabel) {
		return fmt.Errorf("%w: unitLabel", ErrInvalidTariff)
	}
	if t.UnitPrice < 1 || t.UnitPrice > MaxTariffUnitPrice {
		return fmt.Errorf("%w: unitPrice", ErrInvalidTariff)
	}
	if t.EffectiveFrom.IsZero() {
		return fmt.Errorf("%w: effectiveFrom", ErrInvalidTariff)
	}
	if !t.EffectiveFrom.After(today) {
		return ErrEffectiveDatePassed
	}
	return nil
}

// CreditTariffPage is a cursor-paginated slice of tariffs ordered by service,
// newest effective date first, then ID.
type CreditTariffPage struct {
	Items      []CreditTariff
	NextCursor string
}
