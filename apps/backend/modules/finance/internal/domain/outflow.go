package domain

import (
	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Outflow debits a liability and credits either the purpose liability or a cash asset.
// The ledger checks both normal-side balances under its account locks.
func Outflow(kind string, ref, staff, liability, other value.ID, on value.Date, amount value.Rupiah) (ledger.Journal, error) {
	var src ledger.Source
	switch kind {
	case "deduction":
		src = ledger.SourceDeduction
	case "withdrawal":
		src = ledger.SourceWithdrawal
	case "purpose_payment":
		src = ledger.SourcePurposePayment
	default:
		return ledger.Journal{}, ErrCashInvalid
	}
	if amount <= 0 || amount > 1_000_000_000_000 || kind != "purpose_payment" && amount > 100_000_000 {
		return ledger.Journal{}, ErrCashInvalid
	}
	return ledger.Journal{Source: src, SourceRef: ref, RecordedBy: staff, On: on, Postings: []ledger.Posting{{Account: liability, Amount: amount}, {Account: other, Amount: -amount}}}, nil
}
