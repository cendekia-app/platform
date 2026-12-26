package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// CollectionTerms binds one received payment to the bill and price quoted at issuance.
type CollectionTerms struct {
	Channel                     string
	Quoted, Balance, Received   value.Rupiah
	Expires, PaidAt             time.Time
	Claimed, Changed, Permitted bool
}

// Apply never changes the gross credit. The caller keeps the difference in suspense.
func (t CollectionTerms) Apply() (value.Rupiah, string) {
	switch {
	case !t.Permitted:
		return 0, "unavailable"
	case t.Claimed:
		return 0, "duplicate"
	case !t.PaidAt.Before(t.Expires):
		return 0, "expired"
	case t.Balance <= 0:
		return 0, "settled"
	case t.Channel == "qris" && t.Received != t.Quoted:
		return 0, "amount"
	case t.Channel == "qris" && (t.Changed || t.Balance != t.Quoted):
		return 0, "changed"
	case t.Channel != "qris" && t.Channel != "va" || t.Received < 1 || t.Quoted < 1:
		return 0, "amount"
	}
	applied := min(t.Quoted, t.Received, t.Balance)
	if applied < t.Received {
		return applied, "excess"
	}
	return applied, "applied"
}
