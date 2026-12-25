package ledger

import "testing"

func TestFeeAccounts(t *testing.T) {
	for _, k := range []Kind{KindStudentSavings, KindCustodyCash, KindBank, KindContributionBank, KindContributionCash} {
		if allowsFeeAccount(SourceFeePayment, k) {
			t.Fatal(k)
		}
	}
	if allowsFeeAccount(SourceTellerDeposit, KindFeeCash) || allowsFeeAccount(SourceFeeInvoice, KindFeeCash) || !allowsFeeAccount(SourceFeeInvoice, KindFeeReceivable) || !allowsFeeAccount(SourceFeePayment, KindFeeBank) {
		t.Fatal("source isolation")
	}
	if KindFeeIncome.NormalSide() != Credit || KindFeeReceivable.NormalSide() != Debit || KindFeeReceivable.AllowsNegative() {
		t.Fatal("normal sides")
	}
}

func TestFeeSourcesRejectSavings(t *testing.T) {
	for _, src := range []Source{SourceFeeInvoice, SourceFeeOpeningArrear, SourceInvoiceReduction, SourceFeeContribution, SourceFeePayment, SourceFeeRefund} {
		if allowsSavingsSource(src) || allowsFeeAccount(src, KindStudentSavings) {
			t.Errorf("%s can touch savings", src)
		}
	}
}
