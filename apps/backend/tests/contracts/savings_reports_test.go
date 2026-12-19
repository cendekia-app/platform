package contracts

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

func TestSavingsReportContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	checkSavingsStubs(t, []savingsStub{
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
	})
}

func TestFoundationReportFormats(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, func(ctx huma.Context, permission string) bool {
		return ctx.Header("X-Foundation-ID") == foundation && permission == "finance.foundation_report.read"
	})
	for _, format := range []string{"application/pdf", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "*/*"} {
		headers := map[string]string{"X-Foundation-ID": foundation, "Accept": format}
		assert501Problem(t, callFinanceReq(t, h, "board", http.MethodGet, "finance/foundation/savings/reports", "", headers, ""))
	}
}
