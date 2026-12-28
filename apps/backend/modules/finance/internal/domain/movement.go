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
	case ledger.SourceDepositCredit:
		// A counted handover credits the student; the passbook shows it as the deposit.
		return "deposit", "", nil
	case ledger.SourcePocketDeposit, ledger.SourcePocketPayout, ledger.SourcePocketSale, ledger.SourcePocketRefund, ledger.SourceStallPayment, ledger.SourcePocketTransfer, ledger.SourceCoopSaving, ledger.SourceCoopWithdrawal, ledger.SourceCoopLeaving, ledger.SourceCoopGoods, ledger.SourceCoopSale, ledger.SourceCoopReturn, ledger.SourceCoopCount, ledger.SourceCoopExpense, ledger.SourceCoopIncome, ledger.SourceCoopProfit, ledger.SourceCoopFundUse, ledger.SourceCoopTransfer:
		return "", "", fmt.Errorf("unsupported savings movement %q", source)
	case ledger.SourceGatewayRefund, ledger.SourceGatewaySettlement, ledger.SourceGatewayCapture, ledger.SourceGatewayApplication, ledger.SourceFeeInvoice, ledger.SourceFeePayment, ledger.SourceFeeContribution, ledger.SourceFeeOpeningArrear, ledger.SourceInvoiceReduction, ledger.SourceFeeReallocation, ledger.SourceFeeRefund, ledger.SourceFeeHandover, ledger.SourceFeeDeposit, ledger.SourceHandover, ledger.SourceHandoverCorrection, ledger.SourceCashTransfer, ledger.SourceShortageSettlement, ledger.SourceDayCloseDifference:
		// Cash custody moves never touch a student's savings.
		return "", "", fmt.Errorf("unsupported savings movement %q", source)
	default:
		return "", "", fmt.Errorf("unsupported savings movement %q", source)
	}
}
