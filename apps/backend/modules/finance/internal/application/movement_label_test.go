package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

func TestPassbookCustodyLabels(t *testing.T) {
	for source, want := range map[ledger.Source]string{
		ledger.SourceCashTransfer:       "Transfer kas",
		ledger.SourceShortageSettlement: "Pelunasan kekurangan kas",
		ledger.SourceDayCloseDifference: "Selisih tutup kas",
	} {
		if got := movementLabel(ledger.Movement{Source: source}); got != want {
			t.Errorf("%s: got %q, want %q", source, got, want)
		}
	}
}
