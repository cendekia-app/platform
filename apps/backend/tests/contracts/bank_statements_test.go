package contracts

import "testing"

func TestFeeStatementContracts(t *testing.T) {
	checkSavingsStubs(t, feeStatementStubs())
}
func feeStatementStubs() []savingsStub {
	return []savingsStub{
		{"importFeeStatement", "POST", "finance/fee-statements", "unit", "finance.gateway_bank_import.create", `{"bankAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","lines":[{"accountLast4":"2468","receivedOn":"2026-10-10","reference":"REF-1234","amount":120000}]}`},
		{"listFeeStatementLines", "GET", "finance/fee-statement-lines", "unit", "finance.gateway_bank_import.read", ""},
		{"confirmFeeStatementLine", "POST", "finance/fee-statement-lines/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/confirm", "unit", "finance.fee_payment.record", `{"feeInvoiceId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","reference":"REF-1234","checked":true}`},
	}
}
