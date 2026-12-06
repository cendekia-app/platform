package ledger_test

import (
	"errors"
	"math"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// amount draws any int64, biased towards the edges where overflow lives.
func amount() *rapid.Generator[value.Rupiah] {
	return rapid.Custom(func(t *rapid.T) value.Rupiah {
		return value.Rupiah(rapid.OneOf(
			rapid.Int64Range(-1_000_000, 1_000_000),
			rapid.SampledFrom([]int64{math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1}),
			rapid.Int64(),
		).Draw(t, "amount"))
	})
}

// TestValidateAcceptsOnlyTrueDoubleEntries: Validate accepts an entry if and
// only if it has two or more non-zero postings within range whose exact
// (non-wrapping) sum is zero.
func TestValidateAcceptsOnlyTrueDoubleEntries(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		amounts := rapid.SliceOfN(amount(), 0, 6).Draw(t, "amounts")
		e := ledger.Entry{}
		for _, a := range amounts {
			e.Postings = append(e.Postings, ledger.Posting{Account: value.NewID(), Amount: a})
		}

		wellFormed := len(amounts) >= 2
		var exactSum int64
		overflow := false
		for _, a := range amounts {
			if a == 0 || a > ledger.MaxPostingAmount || a < -ledger.MaxPostingAmount {
				wellFormed = false
			}
			if (a > 0 && exactSum > math.MaxInt64-int64(a)) || (a < 0 && exactSum < math.MinInt64-int64(a)) {
				overflow = true
			}
			exactSum += int64(a)
		}
		balanced := !overflow && exactSum == 0

		err := ledger.Validate(e)
		if wellFormed && balanced && err != nil {
			t.Fatalf("balanced entry rejected: %v", err)
		}
		if (!wellFormed || !balanced) && err == nil {
			t.Fatalf("invalid entry accepted: %v", amounts)
		}
	})
}

// TestReversalIsBalanced: the reversal of any valid entry is valid, and the
// two together net every account to zero.
func TestReversalIsBalanced(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 5).Draw(t, "debits")
		e := ledger.Entry{}
		var total value.Rupiah
		for range n {
			a := value.Rupiah(rapid.Int64Range(1, 100_000_000).Draw(t, "debit"))
			total += a
			e.Postings = append(e.Postings, ledger.Posting{Account: value.NewID(), Amount: a})
		}
		e.Postings = append(e.Postings, ledger.Posting{Account: value.NewID(), Amount: -total})
		if err := ledger.Validate(e); err != nil {
			t.Fatalf("entry: %v", err)
		}
		rev := ledger.Entry{}
		for _, p := range e.Postings {
			rev.Postings = append(rev.Postings, ledger.Posting{Account: p.Account, Amount: -p.Amount})
		}
		if err := ledger.Validate(rev); err != nil {
			t.Fatalf("reversal: %v", err)
		}
	})
}

func TestValidateRejectsWrappingSum(t *testing.T) {
	t.Parallel()
	// MaxInt64 + MaxInt64 + 2 wraps to exactly zero in int64 arithmetic.
	e := ledger.Entry{Postings: []ledger.Posting{
		{Account: value.NewID(), Amount: math.MaxInt64},
		{Account: value.NewID(), Amount: math.MaxInt64},
		{Account: value.NewID(), Amount: 2},
	}}
	if err := ledger.Validate(e); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
}
