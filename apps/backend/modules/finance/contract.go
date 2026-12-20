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
	SeedRegionalCheck(ctx context.Context, unit value.ID) error
	BusinessDay(ctx context.Context) (BusinessDay, error)
	RegionalClearance(ctx context.Context, unit value.ID, on value.Date) (value.ID, error)
	SavingsCleared(ctx context.Context, unit value.ID) (bool, error)
	SavingsBalance(ctx context.Context, account value.ID) (Balance, error)
	SavingsAccountOf(ctx context.Context, student value.ID) (SavingsAccountInfo, error)
	EnsureSavingsAccounts(ctx context.Context, accounts []EnsureSavingsAccountInput) (int, error)
	RecordCollectiveDeposit(ctx context.Context, in CollectiveDepositInput) (DepositReceipt, error)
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

// ErrSavingsNotCleared means no eligible regional check covers the date.
var ErrSavingsNotCleared = errors.New("tabungan belum diizinkan di wilayah ini")

// BusinessDay is the posting calendar for the scoped unit.
type BusinessDay struct {
	Today              value.Date
	PostingDate        value.Date
	TodayLocked        bool
	OldestUnlockedDate *value.Date
}

// CleanWeeks reports whether an activated unit has met spec 0016 BR-003.
type CleanWeeks interface {
	HasCleanWeek(ctx context.Context, unit value.ID, since, through value.Date) (bool, error)
}

// SeedRegion is the synthetic jurisdiction shared by the local unit and its review.
const SeedRegion = "Kabupaten Contoh"
