package ledger

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestExactPostingBalances(t *testing.T) {
	t.Parallel()
	const maxExact = 1<<53 - 1
	rapid.Check(t, func(t *rapid.T) {
		id := value.NewID()
		balance := rapid.Int64Range(maxExact-100, maxExact).Draw(t, "balance")
		delta := rapid.Int64Range(-100, 101).Draw(t, "delta")
		got, err := apply(map[AccountID]accountState{id: {ID: id, Kind: KindCustodyCash, Balance: value.Rupiah(balance)}}, []Posting{{Account: id, Amount: value.Rupiah(delta)}})
		if balance+delta > maxExact {
			if !errors.Is(err, ErrAmountOutOfRange) || got != nil {
				t.Fatalf("unsafe balance %v: %v", got, err)
			}
		} else if err != nil || got[0] != value.Rupiah(balance+delta) {
			t.Fatalf("exact balance %v: %v", got, err)
		}
	})
}

func TestExactSignedSum(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		a := value.Rupiah(rapid.Int64Range(int64(-MaxExact-1), int64(MaxExact+1)).Draw(t, "a"))
		b := value.Rupiah(rapid.Int64Range(int64(-MaxExact-1), int64(MaxExact+1)).Draw(t, "b"))
		sum, err := ExactSum(a, b)
		safe := func(v value.Rupiah) bool { return v >= -MaxExact && v <= MaxExact }
		if safe(a) && safe(b) && safe(a+b) {
			if err != nil || sum != a+b {
				t.Fatal(sum, err)
			}
		} else if !errors.Is(err, ErrAmountOutOfRange) {
			t.Fatal(sum, err)
		}
	})
}
