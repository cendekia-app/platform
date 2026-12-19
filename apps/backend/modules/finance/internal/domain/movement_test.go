package domain_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestMovementKind(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		source        ledger.Source
		kind, channel string
	}{
		{ledger.SourceCollectiveDeposit, "deposit", "collective"},
		{ledger.SourceTellerDeposit, "deposit", "teller"},
		{ledger.SourceDepositCorrection, "correction_replacement", ""},
		{ledger.SourceReversal, "correction_reversal", ""},
		{ledger.SourceMigration, "migration", ""},
	} {
		kind, channel, err := domain.MovementKind(tc.source)
		if err != nil || kind != tc.kind || channel != tc.channel {
			t.Errorf("%s: got %q %q %v", tc.source, kind, channel, err)
		}
	}
	if _, _, err := domain.MovementKind("unknown"); err == nil {
		t.Fatal("accepted unknown source")
	}
}
