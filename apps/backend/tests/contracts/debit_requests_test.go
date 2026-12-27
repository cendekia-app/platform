package contracts

import (
	"net/http"
	"strings"
	"testing"
)

func TestSavingsDebitContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	checkSavingsStubs(t, []savingsStub{
		{"listDeductionPurposes", "GET", "finance/savings/purposes", "unit", "finance.purpose.read", ``},
		{"createDeductionPurpose", "POST", "finance/savings/purposes", "unit", "finance.purpose.propose", `{"name":"Seragam"}`},
		{"requestPurposeDeactivation", "POST", "finance/savings/purposes/" + testAccountID + "/deactivate", "unit", "finance.purpose.propose", ``},
		{"requestPurposeReactivation", "POST", "finance/savings/purposes/" + testAccountID + "/reactivate", "unit", "finance.purpose.propose", ``},
		{"approvePurposeChange", "POST", "finance/savings/purposes/" + testAccountID + "/approve", "unit", "finance.purpose.approve", ``},
		{"rejectPurposeChange", "POST", "finance/savings/purposes/" + testAccountID + "/reject", "unit", "finance.purpose.approve", `{"reason":"Catatan transaksi"}`},
		{"createDeductions", "POST", "finance/savings/deductions", "unit", "finance.deduction.create", `{"purposeId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":10000,"classGroupId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"}`},
		{"listDeductions", "GET", "finance/savings/deductions", "unit", "finance.deduction.read", ``},
		{"getDeduction", "GET", "finance/savings/deductions/" + testAccountID, "unit", "finance.deduction.read", ``},
		{"approveDeduction", "POST", "finance/savings/deductions/" + testAccountID + "/approve", "unit", "finance.deduction.approve", `{"channel":"teller_pin","guardianId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","pin":"123456"}`},
		{"declineDeduction", "POST", "finance/savings/deductions/" + testAccountID + "/decline", "unit", "finance.deduction.approve", `{"channel":"teller_pin","guardianId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","pin":"123456"}`},
		{"cancelDeduction", "POST", "finance/savings/deductions/" + testAccountID + "/cancel", "unit", "finance.deduction.cancel", `{"reason":"Catatan transaksi"}`},
		{"createWithdrawal", "POST", "finance/savings/withdrawals", "unit", "finance.withdrawal.create", `{"accountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":10000,"paidFromAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"}`},
		{"listWithdrawals", "GET", "finance/savings/withdrawals", "unit", "finance.withdrawal.read", ``},
		{"getWithdrawal", "GET", "finance/savings/withdrawals/" + testAccountID, "unit", "finance.withdrawal.read", ``},
		{"approveWithdrawal", "POST", "finance/savings/withdrawals/" + testAccountID + "/approve", "unit", "finance.withdrawal.approve", `{"channel":"teller_pin","guardianId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","pin":"123456"}`},
		{"declineWithdrawal", "POST", "finance/savings/withdrawals/" + testAccountID + "/decline", "unit", "finance.withdrawal.approve", `{"channel":"teller_pin","guardianId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","pin":"123456"}`},
		{"cancelWithdrawal", "POST", "finance/savings/withdrawals/" + testAccountID + "/cancel", "unit", "finance.withdrawal.cancel", `{"reason":"Catatan transaksi"}`},
		{"createPurposePayment", "POST", "finance/savings/purpose-payments", "unit", "finance.purpose_payment.create", `{"purposeId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":10000,"paidFromAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","recipient":"Catatan transaksi","reference":"Catatan transaksi"}`},
		{"listPurposePayments", "GET", "finance/savings/purpose-payments", "unit", "finance.purpose_payment.read", ``},
		{"approvePurposePayment", "POST", "finance/savings/purpose-payments/" + testAccountID + "/approve", "unit", "finance.purpose_payment.approve", ``},
		{"rejectPurposePayment", "POST", "finance/savings/purpose-payments/" + testAccountID + "/reject", "unit", "finance.purpose_payment.approve", `{"reason":"Catatan transaksi"}`},
	})
}

func TestSavingsPayoutContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	const batches, payouts = "finance/savings/payout-batches", "finance/savings/payouts"
	const pay = `{"accountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","paidFromAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":10000,"channel":"teller_pin","guardianId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","pin":"123456"}`
	checkSavingsStubs(t, []savingsStub{
		{"listPayoutBatches", "GET", batches, "unit", "finance.payout.read", ``},
		{"createPayoutBatch", "POST", batches, "unit", "finance.payout_batch.create", `{"payOn":"2027-06-14","classGroupIds":["0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"]}`},
		{"getPayoutBatch", "GET", batches + "/" + testAccountID, "unit", "finance.payout.read", ``},
		{"approvePayoutBatch", "POST", batches + "/" + testAccountID + "/approve", "unit", "finance.payout_batch.approve", ``},
		{"rejectPayoutBatch", "POST", batches + "/" + testAccountID + "/reject", "unit", "finance.payout_batch.approve", `{"reason":"Ganti hari"}`},
		{"cancelPayoutBatch", "POST", batches + "/" + testAccountID + "/cancel", "unit", "finance.payout_batch.cancel", `{"reason":"Ganti hari"}`},
		{"closePayoutBatch", "POST", batches + "/" + testAccountID + "/close", "unit", "finance.payout_batch.close", ``},
		{"listDuePayouts", "GET", "finance/savings/due-payouts", "unit", "finance.payout.read", ``},
		{"listPayouts", "GET", payouts, "unit", "finance.payout.read", ``},
		{"payPayout", "POST", payouts, "unit", "finance.payout_line.pay", pay},
		{"getPayout", "GET", payouts + "/" + testAccountID, "unit", "finance.payout.read", ``},
	})
}

func TestDeductionSelectorsAndDeskPIN(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)
	headers := map[string]string{"Idempotency-Key": testIdempHeader, "If-Match": `"1"`}
	const path = "finance/savings/deductions"
	fields := `"purposeId":"` + testAccountID + `","amount":1000`
	accounts := `,"accountIds":["` + testAccountID + `"]`
	group := `,"classGroupId":"` + testClassGroupID + `"`
	for _, extra := range []string{"", accounts + group} {
		w := callFinanceReq(t, h, "treasurer", http.MethodPost, path, testUnit, headers, "{"+fields+extra+"}")
		if w.Code != http.StatusUnprocessableEntity {
			t.Errorf("ambiguous or missing selector returned %d", w.Code)
		}
	}
	assert501Problem(t, callFinanceReq(t, h, "treasurer", http.MethodPost, path, testUnit, headers, "{"+fields+accounts+"}"))
	const invalidPIN = "12x456"
	body := `{"channel":"teller_pin","guardianId":"` + testAccountID + `","pin":"` + invalidPIN + `"}`
	w := callFinanceReq(t, h, "treasurer", http.MethodPost, path+"/"+testAccountID+"/approve", testUnit, headers, body)
	if w.Code != http.StatusUnprocessableEntity || strings.Contains(w.Body.String(), invalidPIN) {
		t.Error("desk approval must reject a malformed PIN without returning it")
	}
}
