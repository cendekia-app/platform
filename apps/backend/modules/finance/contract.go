package finance

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrNoSavingsAccount means the student has no savings account in the scoped unit.
var ErrNoSavingsAccount = errors.New("murid belum memiliki rekening tabungan")

// Service is what other modules may ask of finance. It uses plain types only,
// so an HTTP client can implement it if finance ever runs as its own service.
type Service interface {
	SavingsBalance(ctx context.Context, account value.ID) (Balance, error)
	SavingsAccountOf(ctx context.Context, student value.ID) (SavingsAccountInfo, error)
}

// Balance is the public view of a savings balance.
type Balance struct {
	AccountID value.ID
	StudentID value.ID
	Amount    value.Rupiah
}

// SavingsAccountInfo is the public view of a student's savings account and its ledger link.
type SavingsAccountInfo struct {
	AccountID       value.ID
	StudentID       value.ID
	LedgerAccountID value.ID
	Status          string
	Balance         value.Rupiah
}
