package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

func TestMoney(t *testing.T) {
	savings, fees := Money([]Posted{
		{Kind: ledger.KindFeeReceivable, Source: ledger.SourceFeeInvoice, Amount: 900, Before: true},
		{Kind: ledger.KindFeeIncome, Source: ledger.SourceFeeInvoice, Amount: -900, Before: true},
		{Kind: ledger.KindFeeReceivable, Source: ledger.SourceFeePayment, Amount: -400, Before: true},
		{Kind: ledger.KindFeeReceivable, Source: ledger.SourceFeeInvoice, Amount: 500},
		{Kind: ledger.KindFeeIncome, Source: ledger.SourceFeeInvoice, Amount: -500},
		{Kind: ledger.KindFeeReceivable, Source: ledger.SourceFeePayment, Amount: -200},
		{Kind: ledger.KindFeeReceivable, Source: ledger.SourceGatewayApplication, Amount: -100},
		{Kind: ledger.KindFeeCash, Source: ledger.SourceFeePayment, Amount: 200},
	})
	if savings != nil {
		t.Errorf("savings = %d for a school that keeps none", *savings)
	}
	if fees == nil || *fees != (Fees{Billed: 500, Received: 300, Unpaid: 700}) {
		t.Errorf("fees = %+v", fees)
	}
	savings, fees = Money([]Posted{{Kind: ledger.KindStudentSavings, Amount: -70, Before: true}, {Kind: ledger.KindStudentSavings, Amount: 70}})
	if savings == nil || *savings != 0 || fees != nil {
		t.Errorf("savings = %v and fees = %v, want an empty balance and no fees", savings, fees)
	}
}
