package ledger

// Keep fee, contribution and savings accounts disjoint even if a caller supplies
// a valid account ID from the wrong book. Reverse reconstructs the postings.
func allowsFeeAccount(src Source, k Kind) bool {
	switch src {
	case SourceFeeInvoice:
		return k == KindFeeReceivable || k == KindFeeIncome
	case SourceFeeOpeningArrear:
		return k == KindFeeReceivable || k == KindOpeningBalance
	case SourceFeeCredit:
		return k == KindFeeReceivable || k == KindFeeIncome || k == KindOpeningBalance
	case SourceFeePayment:
		return k == KindFeeReceivable || k == KindFeeCash || k == KindFeeBank
	case SourceFeeContribution:
		return k == KindContributionIncome || k == KindContributionBank || k == KindContributionCash
	case SourceFeeRefund:
		return false
	case SourceReversal:
		return true
	}
	switch k {
	case KindFeeReceivable, KindFeeIncome, KindFeeCash, KindFeeBank, KindContributionIncome, KindContributionCash, KindContributionBank, KindOpeningBalance:
		return false
	}
	return true
}
