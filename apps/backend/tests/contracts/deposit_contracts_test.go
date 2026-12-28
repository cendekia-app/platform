package contracts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

type savingsStub struct{ name, method, path, scope, permission, body string }

func checkSavingsStubs(t *testing.T, cases []savingsStub) {
	t.Helper()
	checkSavingsHandlers(t, cases, assert501Problem)
}

func checkSavingsHandlers(t *testing.T, cases []savingsStub, check func(*testing.T, *httptest.ResponseRecorder)) {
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
				headers["X-Foundation-ID"] = foundation
			}
			if w := callFinanceReq(t, closed, subject, tc.method, tc.path, unit, headers, tc.body); w.Code != http.StatusForbidden {
				t.Fatalf("without a permission grant got %d, want 403", w.Code)
			}
			check(t, callFinanceReq(t, router, subject, tc.method, tc.path, unit, headers, tc.body))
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
	})
}

func TestRegionalCheckContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	checkSavingsStubs(t, []savingsStub{
		{"recordRegionalCheck", "POST", "finance/console/units/" + testAccountID + "/savings-regional-checks", "console", "finance.regional_check.create", `{"checkedOn":"2027-01-11","reviewBy":"2027-06-01","region":"Kabupaten Uji","authority":"Catatan transaksi","scope":"school_held_voluntary_savings","outcome":"no_ban_found","sources":"Dokumen peraturan daerah"}`},
		{"listRegionalChecks", "GET", "finance/console/units/" + testAccountID + "/savings-regional-checks", "console", "finance.regional_check.read", ``},
	})
}

func TestDepositValidation(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)
	for _, query := range []string{"", "?accountId=" + testAccountID + "&classGroupId=" + testClassGroupID} {
		w := callFinance(t, h, "treasurer", http.MethodGet, "finance/savings/deposit-suggestions"+query, testUnit)
		var problem struct{ Type string }
		if w.Code != http.StatusUnprocessableEntity || json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Type != "https://cendekia.app/problems/class-group-required" {
			t.Fatalf("invalid selectors got %d %s", w.Code, w.Body.String())
		}
	}
	for _, action := range []string{"approve", "reject", "cancel"} {
		body := ""
		if action == "reject" {
			body = `{"reason":"Catatan transaksi"}`
		}
		for version, want := range map[string]int{"": http.StatusPreconditionRequired, "bad": http.StatusUnprocessableEntity} {
			headers := map[string]string{"Idempotency-Key": testIdempHeader, "If-Match": version}
			w := callFinanceReq(t, h, "treasurer", http.MethodPost, "finance/savings/corrections/"+testAccountID+"/"+action, testUnit, headers, body)
			if w.Code != want {
				t.Errorf("%s with version %q got %d, want %d", action, version, w.Code, want)
			}
		}
	}
	assert501Problem(t, callFinanceReq(t, h, "treasurer", http.MethodGet, "finance/savings/receipts/"+testAccountID, testUnit, map[string]string{"Accept": "*/*"}, ""))
}
