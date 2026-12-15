package finance

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Service is what other modules may ask of finance. It uses plain types only,
// so an HTTP client can implement it if finance ever runs as its own service.
type Service interface {
	SavingsBalance(ctx context.Context, account value.ID) (Balance, error)
	EnsureSavingsAccounts(ctx context.Context, accounts []EnsureSavingsAccountInput) (int, error)
	RecordCollectiveDeposit(ctx context.Context, in CollectiveDepositInput) (DepositReceipt, error)
}

// Balance is the public view of a savings balance.
type Balance struct {
	AccountID value.ID
	StudentID value.ID
	Amount    value.Rupiah
}

// EnsureSavingsAccountInput identifies a savings account to create if absent.
type EnsureSavingsAccountInput struct {
	AccountID value.ID
	StudentID value.ID
}

// DepositLineInput is one student's deposit line in a collective deposit.
type DepositLineInput struct {
	AccountID value.ID
	Amount    value.Rupiah
}

// CollectiveDepositInput describes an idempotent collective deposit.
type CollectiveDepositInput struct {
	Key   string
	Note  string
	Lines []DepositLineInput
}

// DepositReceipt summarises a recorded or replayed collective deposit.
type DepositReceipt struct {
	BatchID value.ID
	Total   value.Rupiah
	Count   int
}
