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

// The books of a cooperative (0071) share no account with savings of pupils, pocket money or fees.
func TestTheCooperativeStaysApart(t *testing.T) {
	own := []Kind{KindCoopEntry, KindCoopRegular, KindCoopVoluntary, KindCoopFund, KindCoopStock, KindCoopResult}
	coop := []Source{SourceCoopSaving, SourceCoopWithdrawal, SourceCoopLeaving, SourceCoopGoods, SourceCoopSale, SourceCoopReturn, SourceCoopCount, SourceCoopExpense, SourceCoopIncome, SourceCoopProfit, SourceCoopFundUse, SourceCoopTransfer}
	for _, src := range coop {
		for _, k := range own {
			if !allowsFeeAccount(src, k) {
				t.Errorf("%s cannot use %s", src, k)
			}
		}
		if allowsFeeAccount(src, KindStudentSavings) || allowsFeeAccount(src, KindPocketMoney) || allowsFeeAccount(src, KindFeeCash) || allowsSavingsSource(src) {
			t.Errorf("%s reaches money of somebody else", src)
		}
	}
	for _, src := range []Source{SourceTellerDeposit, SourceCashTransfer, SourceFeePayment, SourcePocketDeposit, "finance.withdrawal"} {
		for _, k := range own {
			if allowsFeeAccount(src, k) {
				t.Errorf("%s reaches %s", src, k)
			}
		}
	}
}

func TestGatewayAccounts(t *testing.T) {
	for _, src := range []Source{SourceGatewayCapture, SourceGatewayApplication} {
		for _, kind := range []Kind{KindStudentSavings, KindPocketMoney, KindContributionBank, KindFeeBank, KindFeeCash, KindFeeIncome, KindCoopStock, KindFeeClearing, KindGatewaySuspense, KindFeeReceivable} {
			want := kind == KindGatewaySuspense || src == SourceGatewayCapture && kind == KindFeeClearing || src == SourceGatewayApplication && kind == KindFeeReceivable
			if allowsFeeAccount(src, kind) != want || allowsSavingsSource(src) {
				t.Errorf("invalid gateway pairing %s %s", src, kind)
			}
		}
	}
	if KindFeeClearing.NormalSide() != Debit || KindGatewaySuspense.NormalSide() != Credit || KindFeeClearing.AllowsNegative() || KindGatewaySuspense.AllowsNegative() {
		t.Fatal("invalid online account side")
	}
}

func TestSettlementBook(t *testing.T) {
	for _, k := range []Kind{KindGatewayExpense, KindRefundPayable} {
		if !(AccountSpec{Kind: k, Holder: HolderUnit}).Valid() || k.AllowsNegative() || (k.NormalSide() == Debit) != (k == KindGatewayExpense) {
			t.Fatal(k)
		}
		for _, s := range []Source{SourceFeeDeposit, SourceFeeInvoice, SourceTellerDeposit, SourceFeePayment, SourceGatewayCapture, SourceGatewayApplication, SourcePocketSale, SourceCoopExpense} {
			if allowsFeeAccount(s, k) {
				t.Fatal("unexpected source", s, k)
			}
		}
	}
	for _, k := range []Kind{KindGatewayExpense, KindRefundPayable, KindFeeBank, KindFeeClearing, KindGatewaySuspense, KindFeeCash, KindStudentSavings, KindFeeReceivable, KindContributionBank, KindBank, KindCoopStock} {
		if allowsFeeAccount(SourceGatewaySettlement, k) != (k == KindFeeBank || k == KindFeeClearing || k == KindGatewayExpense || k == KindRefundPayable) {
			t.Fatal("settlement", k)
		}
		if allowsFeeAccount(SourceGatewayRefund, k) != (k == KindGatewaySuspense || k == KindRefundPayable) {
			t.Fatal("refund", k)
		}
	}
}
