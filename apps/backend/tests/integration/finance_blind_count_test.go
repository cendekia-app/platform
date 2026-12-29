//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type mutableClock struct {
	mu  sync.RWMutex
	now time.Time
}

func (c *mutableClock) Now() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.now
}

func (c *mutableClock) set(t time.Time) {
	c.mu.Lock()
	c.now = t
	c.mu.Unlock()
}

type blindCountSettings struct{ setting.Service }

func (s blindCountSettings) Policy(ctx context.Context, key string, on value.Date, out any) error {
	if key == "finance.cash_denominations" {
		if list, ok := out.(*[]setting.Denomination); ok && list != nil {
			*list = []setting.Denomination{{Value: 5000, Form: "note"}, {Value: 1000, Form: "note"}}
			return nil
		}
	}
	return s.Service.Policy(ctx, key, on, out)
}

type blindCountFixture struct {
	*savingsWorld
	foundation   value.ID
	clock        *mutableClock
	cardCode     string
	deposit1ID   value.ID
	deposit2ID   value.ID
	line1ID      value.ID
	receipt1ID   value.ID
	receipt2ID   value.ID
	tellerRcptID value.ID
	// earlierRcptID is a1's receipt from before the hidden deposit, already counted.
	earlierRcptID value.ID
	earlierDepID  value.ID
	correctionID  value.ID
	holderCashID  value.ID
	dayCloseID    value.ID
	handoverID    value.ID
	weeklyID      value.ID
	exportJobID   value.ID
	deductionID   value.ID
	withdrawalID  value.ID
	payoutBatchID value.ID
	day1, day2    string
}

type blindReadCase struct {
	opID      string
	protected bool
	// counterRole selects who calls the operation ("treasurer" or "principal").
	counterRole string
	request     func(f *blindCountFixture) (method, path, body string, headers []string)
	// allowedStatuses accepts expected non-200 answers for hidden single-record reads or role-restricted endpoints.
	allowedStatuses []int
	// extra runs operation-specific assertions on the parsed response when status == 200.
	extra func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder)
}

// classifiedFinanceReads classifies every GET operation and read/export POST in
// apps/backend/modules/finance/openapi.yaml. Adding a new finance read
// operation without classifying it here fails TestFinanceReadOperationsClassified.
var classifiedFinanceReads = []blindReadCase{
	// --- Protected by the shared blind-count rule (MustCount / handoverMustCount) ---
	{
		opID: "listHandovers", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/handovers", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			assertNoHandoverAmounts(t, f.handoverID, rec.Body.Bytes())
		},
	},
	{
		opID: "getHandover", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/handovers/" + f.handoverID.String(), "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["expectedAmount"] != nil || body["differenceAmount"] != nil || body["correctionLines"] != nil {
				t.Errorf("getHandover leaked expected/difference/correctionLines: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "listCustodyAccounts", protected: true, counterRole: "principal",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/custody-accounts", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			for _, item := range page.Items {
				if item["id"] == f.holderCashID.String() && item["balance"] != nil {
					t.Errorf("listCustodyAccounts leaked holder balance %v", item["balance"])
				}
			}
		},
	},
	{
		opID: "getCustodyAccount", protected: true, counterRole: "principal",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/custody-accounts/" + f.holderCashID.String(), "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["balance"] != nil {
				t.Errorf("getCustodyAccount leaked holder balance %v", body["balance"])
			}
		},
	},
	{
		opID: "listSavingsTasks", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/tasks", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			for _, item := range page.Items {
				if (item["kind"] == "handover_awaiting_count" || item["kind"] == "handover_disputed") && item["amount"] != nil {
					t.Errorf("listSavingsTasks leaked handover task amount: %v", item)
				}
			}
		},
	},
	{
		opID: "listDayCloses", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/day-closes", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			assertDayCloseCustodyHidden(t, f.holderCashID, rec.Body.Bytes())
		},
	},
	{
		opID: "getDayClose", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/day-closes/" + f.dayCloseID.String(), "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			assertDayCloseCustodyHidden(t, f.holderCashID, rec.Body.Bytes())
		},
	},
	{
		opID: "listSavingsAccounts", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/accounts", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			for _, item := range page.Items {
				id := fmt.Sprint(item["id"])
				if (id == f.accounts["a1"].String() || id == f.accounts["a2"].String()) && item["pendingAmount"] != nil {
					t.Errorf("listSavingsAccounts exposed pendingAmount=%v for hidden student %s", item["pendingAmount"], id)
				}
				if id == f.accounts["b1"].String() && item["pendingAmount"] != float64(0) {
					t.Errorf("listSavingsAccounts hid pendingAmount on clean student b1: %v", item["pendingAmount"])
				}
			}
		},
	},
	{
		opID: "getSavingsAccount", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/accounts/" + f.accounts["a1"].String(), "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["pendingAmount"] != nil {
				t.Errorf("getSavingsAccount exposed pendingAmount=%v, want omitted", body["pendingAmount"])
			}
		},
	},
	{
		opID: "lookupSavingsCard", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "POST", "/finance/savings/cards/lookup", fmt.Sprintf(`{"cardCode":"%s"}`, f.cardCode), nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if len(page.Items) != 1 || page.Items[0]["pendingAmount"] != nil {
				t.Errorf("lookupSavingsCard exposed pendingAmount: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "listDeposits", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deposits", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			if strings.Contains(rec.Body.String(), f.deposit1ID.String()) || strings.Contains(rec.Body.String(), f.deposit2ID.String()) {
				t.Errorf("listDeposits returned hidden handover deposit: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "getDeposit", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deposits/" + f.deposit1ID.String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "listReceipts", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/receipts", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			body := rec.Body.String()
			if strings.Contains(body, f.receipt1ID.String()) || strings.Contains(body, f.receipt2ID.String()) {
				t.Errorf("listReceipts returned hidden handover receipt: %s", body)
			}
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			seen := 0
			for _, item := range page.Items {
				if item["id"] != f.tellerRcptID.String() && item["id"] != f.earlierRcptID.String() {
					continue
				}
				seen++
				if pending, ok := item["pendingAmount"]; ok {
					t.Errorf("receipt %v of a student with uncounted cash shows pendingAmount %v; any figure lets the counter work out the hidden 11500", item["id"], pending)
				}
			}
			if seen != 2 {
				t.Errorf("listReceipts returned %d of the student's 2 visible receipts", seen)
			}
		},
	},
	{
		opID: "getReceipt", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/receipts/" + f.receipt1ID.String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "getDepositReceipts", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deposits/" + f.deposit1ID.String() + "/receipts", "", []string{"Accept", "application/pdf"}
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "listDepositSuggestions", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deposit-suggestions?accountId=" + f.accounts["a2"].String(), "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if len(page.Items) != 1 || page.Items[0]["depositedTodayAmount"] != float64(0) {
				t.Errorf("listDepositSuggestions leaked depositedTodayAmount: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "listDepositCorrections", protected: true, counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/corrections", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			if strings.Contains(rec.Body.String(), f.correctionID.String()) {
				t.Errorf("listDepositCorrections returned correction on hidden line: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "getDepositCorrection", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/corrections/" + f.correctionID.String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "getReconciliationSummary", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/reports/reconciliation?date=" + f.day2, "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, _ *blindCountFixture, rec *httptest.ResponseRecorder) {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["staffCashTotal"] != float64(0) || body["suspenseTotal"] != float64(0) || body["differenceAmount"] != float64(0) {
				t.Errorf("getReconciliationSummary leaked locked staff cash: %s", rec.Body.String())
			}
		},
	},
	{
		opID: "createReportExport", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "POST", "/finance/savings/report-exports", fmt.Sprintf(`{"report":"reconciliation","format":"pdf","date":"%s"}`, f.day2), nil
		},
		allowedStatuses: []int{202},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			var job map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil {
				t.Fatal(err)
			}
			f.exportJobID = f.id(job)
		},
	},
	{
		opID: "downloadReport", protected: true, counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/jobs/" + f.exportJobID.String() + "/download", "", nil
		},
		allowedStatuses: []int{200},
	},

	// --- Non-leaking reads (credited student ledger only, non-pending tables, or console/board-only) ---
	{
		opID: "getFinanceJob", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/jobs/" + f.exportJobID.String(), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listSavingsMovements", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/accounts/" + f.accounts["a1"].String() + "/movements", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getSavingsPassbook", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/savings/accounts/%s/passbook?from=%s&to=%s", f.accounts["a1"], f.day1, f.day2), "", []string{"Accept", "application/pdf"}
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getBusinessDay", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/business-day", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getSavingsCardSheet", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/cards/sheet?classGroupId=" + f.classes["homeroom_a"].String(), "", []string{"Accept", "application/pdf"}
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listCashDifferences", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/cash-differences", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listCashTransfers", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/cash-transfers", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listDeductions", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deductions", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getDeduction", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/deductions/" + f.deductionID.String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "listPurposePayments", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/purpose-payments", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listDeductionPurposes", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/purposes", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listWithdrawals", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/withdrawals", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getWithdrawal", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/withdrawals/" + f.withdrawalID.String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "listDuePayouts", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/due-payouts", "", nil
		},
		allowedStatuses: []int{200},
		extra: func(t *testing.T, f *blindCountFixture, rec *httptest.ResponseRecorder) {
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			// Only the counted 50000 is due, and nothing else about the uncounted cash is said.
			if len(page.Items) != 1 || page.Items[0]["accountId"] != f.accounts["a1"].String() ||
				page.Items[0]["amount"] != float64(50000) || page.Items[0]["pendingAmount"] != nil {
				t.Errorf("listDuePayouts = %s, want only a1's counted 50000", rec.Body.String())
			}
		},
	},
	{
		opID: "listPayoutBatches", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/payout-batches", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getPayoutBatch", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/payout-batches/" + f.payoutBatchID.String(), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listPayouts", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/payouts", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getPayout", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/payouts/" + value.NewID().String(), "", nil
		},
		allowedStatuses: []int{404},
	},
	{
		opID: "getStudentStatement", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/savings/reports/accounts/%s?from=%s&to=%s", f.accounts["a1"], f.day1, f.day2), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listAccountStatement", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/savings/reports/accounts/%s/lines?from=%s&to=%s", f.accounts["a1"], f.day1, f.day2), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listClassGroupReport", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/savings/reports/class-groups/%s?from=%s&to=%s", f.classes["homeroom_a"], f.day1, f.day2), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listUnitReport", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/savings/reports/unit?from=%s&to=%s", f.day1, f.day2), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listDormantAccounts", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/reports/dormant-accounts?inactiveDays=30", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listWeeklyReports", counterRole: "principal",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/reports/weekly", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getWeeklyReport", counterRole: "principal",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/savings/reports/weekly/" + f.weeklyID.String(), "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "getLedgerReconciliation", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/ledger/reconciliation", "", nil
		},
		allowedStatuses: []int{200},
	},
	{
		opID: "listFoundationReport", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", fmt.Sprintf("/finance/foundation/savings/reports?from=%s&to=%s&asOfDate=%s", f.day1, f.day2, f.day2), "", []string{"X-Foundation-ID", f.foundation.String()}
		},
		allowedStatuses: []int{403},
	},
	{
		opID: "listReconciliationRuns", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/console/ledger/reconciliation-runs", "", nil
		},
		allowedStatuses: []int{403},
	},
	{
		opID: "listRegionalChecks", counterRole: "treasurer",
		request: func(f *blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/console/units/" + f.unit.String() + "/savings-regional-checks", "", nil
		},
		allowedStatuses: []int{403},
	},
	{
		opID: "listCollectionRefunds", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/collection-refunds", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listGatewaySettlements", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/gateway-settlements", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listGatewayReconciliations", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/gateway-reconciliations", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeePlans", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-plans", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeReliefs", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-reliefs", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getFeeBillRun", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-bill-runs/00112233-4455-4677-8899-aabbccddeeff", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listOpeningArrearBatches", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-opening-arrears", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeInvoices", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-invoices", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getFeeInvoice", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-invoices/00112233-4455-4677-8899-aabbccddeeff", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeePayments", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-payments", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeCash", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-cash", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeHandovers", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-handovers", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeDeposits", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-deposits", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeCorrections", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-corrections", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listFeeReceipts", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-receipts", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getFeeReceipt", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-receipts/00112233-4455-4677-8899-aabbccddeeff", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getFeeAging", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-aging", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getFeeMonthlySummary", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-monthly-summary?month=2026-12", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listGuardianFeeInvoices", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/guardian-fee-invoices", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listGuardianFeeReceipts", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/guardian-fee-receipts", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getGuardianFeeReceipt", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/guardian-fee-receipts/00112233-4455-4677-8899-aabbccddeeff", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "listGatewayPayments", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/gateway-payments", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		// A counter does not see a match of a bill they are counting (TestFeeBlindStatement).
		opID: "listFeeStatementLines", counterRole: "homeroom_a",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/fee-statement-lines", "", nil
		}, allowedStatuses: []int{403},
	},
	{
		opID: "getChildBills", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/family/bills", "", []string{"X-Child-ID", "00112233-4455-4677-8899-aabbccddeeff"}
		}, allowedStatuses: []int{404},
	},
	{
		opID: "getCollectionInstruction", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/collection-instructions/00112233-4455-4677-8899-aabbccddeeff", "", []string{"X-Child-ID", "00112233-4455-4677-8899-aabbccddeeff"}
		}, allowedStatuses: []int{404},
	},
	{
		// Only a guardian reads it, about their own child and without uncounted money (TestFamilySavings).
		opID: "getChildSavings", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/family/savings", "", []string{"X-Child-ID", "00112233-4455-4677-8899-aabbccddeeff"}
		}, allowedStatuses: []int{404},
	},
	{
		// Cendekia's console reads weekly totals of finished weeks; no one at a school can open it.
		opID: "getPilotMetrics", counterRole: "treasurer",
		request: func(*blindCountFixture) (string, string, string, []string) {
			return "GET", "/finance/console/pilot-metrics", "", nil
		}, allowedStatuses: []int{403},
	},
}

// TestFinanceReadOperationsClassified fails if any GET operation (or BodyRead /
// export POST) in modules/finance/openapi.yaml is missing from classifiedFinanceReads.
func TestFinanceReadOperationsClassified(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "modules", "finance", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	specOps := financeReadOpsFromOpenAPI(string(raw))
	classified := make(map[string]bool, len(classifiedFinanceReads))
	for _, tc := range classifiedFinanceReads {
		if classified[tc.opID] {
			t.Errorf("duplicate classification for %s", tc.opID)
		}
		classified[tc.opID] = true
	}
	for _, op := range specOps {
		if !classified[op] {
			t.Errorf("finance read operation %q in openapi.yaml is not classified in classifiedFinanceReads", op)
		}
	}
	for op := range classified {
		if !slices.Contains(specOps, op) {
			t.Errorf("classified operation %q no longer exists as a finance read in openapi.yaml", op)
		}
	}
}

func financeReadOpsFromOpenAPI(spec string) []string {
	pathRe := regexp.MustCompile(`^  (/[^:]+):$`)
	methodRe := regexp.MustCompile(`^    (get|post|put|patch|delete):$`)
	opRe := regexp.MustCompile(`^      operationId:\s*(\S+)`)
	inPaths := false
	method := ""
	var out []string
	for _, line := range strings.Split(spec, "\n") {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if inPaths && len(line) > 0 && line[0] != ' ' {
			break
		}
		if !inPaths {
			continue
		}
		if pathRe.MatchString(line) {
			method = ""
			continue
		}
		if m := methodRe.FindStringSubmatch(line); m != nil {
			method = m[1]
			continue
		}
		if m := opRe.FindStringSubmatch(line); m != nil {
			op := m[1]
			if method == "get" || op == "lookupSavingsCard" || op == "createReportExport" {
				out = append(out, op)
			}
		}
	}
	return out
}

func newBlindCountFixture(t *testing.T) *blindCountFixture {
	t.Helper()
	mods := make([]fx.Option, 0, len(servingModules)+4)
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, mods...)
	w := &savingsWorld{
		last: new(lastCall),
		t:    t, db: d, logs: new(bytes.Buffer), unit: value.NewID(),
		staff: map[string]value.ID{}, classes: map[string]value.ID{},
		subjects: map[string]string{}, students: map[string]value.ID{}, accounts: map[string]value.ID{},
	}
	foundation := value.NewID()
	seedOrgUnits(t, d.Owner, foundation, w.unit)
	d.ClearSavings(t, w.unit)
	w.exec = func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	var seeder entitlement.Seeder
	seed := fx.New(app.Kernel(t.Context(), testConfig(d.ConsoleURL), slog.New(slog.DiscardHandler)), entitlement.Module, fx.Populate(&seeder))
	if err := seed.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, seed = seed.Stop(context.WithoutCancel(t.Context())), nil })
	if err := seeder.Seed(tenancy.WithConsole(t.Context()), foundation, w.unit); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"finance.teller_deposit", "finance.cash_custody", "finance.day_close", "finance.deduction", "finance.withdrawal", "finance.payout"} {
		w.exec(`INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ($1, $2, true)`, key, w.unit)
	}
	w.exec(`INSERT INTO access.membership (unit_id, subject, read_only) VALUES ($1, 'operator', false)`, w.unit)
	w.exec(`INSERT INTO access.membership_role (unit_id, subject, role) VALUES ($1, 'operator', 'operator')`, w.unit)
	year, semester, grade := value.NewID(), value.NewID(), value.NewID()
	w.exec(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')`, year, w.unit)
	w.exec(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,'2026-07-13','2026-12-19'),($4,$2,$3,2,'2027-01-04','2027-06-30')`, value.NewID(), w.unit, year, semester)
	w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)`, grade, w.unit)

	clock := &mutableClock{now: time.Date(2027, 2, 11, 3, 0, 0, 0, time.UTC)}
	w.router = signedInHandlerWithLog(t, d.AppURL, slog.New(slog.NewJSONHandler(w.logs, nil)), append(mods, modules.BindRelations,
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
		fx.Decorate(func(s setting.Service) setting.Service { return blindCountSettings{s} }),
	)...)

	w.subjects["operator"] = "operator"
	for _, s := range []struct{ key, role, position string }{
		{"operator", "operator", "operator"},
		{"homeroom_a", "homeroom_teacher", "teacher"},
		{"homeroom_b", "homeroom_teacher", "teacher"},
		{"treasurer", "treasurer", "treasurer"},
		{"principal", "principal", "principal"},
	} {
		staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff",
			fmt.Sprintf(`{"fullName":"Staf %s","gender":"female","assignment":{"position":"%s","startsOn":"2026-07-13"}}`, s.key, s.position)), 201))
		account := value.NewID()
		w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)`, account, account.String(), staff, foundation)
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, w.unit, account, foundation)
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)`, w.unit, account, s.role)
		w.subjects[s.key] = account.String()
		w.staff[s.key] = staff
		if s.position == "teacher" {
			class := w.id(w.must(w.call(w.subjects["operator"], "POST", "/roster/class-groups",
				fmt.Sprintf(`{"schoolYearId":"%s","gradeLevelId":"%s","name":"7%s","homeroomStaffId":"%s"}`, year, grade, strings.ToUpper(s.key[len(s.key)-1:]), staff)), 201))
			w.classes[s.key] = class
		}
	}
	// Board member (read-only unit membership, no staff record) to verify AC-034 custody at lock is recorded.
	board := value.NewID()
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)`, board, board.String(), foundation)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)`, w.unit, board, foundation)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')`, w.unit, board)
	w.subjects["board"] = board.String()

	for _, s := range []struct{ name, class string }{{"a1", "homeroom_a"}, {"a2", "homeroom_a"}, {"b1", "homeroom_b"}} {
		student := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/students",
			fmt.Sprintf(`{"fullName":"Siswa %s","nis":"%s","gender":"male","birthDate":"2012-03-04","admission":{"kind":"new"}}`, s.name, "1"+s.name)), 201))
		w.must(w.call(w.subjects["operator"], "POST", "/roster/enrolments",
			fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, semester, w.classes[s.class])), 201)
		w.students[s.name] = student
		w.accounts[s.name] = w.id(w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/accounts", fmt.Sprintf(`{"studentId":"%s"}`, student)), 201))
	}

	f := &blindCountFixture{
		savingsWorld: w, foundation: foundation, clock: clock,
		cardCode: "BBBBBBBBBBBBBBBBBBBBBBBBBB", day1: "2027-02-11", day2: "2027-02-12",
		weeklyID: value.NewID(), deductionID: value.NewID(), withdrawalID: value.NewID(), payoutBatchID: value.NewID(),
	}
	w.exec(`INSERT INTO finance.savings_card(id,unit_id,account_id,code,issue_key,status,issued_at) VALUES ($1,$2,$3,$4,'card-a1','active',now())`,
		value.NewID(), w.unit, w.accounts["a1"], f.cardCode)
	w.exec(`INSERT INTO finance.weekly_report(id,unit_id,week_start,staff) VALUES ($1,$2,'2027-02-01','[]'::jsonb)`,
		f.weeklyID, w.unit)
	// An open payout of the class whose later cash is still uncounted.
	w.exec(`INSERT INTO finance.payout_batch(id,unit_id,pay_on,status,requested_by,requested_at,decided_by,decided_at) VALUES ($1,$2,'2027-02-11','open',$3,now(),$4,now())`,
		f.payoutBatchID, w.unit, w.staff["treasurer"], w.staff["principal"])
	w.exec(`INSERT INTO finance.payout_batch_class(unit_id,batch_id,class_group_id) VALUES ($1,$2,$3)`, w.unit, f.payoutBatchID, w.classes["homeroom_a"])

	// First a1 saves 50000 and the treasurer counts it, so a1 has a settled receipt from before the hidden deposit.
	earlier := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":50000}]}`, w.classes["homeroom_a"], w.accounts["a1"])), 201)
	f.earlierDepID = w.id(earlier)
	f.earlierRcptID, _ = value.ParseID(fmt.Sprint(earlier["lines"].([]any)[0].(map[string]any)["receiptId"]))
	var cashA value.ID
	if err := d.Owner.QueryRow(t.Context(), `SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_id=$2`, w.unit, w.staff["homeroom_a"]).Scan(&cashA); err != nil {
		t.Fatal(err)
	}
	ha := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, cashA)), 201)
	w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/handovers/"+w.id(ha).String()+"/count", `{"countedAmount":50000}`, "If-Match", fmt.Sprintf(`"%v"`, ha["version"])), 200)

	// Day 1 (2027-02-11): homeroom_a collects 11500 for a1 (held across lock); homeroom_b collects 5000 for b1 and hands it over cleanly.
	dep1 := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":11500}]}`, w.classes["homeroom_a"], w.accounts["a1"])), 201)
	f.deposit1ID = w.id(dep1)
	lines1 := dep1["lines"].([]any)
	line1 := lines1[0].(map[string]any)
	f.line1ID, _ = value.ParseID(fmt.Sprint(line1["depositLineId"]))
	f.receipt1ID, _ = value.ParseID(fmt.Sprint(line1["receiptId"]))

	w.must(w.call(w.subjects["homeroom_b"], "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":5000}]}`, w.classes["homeroom_b"], w.accounts["b1"])), 201)
	var cashB value.ID
	if err := d.Owner.QueryRow(t.Context(), `SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_id=$2`, w.unit, w.staff["homeroom_b"]).Scan(&cashB); err != nil {
		t.Fatal(err)
	}
	hb := w.must(w.call(w.subjects["homeroom_b"], "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, cashB)), 201)
	w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/handovers/"+w.id(hb).String()+"/count", `{"countedAmount":5000}`, "If-Match", fmt.Sprintf(`"%v"`, hb["version"])), 200)

	// Lock Day 1 so staff_custody records homeroom_a's 11500 (AC-034) and ReconciliationSummary has a locked day.
	dc := w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/day-closes",
		fmt.Sprintf(`{"businessDate":"%s","denominations":[{"value":5000,"form":"note","quantity":11}]}`, f.day1)), 201)
	f.dayCloseID = w.id(dc)
	dc = w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/day-closes/"+f.dayCloseID.String()+"/recount",
		`{"denominations":[{"value":5000,"form":"note","quantity":11}]}`, "If-Match", fmt.Sprintf(`"%v"`, dc["version"])), 200)
	w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/day-closes/"+f.dayCloseID.String()+"/lock",
		`{}`, "If-Match", fmt.Sprintf(`"%v"`, dc["version"])), 200)

	// Day 2 (2027-02-12): homeroom_a collects 6000 for a2, proposes a correction on a1's line, and submits a handover of 17500.
	clock.set(time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC))
	dep2 := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":6000}]}`, w.classes["homeroom_a"], w.accounts["a2"])), 201)
	f.deposit2ID = w.id(dep2)
	line2 := dep2["lines"].([]any)[0].(map[string]any)
	f.receipt2ID, _ = value.ParseID(fmt.Sprint(line2["receiptId"]))

	corr := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/corrections",
		fmt.Sprintf(`{"depositLineId":"%s","correctedAmount":11000,"reason":"Jumlah salah tulis pada buku"}`, f.line1ID)), 201)
	f.correctionID = w.id(corr)

	if err := d.Owner.QueryRow(t.Context(), `SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_id=$2`, w.unit, w.staff["homeroom_a"]).Scan(&f.holderCashID); err != nil {
		t.Fatal(err)
	}
	h := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, f.holderCashID)), 201)
	f.handoverID = w.id(h)

	w.enableTeller()
	// Treasurer also records a 2000 teller deposit on a1; their own receipt's pendingAmount must not reveal the hidden 11500.
	tellerDep := w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/deposits/teller",
		fmt.Sprintf(`{"accountId":"%s","amount":2000}`, w.accounts["a1"])), 201)
	tellerLine := tellerDep["lines"].([]any)[0].(map[string]any)
	f.tellerRcptID, _ = value.ParseID(fmt.Sprint(tellerLine["receiptId"]))
	return f
}

func assertNoSecretAmounts(t *testing.T, op string, body []byte) {
	t.Helper()
	text := string(body)
	for _, secret := range []string{"17500", "17.500", "11500", "11.500", "6000", "6.000"} {
		if strings.Contains(text, secret) {
			t.Errorf("%s leaked %s in response: %s", op, secret, text)
		}
	}
}

func assertNoHandoverAmounts(t *testing.T, handoverID value.ID, raw []byte) {
	t.Helper()
	var page struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	for _, item := range page.Items {
		if item["id"] == handoverID.String() && (item["expectedAmount"] != nil || item["differenceAmount"] != nil || item["correctionLines"] != nil) {
			t.Errorf("listHandovers leaked hidden handover fields: %v", item)
		}
	}
}

func assertDayCloseCustodyHidden(t *testing.T, holderCashID value.ID, raw []byte) {
	t.Helper()
	checkOne := func(dc map[string]any) {
		rows, _ := dc["staffCustodyAtLock"].([]any)
		for _, r := range rows {
			m := r.(map[string]any)
			if m["custodyAccountId"] == holderCashID.String() && m["amount"] != nil {
				t.Errorf("day close leaked staffCustodyAtLock amount: %v", m)
			}
		}
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	if items, ok := obj["items"].([]any); ok {
		for _, it := range items {
			checkOne(it.(map[string]any))
		}
		return
	}
	checkOne(obj)
}

func waitExportReady(t *testing.T, f *blindCountFixture, subject string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rec := f.call(subject, "GET", "/finance/jobs/"+f.exportJobID.String(), "")
		if rec.Code == 200 {
			var job map[string]any
			if json.Unmarshal(rec.Body.Bytes(), &job) == nil && job["status"] == "succeeded" {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("export job %s did not succeed in time", f.exportJobID)
}

// TestBlindCountOverHTTP visits every classified finance read/export operation
// over HTTP while a handover is open and while it is disputed before recounting,
// asserting that the expected amount (17500 = 11500 + 6000) cannot be read or
// summed, while the holder keeps seeing their own deposits and receipts and
// AC-034 custody at lock stays persisted for non-counters.
func TestBlindCountOverHTTP(t *testing.T) {
	t.Parallel()
	f := newBlindCountFixture(t)

	runSuite := func(phase string) {
		t.Helper()
		for _, tc := range classifiedFinanceReads {
			role := tc.counterRole
			if tc.opID == "downloadReport" {
				waitExportReady(t, f, f.subjects[role])
			}
			method, path, body, headers := tc.request(f)
			rec := f.call(f.subjects[role], method, path, body, headers...)
			if !slices.Contains(tc.allowedStatuses, rec.Code) {
				t.Errorf("%s/%s (%s): status %d, want one of %v: %s", phase, tc.opID, role, rec.Code, tc.allowedStatuses, rec.Body.String())
				continue
			}
			assertNoSecretAmounts(t, phase+"/"+tc.opID+"("+role+")", rec.Body.Bytes())
			if rec.Code == 200 || rec.Code == 202 {
				if tc.extra != nil {
					tc.extra(t, f, rec)
				}
			}
		}
		// Also check getDayClose PDF representation directly.
		pdf := f.call(f.subjects["treasurer"], "GET", "/finance/savings/day-closes/"+f.dayCloseID.String(), "", "Accept", "application/pdf")
		if pdf.Code != 200 {
			t.Errorf("%s/getDayClose(pdf): status %d: %s", phase, pdf.Code, pdf.Body.String())
		} else {
			assertNoSecretAmounts(t, phase+"/getDayClose(pdf)", pdf.Body.Bytes())
			if !strings.Contains(pdf.Body.String(), "Disembunyikan") {
				t.Errorf("%s/getDayClose(pdf): expected withheld placeholder, got %s", phase, pdf.Body.String())
			}
		}
	}

	// An earlier, counted receipt of a student whose later cash is uncounted omits the pending amount in every format.
	pendingWithheld := func(phase, subject string) {
		t.Helper()
		path := "/finance/savings/receipts/" + f.earlierRcptID.String()
		if slip := f.must(f.call(f.subjects[subject], "GET", path, ""), 200); slip["pendingAmount"] != nil {
			t.Errorf("%s: %s reads pendingAmount %v on the earlier receipt", phase, subject, slip["pendingAmount"])
		}
		pdf := f.call(f.subjects[subject], "GET", "/finance/savings/deposits/"+f.earlierDepID.String()+"/receipts", "", "Accept", "application/pdf")
		if pdf.Code != 200 || !strings.Contains(pdf.Body.String(), "Menunggu dihitung") {
			t.Errorf("%s: %s earlier receipt PDF has no withheld placeholder: %d", phase, subject, pdf.Code)
		}
		assertNoSecretAmounts(t, phase+"/earlier receipt PDF ("+subject+")", pdf.Body.Bytes())
	}

	// Phase 1: open handover — neither treasurer nor principal can read/sum 17500, 11500 or 6000.
	runSuite("open")
	pendingWithheld("open", "treasurer")
	pendingWithheld("open", "principal")

	// Holder keeps seeing their own deposits, receipts (JSON + PDF), and custody balance; board sees AC-034 custody at lock.
	if rec := f.call(f.subjects["homeroom_a"], "GET", "/finance/savings/deposits/"+f.deposit1ID.String(), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "11500") {
		t.Errorf("holder cannot read own deposit: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.call(f.subjects["homeroom_a"], "GET", "/finance/savings/receipts/"+f.receipt1ID.String(), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "11500") {
		t.Errorf("holder cannot read own receipt: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.call(f.subjects["homeroom_a"], "GET", "/finance/savings/deposits/"+f.deposit1ID.String()+"/receipts", "", "Accept", "application/pdf"); rec.Code != 200 {
		t.Errorf("holder cannot print own receipts: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.call(f.subjects["homeroom_a"], "GET", "/finance/savings/custody-accounts/"+f.holderCashID.String(), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "17500") {
		t.Errorf("holder cannot read own custody balance: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.call(f.subjects["board"], "GET", "/finance/savings/day-closes/"+f.dayCloseID.String(), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "11500") {
		t.Errorf("board lost AC-034 custody at lock: %d %s", rec.Code, rec.Body.String())
	}

	// Phase 2: treasurer submits a wrong first count (10000) -> handover becomes disputed; BOTH treasurer and principal must still recount.
	disputed := f.must(f.call(f.subjects["treasurer"], "POST", "/finance/savings/handovers/"+f.handoverID.String()+"/count",
		`{"countedAmount":10000}`, "If-Match", `"1"`), 200)
	if disputed["status"] != "disputed" || disputed["expectedAmount"] != nil {
		t.Fatalf("first count response: %v", disputed)
	}
	runSuite("disputed-treasurer")
	pendingWithheld("disputed", "treasurer")
	pendingWithheld("disputed", "principal")
	// Check principal as second pending recounter on the protected reads they have access to.
	for _, path := range []string{
		"/finance/savings/handovers/" + f.handoverID.String(),
		"/finance/savings/custody-accounts/" + f.holderCashID.String(),
		"/finance/savings/tasks",
		"/finance/savings/day-closes/" + f.dayCloseID.String(),
		"/finance/savings/accounts/" + f.accounts["a1"].String(),
		"/finance/savings/deposits",
		"/finance/savings/receipts",
		"/finance/savings/corrections",
		"/finance/savings/reports/reconciliation?date=" + f.day2,
	} {
		rec := f.call(f.subjects["principal"], "GET", path, "")
		if rec.Code != 200 {
			t.Errorf("disputed-principal %s: status %d: %s", path, rec.Code, rec.Body.String())
			continue
		}
		assertNoSecretAmounts(t, "disputed-principal "+path, rec.Body.Bytes())
	}

	// Phase 3: principal recounts (12000, still disputed) -> principal now sees 17500, while treasurer still cannot.
	recounted := f.must(f.call(f.subjects["principal"], "POST", "/finance/savings/handovers/"+f.handoverID.String()+"/count",
		`{"countedAmount":12000}`, "If-Match", fmt.Sprintf(`"%v"`, disputed["version"])), 200)
	if recounted["expectedAmount"] != float64(17500) {
		t.Errorf("principal after recount: expectedAmount=%v, want 17500", recounted["expectedAmount"])
	}
	slip := f.must(f.call(f.subjects["principal"], "GET", "/finance/savings/receipts/"+f.earlierRcptID.String(), ""), 200)
	if slip["pendingAmount"] != float64(50000) {
		t.Errorf("principal after recount: earlier receipt pendingAmount=%v, want 50000", slip["pendingAmount"])
	}
	if slip["lineStatus"] != "pending" || slip["currentStatus"] != "credited" {
		t.Errorf("counted receipt: at issue %v, now %v; want pending, credited", slip["lineStatus"], slip["currentStatus"])
	}
	pendingWithheld("after-principal-recount", "treasurer")
	if rec := f.call(f.subjects["principal"], "GET", "/finance/savings/custody-accounts/"+f.holderCashID.String(), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "17500") {
		t.Errorf("principal custody after recount: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.call(f.subjects["treasurer"], "GET", "/finance/savings/handovers/"+f.handoverID.String(), ""); rec.Code != 200 {
		t.Fatalf("treasurer getHandover: %d %s", rec.Code, rec.Body.String())
	} else {
		assertNoSecretAmounts(t, "after-principal-recount/treasurer-handover", rec.Body.Bytes())
	}
	if rec := f.call(f.subjects["treasurer"], "GET", "/finance/savings/deposits/"+f.deposit1ID.String(), ""); rec.Code != 404 {
		t.Errorf("treasurer who still must recount read deposit: %d %s", rec.Code, rec.Body.String())
	}
}
