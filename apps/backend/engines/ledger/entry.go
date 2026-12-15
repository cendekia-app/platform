package ledger

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MaxPostingAmount bounds one posting at Rp1.000.000.000.000.000 (one
// quadrillion), far above any school transaction. With the bound, the sum of
// up to 9,000 postings cannot overflow int64, so an unbalanced journal can never
// wrap around to a sum of zero.
const MaxPostingAmount value.Rupiah = 1_000_000_000_000_000

// maxPostings keeps the sum of bounded postings inside int64.
const maxPostings = 9_000

// Validate checks a journal's shape without I/O (FR-001, FR-002).
func Validate(j Journal) error {
	if len(j.Postings) < 2 {
		return ErrTooFewPostings
	}
	if len(j.Postings) > maxPostings {
		return fmt.Errorf("%w: more than %d postings", ErrAmountOutOfRange, maxPostings)
	}
	seen := make(map[AccountID]struct{}, len(j.Postings))
	var sum value.Rupiah
	for i, p := range j.Postings {
		if p.Amount == 0 {
			return fmt.Errorf("posting %d: %w", i, ErrZeroPosting)
		}
		if p.Amount > MaxPostingAmount || p.Amount < -MaxPostingAmount {
			return fmt.Errorf("posting %d: %w", i, ErrAmountOutOfRange)
		}
		if _, dup := seen[p.Account]; dup {
			return fmt.Errorf("posting %d: %w", i, ErrDuplicateAccount)
		}
		seen[p.Account] = struct{}{}
		sum += p.Amount
	}
	if sum != 0 {
		return fmt.Errorf("%w (off by %s)", ErrUnbalanced, sum)
	}
	return nil
}
