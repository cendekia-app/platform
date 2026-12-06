package finance

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Service is what other modules may ask of finance. It uses plain types only,
// so an HTTP client can implement it if finance ever runs as its own service.
type Service interface {
	SavingsBalance(ctx context.Context, account value.ID) (Balance, error)
}

// Balance is the public view of a savings balance.
type Balance struct {
	AccountID value.ID
	StudentID value.ID
	Amount    value.Rupiah
}
