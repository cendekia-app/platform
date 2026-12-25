package domain

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MaxLinesPerDeposit caps a collective deposit at one class worth of students.
const MaxLinesPerDeposit = 60

// MaxLineAmount is the BR-004 per-line ceiling (Rp 100,000,000).
const MaxLineAmount value.Rupiah = 100_000_000

var (
	// ErrEmptyDeposit means a collective deposit has no lines.
	ErrEmptyDeposit = errors.New("setoran kosong")
	// ErrTooManyLines means a collective deposit exceeds MaxLinesPerDeposit.
	ErrTooManyLines = fmt.Errorf("setoran melebihi %d murid", MaxLinesPerDeposit)
	// ErrDuplicateAccount means one account appears twice in a deposit.
	ErrDuplicateAccount = errors.New("satu murid muncul dua kali dalam setoran")
	// ErrAmountTooLarge means a deposit line exceeds MaxLineAmount.
	ErrAmountTooLarge = errors.New("nominal melebihi Rp 100.000.000 per baris")
	// ErrIdempotencyKeyReused means an idempotency key was retried with a different deposit body.
	ErrIdempotencyKeyReused = errors.New("kunci idempotensi sudah dipakai untuk setoran lain")
)

// DepositLine is one student's part of a collective deposit.
type DepositLine struct {
	AccountID value.ID
	Amount    value.Rupiah
}

// CollectiveDeposit is a homeroom teacher depositing for many students at once.
type CollectiveDeposit struct {
	Key   string // Idempotency-Key from the client
	Note  string
	Lines []DepositLine
}

// Validate checks the deposit before anything is written.
func (d CollectiveDeposit) Validate() error {
	if len(d.Lines) == 0 {
		return ErrEmptyDeposit
	}
	if len(d.Lines) > MaxLinesPerDeposit {
		return ErrTooManyLines
	}
	seen := make(map[value.ID]bool, len(d.Lines))
	for i, l := range d.Lines {
		if err := l.Amount.Positive(); err != nil {
			return fmt.Errorf("baris %d: %w", i+1, err)
		}
		if l.Amount > MaxLineAmount {
			return fmt.Errorf("baris %d: %w", i+1, ErrAmountTooLarge)
		}
		if seen[l.AccountID] {
			return ErrDuplicateAccount
		}
		seen[l.AccountID] = true
	}
	return nil
}

// Total is the sum of all lines.
func (d CollectiveDeposit) Total() value.Rupiah {
	var t value.Rupiah
	for _, l := range d.Lines {
		t += l.Amount
	}
	return t
}

// Receipt is the result of a recorded collective deposit.
type Receipt struct {
	Replayed bool
	BatchID  value.ID
	Total    value.Rupiah
	Count    int
}
