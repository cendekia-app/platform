// Package ledger is the append-only double-entry engine behind every balance
// in Cendekia (savings, canteen, allowance, coop, accounting, donation).
// Funds stay with the school; the ledger only records them.
//
// The engine owns no schema. Each module that uses it stores entries in its
// own schema and calls Validate before writing.
package ledger

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Posting moves Amount into (positive) or out of (negative) one account.
type Posting struct {
	Account value.ID
	Amount  value.Rupiah
}

// Entry is one balanced business transaction. Entries are never updated or
// deleted; a mistake is fixed with a correcting entry.
type Entry struct {
	ID       value.ID
	Memo     string
	Postings []Posting
}

var (
	// ErrUnbalanced means the postings of an entry do not sum to zero.
	ErrUnbalanced = errors.New("ledger: entry is not balanced")
	// ErrTooFewPostings means an entry has fewer than two postings.
	ErrTooFewPostings = errors.New("ledger: entry needs at least two postings")
	// ErrZeroPosting means a posting has a zero amount.
	ErrZeroPosting = errors.New("ledger: posting amount is zero")
	// ErrAmountOutOfRange means a posting is larger than MaxPostingAmount.
	ErrAmountOutOfRange = errors.New("ledger: posting amount out of range")
)

// MaxPostingAmount bounds one posting at Rp1.000.000.000.000.000 (one
// quadrillion), far above any school transaction. With the bound, the sum of
// up to 9,000 postings cannot overflow int64, so an unbalanced entry can never
// wrap around to a sum of zero.
const MaxPostingAmount value.Rupiah = 1_000_000_000_000_000

// maxPostings keeps the sum of bounded postings inside int64.
const maxPostings = 9_000

// Validate checks that e is a well-formed double entry.
func Validate(e Entry) error {
	if len(e.Postings) < 2 {
		return ErrTooFewPostings
	}
	if len(e.Postings) > maxPostings {
		return fmt.Errorf("%w: more than %d postings", ErrAmountOutOfRange, maxPostings)
	}
	var sum value.Rupiah
	for i, p := range e.Postings {
		if p.Amount == 0 {
			return fmt.Errorf("posting %d: %w", i, ErrZeroPosting)
		}
		if p.Amount > MaxPostingAmount || p.Amount < -MaxPostingAmount {
			return fmt.Errorf("posting %d: %w", i, ErrAmountOutOfRange)
		}
		sum += p.Amount
	}
	if sum != 0 {
		return fmt.Errorf("%w (off by %s)", ErrUnbalanced, sum)
	}
	return nil
}
