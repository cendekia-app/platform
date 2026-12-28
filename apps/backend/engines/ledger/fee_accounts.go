package ledger

import "slices"

// Keep fee, contribution and savings accounts disjoint even if a caller supplies
// a valid account ID from the wrong book. Reverse reconstructs the postings.
func allowsFeeAccount(src Source, k Kind) bool {
	switch src {
	case SourceCollectiveDeposit, SourceTellerDeposit, SourceDepositCorrection, SourceHandover, SourceDepositCredit, SourceHandoverCorrection, SourceCashTransfer, SourceShortageSettlement, SourceDayCloseDifference, SourceMigration:
		return nonFeeAccount(k)
	case SourceFeeInvoice:
		return slices.Contains([]Kind{KindFeeReceivable, KindFeeIncome}, k)
	case SourceFeeOpeningArrear:
		return slices.Contains([]Kind{KindFeeReceivable, KindOpeningBalance}, k)
	case SourceInvoiceReduction:
		return slices.Contains([]Kind{KindFeeReceivable, KindFeeIncome, KindOpeningBalance}, k)
	case SourceGatewayCapture, SourceGatewayApplication, SourceGatewayRefund, SourceGatewaySettlement:
		return slices.Contains(gatewayAccounts[src], k)
	case SourceFeePayment:
		return slices.Contains([]Kind{KindFeeReceivable, KindFeeCash, KindFeeBank}, k)
	case SourceFeeReallocation:
		return slices.Contains([]Kind{KindFeeUnallocated, KindFeeCash, KindFeeBank}, k)
	case SourceFeeContribution:
		return slices.Contains([]Kind{KindContributionIncome, KindContributionBank, KindContributionCash}, k)
	case SourceFeeHandover:
		return slices.Contains([]Kind{KindFeeCash, KindContributionCash}, k)
	case SourceFeeDeposit:
		return slices.Contains([]Kind{KindFeeCash, KindFeeBank, KindContributionCash, KindContributionBank}, k)
	case SourceFeeRefund:
		return false
	case SourcePocketDeposit, SourcePocketPayout, SourcePocketSale, SourcePocketRefund, SourceStallPayment, SourcePocketTransfer:
		return slices.Contains([]Kind{KindPocketMoney, KindCustodyCash, KindBank, KindPayableRecipient}, k)
	case SourceCoopSaving, SourceCoopWithdrawal, SourceCoopLeaving, SourceCoopGoods, SourceCoopSale, SourceCoopReturn, SourceCoopCount, SourceCoopExpense, SourceCoopIncome,
		SourceCoopProfit, SourceCoopFundUse, SourceCoopTransfer:
		return slices.Contains([]Kind{KindCoopEntry, KindCoopRegular, KindCoopVoluntary, KindCoopFund, KindCoopStock, KindCoopResult, KindCustodyCash, KindBank}, k)
	case SourceReversal:
		return true
	}
	return nonFeeAccount(k)
}
func nonFeeAccount(k Kind) bool {
	switch k {
	case KindStudentSavings, KindCustodyCash, KindBank, KindSuspense, KindDepositClearing, KindStaffReceivable, KindPayableRecipient:
		return true
	case KindGatewayExpense, KindRefundPayable, KindFeeClearing, KindGatewaySuspense, KindFeeReceivable, KindFeeIncome, KindFeeCash, KindFeeBank, KindContributionIncome, KindContributionCash, KindContributionBank, KindOpeningBalance, KindFeeUnallocated, KindPocketMoney,
		KindCoopEntry, KindCoopRegular, KindCoopVoluntary, KindCoopFund, KindCoopStock, KindCoopResult:
		return false
	}
	return false
}

func allowedAccounts(src Source, states map[AccountID]accountState) bool {
	for _, account := range states {
		if !allowsFeeAccount(src, account.Kind) || account.Kind == KindStudentSavings && !allowsSavingsSource(src) {
			return false
		}
	}
	return oneStream(states)
}

// oneStream keeps fee money and voluntary money apart in every journal.
func oneStream(states map[AccountID]accountState) bool {
	var fees, contributions bool
	for _, account := range states {
		fees = fees || slices.Contains([]Kind{KindGatewayExpense, KindRefundPayable, KindFeeClearing, KindGatewaySuspense, KindFeeReceivable, KindFeeIncome, KindFeeCash, KindFeeBank, KindFeeUnallocated}, account.Kind)
		contributions = contributions || slices.Contains([]Kind{KindContributionIncome, KindContributionCash, KindContributionBank}, account.Kind)
	}
	return !fees || !contributions
}

var gatewayAccounts = map[Source][]Kind{
	SourceGatewayCapture:     {KindFeeClearing, KindGatewaySuspense},
	SourceGatewayApplication: {KindGatewaySuspense, KindFeeReceivable},
	SourceGatewayRefund:      {KindGatewaySuspense, KindRefundPayable},
	SourceGatewaySettlement:  {KindFeeClearing, KindFeeBank, KindGatewayExpense, KindRefundPayable},
}
