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

// TestValidateAcceptsOnlyTrueDoubleEntries: Validate accepts a journal if and
// only if it has two or more non-zero postings within range on distinct accounts
// whose exact (non-wrapping) sum is zero.
func TestValidateAcceptsOnlyTrueDoubleEntries(t *testing.T) {
	t.Parallel()
	// Ten batches at rapid's default 100 cases meet NFR-006.
	for range 10 {
		t.Run("P1", rapid.MakeCheck(func(t *rapid.T) {
			amounts := rapid.SliceOfN(amount(), 0, 6).Draw(t, "amounts")
			if rapid.Bool().Draw(t, "balanced pair") {
				a := value.Rupiah(rapid.Int64Range(1, 1_000_000).Draw(t, "amount"))
				amounts = []value.Rupiah{a, -a}
			}
			j := ledger.Journal{}
			for _, a := range amounts {
				j.Postings = append(j.Postings, ledger.Posting{Account: value.NewID(), Amount: a})
			}

			wellFormed := len(amounts) >= 2
			if wellFormed && rapid.Bool().Draw(t, "duplicate") {
				j.Postings[1].Account = j.Postings[0].Account
				wellFormed = false
			}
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

			err := ledger.Validate(j)
			if wellFormed && balanced && err != nil {
				t.Fatalf("balanced journal rejected: %v", err)
			}
			if (!wellFormed || !balanced) && err == nil {
				t.Fatalf("invalid journal accepted: %v", amounts)
			}
		}))
	}
}

// TestReversalIsBalanced: the reversal of any valid journal is valid, and the
// two together net every account to zero.
func TestReversalIsBalanced(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 5).Draw(t, "debits")
		j := ledger.Journal{}
		var total value.Rupiah
		for range n {
			a := value.Rupiah(rapid.Int64Range(1, 100_000_000).Draw(t, "debit"))
			total += a
			j.Postings = append(j.Postings, ledger.Posting{Account: value.NewID(), Amount: a})
		}
		j.Postings = append(j.Postings, ledger.Posting{Account: value.NewID(), Amount: -total})
		if err := ledger.Validate(j); err != nil {
			t.Fatalf("journal: %v", err)
		}
		rev := ledger.Journal{}
		for _, p := range j.Postings {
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
	j := ledger.Journal{Postings: []ledger.Posting{
		{Account: value.NewID(), Amount: math.MaxInt64},
		{Account: value.NewID(), Amount: math.MaxInt64},
		{Account: value.NewID(), Amount: 2},
	}}
	if err := ledger.Validate(j); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
}

func TestValidatePostingLimit(t *testing.T) {
	t.Parallel()
	j := ledger.Journal{Postings: make([]ledger.Posting, 9_000)}
	for i := range j.Postings {
		a := ledger.MaxPostingAmount
		if i >= len(j.Postings)/2 {
			a = -a
		}
		j.Postings[i] = ledger.Posting{Account: value.NewID(), Amount: a}
	}
	if err := ledger.Validate(j); err != nil {
		t.Fatalf("9,000 postings: %v", err)
	}
	// Split one debit so the journal still balances.
	j.Postings[0].Amount--
	j.Postings = append(j.Postings, ledger.Posting{Account: value.NewID(), Amount: 1})
	if err := ledger.Validate(j); !errors.Is(err, ledger.ErrAmountOutOfRange) {
		t.Fatalf("9,001 postings: %v", err)
	}
}
