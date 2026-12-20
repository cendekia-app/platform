package postgres

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

func TestExactAccountAmounts(t *testing.T) {
	if err := exactAccountAmounts(ledger.MaxExact, 1); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(exactAccountAmounts(ledger.MaxExact+1, 0), ledger.ErrAmountOutOfRange) || !errors.Is(exactAccountAmounts(0, ledger.MaxExact+1), ledger.ErrAmountOutOfRange) {
		t.Fatal("unsafe field accepted")
	}
}
