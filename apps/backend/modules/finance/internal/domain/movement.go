package domain

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

// MovementKind translates a ledger source into the passbook kind and channel.
// Reversals inherit their channel from the original receipt.
func MovementKind(source ledger.Source) (kind, channel string, err error) {
	switch source {
	case ledger.SourceCollectiveDeposit:
		return "deposit", "collective", nil
	case ledger.SourceTellerDeposit:
		return "deposit", "teller", nil
	case ledger.SourceDepositCorrection:
		return "correction_replacement", "", nil
	case ledger.SourceReversal:
		return "correction_reversal", "", nil
	case ledger.SourceMigration:
		return "migration", "", nil
	default:
		return "", "", fmt.Errorf("unsupported savings movement %q", source)
	}
}
