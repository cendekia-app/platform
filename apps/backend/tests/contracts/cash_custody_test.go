package contracts

import (
	"net/http"
	"testing"
)

func TestSavingsCustodyContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	checkSavingsStubs(t, []savingsStub{
		{"getBusinessDay", "GET", "finance/savings/business-day", "unit", "finance.business_day.read", ``},
		{"listCustodyAccounts", "GET", "finance/savings/custody-accounts", "unit", "finance.custody.read", ``},
		{"getCustodyAccount", "GET", "finance/savings/custody-accounts/" + testAccountID, "unit", "finance.custody.read", ``},
		{"createBankAccount", "POST", "finance/savings/bank-accounts", "unit", "finance.bank_account.create", `{"label":"Catatan transaksi","bankName":"Catatan transaksi","accountNumberLast4":"1234"}`},
		{"createHandover", "POST", "finance/savings/handovers", "unit", "finance.handover.create", `{"custodyAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"}`},
		{"listHandovers", "GET", "finance/savings/handovers", "unit", "finance.handover.read", ``},
		{"getHandover", "GET", "finance/savings/handovers/" + testAccountID, "unit", "finance.handover.read", ``},
		{"countHandover", "POST", "finance/savings/handovers/" + testAccountID + "/count", "unit", "finance.handover.count", `{"countedAmount":10000}`},
		{"correctHandoverDeposit", "POST", "finance/savings/handovers/" + testAccountID + "/corrections", "unit", "finance.handover.correct", `{"depositLineId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","correctAmount":10000,"reason":"Catatan transaksi"}`},
		{"resolveHandover", "POST", "finance/savings/handovers/" + testAccountID + "/resolve", "unit", "finance.handover.resolve", `{"note":"Catatan transaksi"}`},
		{"cancelHandover", "POST", "finance/savings/handovers/" + testAccountID + "/cancel", "unit", "finance.handover.cancel", ``},
		{"listCashDifferences", "GET", "finance/savings/cash-differences", "unit", "finance.cash_difference.read", ``},
		{"createShortageSettlement", "POST", "finance/savings/cash-differences/" + testAccountID + "/settlements", "unit", "finance.shortage.settle", `{"amount":10000}`},
		{"createCashTransfer", "POST", "finance/savings/cash-transfers", "unit", "finance.cash_transfer.create", `{"fromAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","toAccountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70","amount":10000,"reference":"Catatan transaksi"}`},
		{"listCashTransfers", "GET", "finance/savings/cash-transfers", "unit", "finance.cash_transfer.read", ``},
		{"createDayClose", "POST", "finance/savings/day-closes", "unit", "finance.day_close.create", `{"businessDate":"2027-01-11","denominations":[{"value":10000,"form":"note","quantity":1}]}`},
		{"recountDayClose", "POST", "finance/savings/day-closes/" + testAccountID + "/recount", "unit", "finance.day_close.create", `{"denominations":[{"value":10000,"form":"note","quantity":1}]}`},
		{"lockDayClose", "POST", "finance/savings/day-closes/" + testAccountID + "/lock", "unit", "finance.day_close.lock", `{}`},
		{"listDayCloses", "GET", "finance/savings/day-closes", "unit", "finance.day_close.read", ``},
		{"getDayClose", "GET", "finance/savings/day-closes/" + testAccountID, "unit", "finance.day_close.read", ``},
		{"listSavingsTasks", "GET", "finance/savings/tasks", "unit", "finance.task.read", ``},
	})
}

func TestHandoverCorrectionRequiresVersionAndRejectsApproval(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)
	path := "finance/savings/handovers/" + testAccountID + "/corrections"
	fields := `"depositLineId":"` + testAccountID + `","correctAmount":0,"reason":"Setoran tidak diterima"`
	headers := map[string]string{"Idempotency-Key": testIdempHeader}
	call := func(body string) int {
		return callFinanceReq(t, h, "treasurer", http.MethodPost, path, testUnit, headers, body).Code
	}
	if got := call("{" + fields + "}"); got != http.StatusPreconditionRequired {
		t.Fatalf("missing If-Match returned %d, want 428", got)
	}
	headers["If-Match"] = `"1"`
	if got := call("{" + fields + `,"approval":true}`); got != http.StatusUnprocessableEntity {
		t.Fatalf("unexpected approval field returned %d, want 422", got)
	}
}
