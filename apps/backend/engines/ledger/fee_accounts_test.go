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

// Pocket money (0070) shares no account with savings or fees, whatever ID a caller passes.
func TestPocketMoneyStaysApart(t *testing.T) {
	pocket := []Source{SourcePocketDeposit, SourcePocketPayout, SourcePocketSale, SourcePocketRefund, SourceStallPayment, SourcePocketTransfer}
	for _, src := range pocket {
		if !allowsFeeAccount(src, KindPocketMoney) || allowsFeeAccount(src, KindStudentSavings) || allowsFeeAccount(src, KindFeeCash) || allowsFeeAccount(src, KindFeeReceivable) || allowsSavingsSource(src) {
			t.Errorf("%s does not keep to pocket money", src)
		}
	}
	for _, src := range []Source{SourceTellerDeposit, SourceHandover, SourceCashTransfer, SourceFeePayment, SourceFeeContribution, SourceMigration} {
		if allowsFeeAccount(src, KindPocketMoney) {
			t.Errorf("%s can touch pocket money", src)
		}
	}
}
