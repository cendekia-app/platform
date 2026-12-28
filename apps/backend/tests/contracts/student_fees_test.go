package contracts

import "testing"

func TestFeeContracts(t *testing.T) {
	checkSavingsStubs(t, feeStubs())
}
func feeStubs() []savingsStub {
	return append([]savingsStub{
		{"listGatewayPayments", "GET", "finance/gateway-payments", "unit", "finance.gateway_payment.read", ""},
		{"listFeePlans", "GET", "finance/fee-plans", "unit", "finance.fee_plan.read", ``},
		{"createFeePlan", "POST", "finance/fee-plans", "unit", "finance.fee_plan.create", `{"schoolYearId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","feeCode":"spp","kind":"spp","title":"spp","amount":1,"schedule":{"opensOn":"2026-10-10","closesOn":"2026-10-10"}}`},
		{"updateFeePlan", "PATCH", "finance/fee-plans/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", "unit", "finance.fee_plan.update", `{"amount":1000}`},
		{"publishFeePlan", "POST", "finance/fee-plans/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/publish", "unit", "finance.fee_plan.publish", `{}`},
		{"archiveFeePlan", "POST", "finance/fee-plans/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/archive", "unit", "finance.fee_plan.archive", `{}`},
		{"listFeeReliefs", "GET", "finance/fee-reliefs", "unit", "finance.fee_relief.read", ``},
		{"proposeFeeRelief", "POST", "finance/fee-reliefs", "unit", "finance.fee_relief.propose", `{"feePlanId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","fromOccurrence":"once","throughOccurrence":"once","reason":"sibling","evidenceReference":"spp","terms":{"mode":"amount"}}`},
		{"decideFeeRelief", "POST", "finance/fee-reliefs/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/decide", "unit", "finance.fee_relief.decide", `{"decision":"approve","decisionReason":"evidence_confirmed"}`},
		{"proposeFeeReliefRevocation", "POST", "finance/fee-reliefs/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/revoke-request", "unit", "finance.fee_relief.propose", `{"effectiveFromOccurrence":"once","reason":"eligibility_ended","evidenceReference":"spp"}`},
		{"decideFeeReliefRevocation", "POST", "finance/fee-reliefs/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/revoke-decide", "unit", "finance.fee_relief.decide", `{"decision":"approve","decisionReason":"evidence_confirmed"}`},
		{"previewFeeBillRun", "POST", "finance/fee-bill-runs/preview", "unit", "finance.fee_bill_run.preview", `{"feePlanId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","occurrence":"once","scopeMode":"plan_eligible"}`},
		{"issueFeeBillRun", "POST", "finance/fee-bill-runs", "unit", "finance.fee_bill_run.issue", `{"feePlanId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","occurrence":"once","previewId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","previewDigest":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`},
		{"getFeeBillRun", "GET", "finance/fee-bill-runs/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", "unit", "finance.fee_bill_run.read", ``},
		{"resumeFeeBillRun", "POST", "finance/fee-bill-runs/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/resume", "unit", "finance.fee_bill_run.issue", `{}`},
		{"issueEarlyFeeInvoices", "POST", "finance/fee-invoices/early-issue", "unit", "finance.fee_bill_run.issue", `{"feePlanId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","occurrences":["once"],"refundPolicyAcknowledged":true}`},
		{"previewOpeningArrears", "POST", "finance/fee-opening-arrears/preview", "unit", "finance.fee_opening_arrear.propose", `{"cutoffOn":"2026-10-10","rows":[{"studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","schoolYearId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","underlyingKind":"spp","label":"spp","legacyReference":"spp","originalDueOn":"2026-10-10","amount":1}]}`},
		{"listOpeningArrearBatches", "GET", "finance/fee-opening-arrears", "unit", "finance.fee_opening_arrear.read", ``},
		{"proposeOpeningArrears", "POST", "finance/fee-opening-arrears", "unit", "finance.fee_opening_arrear.propose", `{"cutoffOn":"2026-10-10","evidenceReference":"spp","previewId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","previewDigest":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","rows":[{"studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","schoolYearId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","underlyingKind":"spp","label":"spp","legacyReference":"spp","originalDueOn":"2026-10-10","amount":1}]}`},
		{"decideOpeningArrears", "POST", "finance/fee-opening-arrears/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/decide", "unit", "finance.fee_opening_arrear.decide", `{"decision":"approve","decisionReason":"evidence_confirmed"}`},
		{"listFeeInvoices", "GET", "finance/fee-invoices", "unit", "finance.fee_invoice.read", ``},
		{"getFeeInvoice", "GET", "finance/fee-invoices/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", "unit", "finance.fee_invoice.read", ``},
		{"listFeePayments", "GET", "finance/fee-payments", "unit", "finance.fee_payment.read", ``},
		{"recordFeePayment", "POST", "finance/fee-payments", "unit", "finance.fee_payment.record", `{"amount":1,"channel":"cash","receivedOn":"2026-10-10","allocations":[{"feeInvoiceId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1}]}`},
		{"recordFeePaymentSession", "POST", "finance/fee-payment-sessions", "unit", "finance.fee_payment.record", `{"totalAmount":1,"channel":"cash","receivedOn":"2026-10-10","pupils":[{"studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1,"allocations":[{"feeInvoiceId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1}]},{"studentId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1,"allocations":[{"feeInvoiceId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1}]}]}`},
		{"recordFeeContribution", "POST", "finance/fee-contributions", "unit", "finance.fee_contribution.record", `{"amount":1,"channel":"cash","receivedOn":"2026-10-10"}`},
		{"listFeeCash", "GET", "finance/fee-cash", "unit", "finance.fee_cash.read", ``},
		{"listFeeHandovers", "GET", "finance/fee-handovers", "unit", "finance.fee_cash.read", ``},
		{"submitFeeHandover", "POST", "finance/fee-handovers", "unit", "finance.fee_handover.submit", `{"stream":"fees"}`},
		{"countFeeHandover", "POST", "finance/fee-handovers/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/count", "unit", "finance.fee_handover.count", `{"countedAmount":0}`},
		{"resolveFeeHandover", "POST", "finance/fee-handovers/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/resolve", "unit", "finance.fee_handover.resolve", `{"outcome":"return_to_holder","note":"Uang dikembalikan"}`},
		{"listFeeDeposits", "GET", "finance/fee-deposits", "unit", "finance.fee_deposit.read", ``},
		{"recordFeeDeposit", "POST", "finance/fee-deposits", "unit", "finance.fee_deposit.record", `{"stream":"fees","bankAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":1,"reference":"SLIP-1"}`},
		{"listFeeCorrections", "GET", "finance/fee-corrections", "unit", "finance.fee_correction.read", ``},
		{"proposeFeeCorrection", "POST", "finance/fee-corrections", "unit", "finance.fee_correction.propose", `{"kind":"invoice_credit","targetId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","reason":"authorised_relief","evidenceReference":"spp"}`},
		{"decideFeeCorrection", "POST", "finance/fee-corrections/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/decide", "unit", "finance.fee_correction.decide", `{"decision":"approve","decisionReason":"evidence_confirmed"}`},
		{"listFeeReceipts", "GET", "finance/fee-receipts", "unit", "finance.fee_receipt.read", ``},
		{"getFeeReceipt", "GET", "finance/fee-receipts/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", "unit", "finance.fee_receipt.read", ``},
		{"getFeeAging", "GET", "finance/fee-aging", "unit", "finance.fee_aging.read", ``},
		{"getFeeMonthlySummary", "GET", "finance/fee-monthly-summary?month=2026-10", "unit", "finance.fee_aging.read", ``},
		{"listGuardianFeeInvoices", "GET", "finance/guardian-fee-invoices", "unit", "finance.guardian_fee_invoice.read", ``},
		{"listGuardianFeeReceipts", "GET", "finance/guardian-fee-receipts", "unit", "finance.guardian_fee_receipt.read", ``},
		{"getGuardianFeeReceipt", "GET", "finance/guardian-fee-receipts/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", "unit", "finance.guardian_fee_receipt.read", ``},
	}, feeStatementStubs()...)
}

func TestGatewaySettlementContracts(t *testing.T) {
	checkSavingsStubs(t, []savingsStub{
		{"listCollectionRefunds", "GET", "finance/collection-refunds", "unit", "finance.collection_refund.read", ""},
		{"createCollectionRefund", "POST", "finance/collection-refunds", "unit", "finance.collection_refund.create", `{"captureId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":20000,"reason":"excess"}`},
		{"decideCollectionRefund", "POST", "finance/collection-refunds/0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69/decide", "unit", "finance.collection_refund.decide", `{"decision":"approve","decisionReason":"evidence_confirmed"}`},
		{"listGatewaySettlements", "GET", "finance/gateway-settlements", "unit", "finance.gateway_settlement.read", ""},
		{"retryGatewayReconciliation", "POST", "finance/gateway-reconciliations/retry", "unit", "finance.gateway_reconciliation.retry", `{"day":"2026-12-10"}`},
	})
}
