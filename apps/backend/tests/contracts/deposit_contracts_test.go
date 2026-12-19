package contracts

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

type savingsStub struct{ name, method, path, scope, permission, body string }

func checkSavingsStubs(t *testing.T, cases []savingsStub) {
	t.Helper()
	closed := financeRouter(t, nil)
	var current savingsStub
	router := financeRouter(t, func(ctx huma.Context, permission string) bool {
		return ctx.Operation().OperationID == current.name && permission == current.permission && ctx.Operation().Extensions["x-scope"] == current.scope
	})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current = tc
			headers := map[string]string{"If-Match": `"1"`, "Idempotency-Key": testIdempHeader}
			subject, unit := "treasurer", testUnit
			if tc.scope == "console" {
				subject, unit = "console", ""
			}
			if tc.scope == "foundation" {
				subject, unit = "board", ""
				headers["X-Foundation-ID"] = testUnit
			}
			if w := callFinanceReq(t, closed, subject, tc.method, tc.path, unit, headers, tc.body); w.Code != http.StatusForbidden {
				t.Fatalf("without a permission grant got %d, want 403", w.Code)
			}
			assert501Problem(t, callFinanceReq(t, router, subject, tc.method, tc.path, unit, headers, tc.body))
		})
	}
}

func TestSavingsDepositContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	checkSavingsStubs(t, []savingsStub{
		{"listDepositSuggestions", "GET", "finance/savings/deposit-suggestions?accountId=" + testAccountID, "unit", "finance.deposit_suggestion.read", ``},
		{"createTellerDeposit", "POST", "finance/savings/deposits/teller", "unit", "finance.deposit.create", `{"accountId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","amount":10000}`},
		{"listDeposits", "GET", "finance/savings/deposits", "unit", "finance.deposit.read", ``},
		{"getDeposit", "GET", "finance/savings/deposits/" + testAccountID, "unit", "finance.deposit.read", ``},
		{"listReceipts", "GET", "finance/savings/receipts", "unit", "finance.receipt.read", ``},
		{"getReceipt", "GET", "finance/savings/receipts/" + testAccountID, "unit", "finance.receipt.read", ``},
		{"getDepositReceipts", "GET", "finance/savings/deposits/" + testAccountID + "/receipts", "unit", "finance.receipt.read", ``},
		{"createDepositCorrection", "POST", "finance/savings/corrections", "unit", "finance.correction.create", `{"depositLineId":"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69","reason":"Catatan transaksi"}`},
		{"listDepositCorrections", "GET", "finance/savings/corrections", "unit", "finance.correction.read", ``},
		{"getDepositCorrection", "GET", "finance/savings/corrections/" + testAccountID, "unit", "finance.correction.read", ``},
		{"approveDepositCorrection", "POST", "finance/savings/corrections/" + testAccountID + "/approve", "unit", "finance.correction.approve", ``},
		{"rejectDepositCorrection", "POST", "finance/savings/corrections/" + testAccountID + "/reject", "unit", "finance.correction.approve", `{"reason":"Catatan transaksi"}`},
		{"cancelDepositCorrection", "POST", "finance/savings/corrections/" + testAccountID + "/cancel", "unit", "finance.correction.create", ``},
		{"recordRegionalCheck", "POST", "finance/console/units/" + testAccountID + "/savings-regional-checks", "console", "finance.regional_check.create", `{"checkedOn":"2027-01-11","reviewBy":"2027-06-01","region":"Kabupaten Uji","authority":"Catatan transaksi","scope":"school_held_voluntary_savings","outcome":"no_ban_found","sources":"Dokumen peraturan daerah"}`},
		{"listRegionalChecks", "GET", "finance/console/units/" + testAccountID + "/savings-regional-checks", "console", "finance.regional_check.read", ``},
	})
}
