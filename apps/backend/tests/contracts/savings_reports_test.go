package contracts

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

func TestSavingsReportContractsRequireReportServices(t *testing.T) {
	t.Parallel()
	checkSavingsHandlers(t, []savingsStub{
		{"getStudentStatement", "GET", "finance/savings/reports/accounts/" + testAccountID, "unit", "finance.report.read", ``},
		{"listAccountStatement", "GET", "finance/savings/reports/accounts/" + testAccountID + "/lines", "unit", "finance.report.read", ``},
		{"listClassGroupReport", "GET", "finance/savings/reports/class-groups/" + testAccountID, "unit", "finance.report.read", ``},
		{"listUnitReport", "GET", "finance/savings/reports/unit", "unit", "finance.report.read", ``},
		{"listFoundationReport", "GET", "finance/foundation/savings/reports", "foundation", "finance.foundation_report.read", ``},
		{"listDormantAccounts", "GET", "finance/savings/reports/dormant-accounts", "unit", "finance.report.read", ``},
		{"getReconciliationSummary", "GET", "finance/savings/reports/reconciliation", "unit", "finance.reconciliation.read", ``},
		{"listWeeklyReports", "GET", "finance/savings/reports/weekly", "unit", "finance.weekly_report.read", ``},
		{"getWeeklyReport", "GET", "finance/savings/reports/weekly/" + testAccountID, "unit", "finance.weekly_report.read", ``},
		{"createReportExport", "POST", "finance/savings/report-exports", "unit", "finance.report.export", `{"report":"unit","format":"xlsx"}`},
		{"getFinanceJob", "GET", "finance/jobs/" + testAccountID, "unit", "finance.report.export", ``},
		{"downloadReport", "GET", "finance/jobs/" + testAccountID + "/download", "unit", "finance.report.export", ""},
	}, assertReportUnavailable)
}

func TestFoundationReportFormats(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, func(ctx huma.Context, permission string) bool {
		return ctx.Header("X-Foundation-ID") == foundation && permission == "finance.foundation_report.read"
	})
	for _, format := range []string{"application/pdf", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "*/*"} {
		headers := map[string]string{"X-Foundation-ID": foundation, "Accept": format}
		assertReportUnavailable(t, callFinanceReq(t, h, "board", http.MethodGet, "finance/foundation/savings/reports", "", headers, ""))
	}
}

func assertReportUnavailable(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("unwired report: %d %s", w.Code, w.Body.String())
	}
}
