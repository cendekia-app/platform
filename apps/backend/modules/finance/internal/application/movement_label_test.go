package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

func TestDayCloseDifferenceLabel(t *testing.T) {
	t.Parallel()
	if got := movementLabel(ledger.Movement{Source: ledger.SourceDayCloseDifference, Change: -1}); got != "Pengeluaran" {
		t.Fatalf("day close label: %q", got)
	}
}
