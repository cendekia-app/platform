package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Difference is the amount still owed by the holder. A negative value is a surplus.
func (h Handover) Difference() value.Rupiah { return h.Expected - h.Counts[len(h.Counts)-1].Amount }

type CashDifference struct {
	ID, SourceID, Cash   value.ID
	Holder               *value.ID
	HolderName           string
	Kind, Source, Status string
	Amount, Outstanding  value.Rupiah
	On                   value.Date
	Created              time.Time
	Version              int32
}

func (d *CashDifference) Settle(amount value.Rupiah, version int32) error {
	if d.Kind != "shortage" {
		return ErrNotShortage
	}
	if version != d.Version {
		return ErrStaleVersion
	}
	if amount <= 0 || amount > 1_000_000_000_000 {
		return ErrCashInvalid
	}
	if amount > d.Outstanding {
		return ErrOverpayment
	}
	d.Outstanding -= amount
	if d.Outstanding == 0 {
		d.Status = "settled"
	}
	d.Version++
	return nil
}

type Settlement struct {
	ID, DifferenceID, CreatedBy value.ID
	Amount, Outstanding         value.Rupiah
	On                          value.Date
	Created                     time.Time
}
