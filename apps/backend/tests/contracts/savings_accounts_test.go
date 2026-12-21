package contracts

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

const (
	testAccountID    = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"
	testStudentID    = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"
	testClassGroupID = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77"
	testCardID       = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a76"
	testCardCode     = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	testIdempHeader  = "k1"
)

func callFinanceReq(t *testing.T, h http.Handler, subject, method, path, unitID string, headers map[string]string, body string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := t.Context()
	if subject != "" {
		ctx = tenancy.WithSubject(ctx, subject)
	}
	var bodyReader *bytes.Reader
	if body != "" {
		bodyReader = bytes.NewReader([]byte(body))
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/"+path, bodyReader)
	if unitID != "" {
		req.Header.Set(tenancy.Header, unitID)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func assert501Problem(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	var problem app.ProblemDetails
	if w.Code != http.StatusNotImplemented ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
		json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
		problem.Status != http.StatusNotImplemented ||
		problem.Type != "https://cendekia.app/problems/not-implemented" ||
		problem.Title != "Fitur ini belum tersedia" {
		t.Fatalf("expected 501 RFC 9457 problem, got %d %v %s", w.Code, w.Header(), w.Body.String())
	}
}

func TestSavingsAccountAndCardContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	closed := financeRouter(t, nil)

	cases := []struct {
		name       string
		subject    string
		method     string
		path       string
		headers    map[string]string
		body       string
		permission string
	}{
		{
			name:       "listSavingsAccounts",
			subject:    "treasurer",
			method:     http.MethodGet,
			path:       "finance/savings/accounts",
			permission: "finance.account.read",
		},
		{
			name:       "listSavingsAccounts_board_readonly",
			subject:    "board",
			method:     http.MethodGet,
			path:       "finance/savings/accounts",
			permission: "finance.account.read",
		},
		{
			name:       "createSavingsAccount",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/accounts",
			headers:    map[string]string{"Idempotency-Key": testIdempHeader},
			body:       `{"studentId":"` + testStudentID + `"}`,
			permission: "finance.account.create",
		},
		{
			name:       "freezeSavingsAccount",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/accounts/" + testAccountID + "/freeze",
			headers:    map[string]string{"If-Match": `"1"`},
			body:       `{"reason":"Kartu hilang dan diminta dibekukan sementara"}`,
			permission: "finance.account.update_status",
		},
		{
			// The stub checks only the shared update_status grant. FR-003's
			// principal-only unfreeze and treasurer-only close are enforced by
			// the use cases, with their own tests, when the handlers land.
			name:       "unfreezeSavingsAccount",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/accounts/" + testAccountID + "/unfreeze",
			headers:    map[string]string{"If-Match": `"2"`},
			permission: "finance.account.update_status",
		},
		{
			name:       "closeSavingsAccount",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/accounts/" + testAccountID + "/close",
			headers:    map[string]string{"If-Match": `"3"`},
			permission: "finance.account.update_status",
		},
		{
			name:       "listSavingsMovements",
			subject:    "treasurer",
			method:     http.MethodGet,
			path:       "finance/savings/accounts/" + testAccountID + "/movements",
			permission: "finance.account.read",
		},
		{
			name:       "getSavingsPassbook",
			subject:    "treasurer",
			method:     http.MethodGet,
			path:       "finance/savings/accounts/" + testAccountID + "/passbook?from=2027-01-01&to=2027-12-31",
			headers:    map[string]string{"Accept": "application/pdf"},
			permission: "finance.passbook.read",
		},
		{
			name:       "issueSavingsCard",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/accounts/" + testAccountID + "/cards",
			headers:    map[string]string{"Idempotency-Key": testIdempHeader},
			permission: "finance.savings_card.create",
		},
		{
			name:       "blockSavingsCard",
			subject:    "treasurer",
			method:     http.MethodPost,
			path:       "finance/savings/cards/" + testCardID + "/block",
			headers:    map[string]string{"If-Match": `"1"`},
			body:       `{"reason":"lost"}`,
			permission: "finance.savings_card.block",
		},
		{
			name:       "getSavingsCardSheet",
			subject:    "treasurer",
			method:     http.MethodGet,
			path:       "finance/savings/cards/sheet?classGroupId=" + testClassGroupID,
			headers:    map[string]string{"Accept": "application/pdf"},
			permission: "finance.card.read",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if w := callFinanceReq(t, closed, tc.subject, tc.method, tc.path, testUnit, tc.headers, tc.body); w.Code != http.StatusForbidden {
				t.Fatalf("without authorizer: got %d, want 403: %s", w.Code, w.Body.String())
			}

			h := financeRouter(t, func(ctx huma.Context, p string) bool {
				return p == tc.permission && allowFinance(ctx, p)
			})
			w := callFinanceReq(t, h, tc.subject, tc.method, tc.path, testUnit, tc.headers, tc.body)
			assert501Problem(t, w)
		})
	}
}

func TestSavingsAccountAndCardScopeAndValidation(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)

	cases := []struct {
		name    string
		subject string
		method  string
		path    string
		unitID  string
		headers map[string]string
		body    string
		want    int
	}{
		// Tenancy & scope enforcement
		{"unauthenticated list accounts", "", http.MethodGet, "finance/savings/accounts", testUnit, nil, "", http.StatusUnauthorized},
		{"missing unit header", "treasurer", http.MethodGet, "finance/savings/accounts", "", nil, "", http.StatusBadRequest},
		{"forged unit header", "treasurer", http.MethodGet, "finance/savings/accounts", otherTestUnit, nil, "", http.StatusForbidden},
		{"console subject on unit route", "console", http.MethodGet, "finance/savings/accounts", testUnit, nil, "", http.StatusForbidden},
		{"read-only board cannot create account", "board", http.MethodPost, "finance/savings/accounts", testUnit, map[string]string{"Idempotency-Key": testIdempHeader}, `{"studentId":"` + testStudentID + `"}`, http.StatusForbidden},
		{"read-only board cannot freeze account", "board", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/freeze", testUnit, map[string]string{"If-Match": `"1"`}, `{"reason":"Kartu hilang dan diminta dibekukan sementara"}`, http.StatusForbidden},
		{"read-only board cannot issue card", "board", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/cards", testUnit, map[string]string{"Idempotency-Key": testIdempHeader}, "", http.StatusForbidden},
		{"read-only board cannot block card", "board", http.MethodPost, "finance/savings/cards/" + testCardID + "/block", testUnit, map[string]string{"If-Match": `"1"`}, `{"reason":"lost"}`, http.StatusForbidden},

		// listSavingsAccounts query validation
		{"invalid classGroupId query", "treasurer", http.MethodGet, "finance/savings/accounts?classGroupId=bad", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"invalid studentId query", "treasurer", http.MethodGet, "finance/savings/accounts?studentId=bad", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"invalid status query", "treasurer", http.MethodGet, "finance/savings/accounts?status=deleted", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"invalid cardCode chars", "treasurer", http.MethodPost, "finance/savings/cards/lookup", testUnit, nil, `{"cardCode":"invalid1890123456789012345"}`, http.StatusUnprocessableEntity},
		{"cardCode wrong length", "treasurer", http.MethodPost, "finance/savings/cards/lookup", testUnit, nil, `{"cardCode":"ABC"}`, http.StatusUnprocessableEntity},
		{"limit below min", "treasurer", http.MethodGet, "finance/savings/accounts?limit=0", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"limit above max", "treasurer", http.MethodGet, "finance/savings/accounts?limit=201", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"invalid cursor chars", "treasurer", http.MethodGet, "finance/savings/accounts?cursor=bad!cursor", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"valid card body", "treasurer", http.MethodPost, "finance/savings/cards/lookup", testUnit, nil, `{"cardCode":"` + testCardCode + `"}`, http.StatusNotImplemented},
		{"valid account filters", "treasurer", http.MethodGet, "finance/savings/accounts?classGroupId=" + testClassGroupID + "&studentId=" + testStudentID + "&status=active&limit=20&cursor=abc_123-XYZ", testUnit, nil, "", http.StatusNotImplemented},

		// createSavingsAccount validation
		{"create missing idempotency key", "treasurer", http.MethodPost, "finance/savings/accounts", testUnit, nil, `{"studentId":"` + testStudentID + `"}`, http.StatusUnprocessableEntity},
		{"create invalid idempotency key", "treasurer", http.MethodPost, "finance/savings/accounts", testUnit, map[string]string{"Idempotency-Key": "bad key!"}, `{"studentId":"` + testStudentID + `"}`, http.StatusUnprocessableEntity},
		{"create invalid studentId", "treasurer", http.MethodPost, "finance/savings/accounts", testUnit, map[string]string{"Idempotency-Key": testIdempHeader}, `{"studentId":"not-a-uuid"}`, http.StatusUnprocessableEntity},

		// freeze/unfreeze/close validation
		{"freeze missing If-Match", "treasurer", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/freeze", testUnit, nil, `{"reason":"Kartu hilang dan diminta dibekukan sementara"}`, http.StatusPreconditionRequired},
		{"freeze invalid If-Match", "treasurer", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/freeze", testUnit, map[string]string{"If-Match": `1`}, `{"reason":"Kartu hilang dan diminta dibekukan sementara"}`, http.StatusUnprocessableEntity},
		{"freeze reason too short", "treasurer", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/freeze", testUnit, map[string]string{"If-Match": `"1"`}, `{"reason":"pendek"}`, http.StatusUnprocessableEntity},
		{"unfreeze missing If-Match", "treasurer", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/unfreeze", testUnit, nil, "", http.StatusPreconditionRequired},
		{"close invalid accountId", "treasurer", http.MethodPost, "finance/savings/accounts/not-a-uuid/close", testUnit, map[string]string{"If-Match": `"1"`}, "", http.StatusUnprocessableEntity},

		// listSavingsMovements validation
		{"movements invalid from date", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/movements?from=bad-date", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"movements invalid to date", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/movements?to=2027-99-99", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"movements valid range", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/movements?from=2027-01-01&to=2027-01-31&limit=10&cursor=cur_1", testUnit, nil, "", http.StatusNotImplemented},

		// getSavingsPassbook validation
		{"passbook missing from", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/passbook?to=2027-12-31", testUnit, map[string]string{"Accept": "application/pdf"}, "", http.StatusUnprocessableEntity},
		{"passbook missing to", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/passbook?from=2027-01-01", testUnit, map[string]string{"Accept": "application/pdf"}, "", http.StatusUnprocessableEntity},
		{"passbook invalid accept", "treasurer", http.MethodGet, "finance/savings/accounts/" + testAccountID + "/passbook?from=2027-01-01&to=2027-12-31", testUnit, map[string]string{"Accept": "text/html"}, "", http.StatusUnprocessableEntity},

		// card validation
		{"issue card missing idempotency key", "treasurer", http.MethodPost, "finance/savings/accounts/" + testAccountID + "/cards", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"block card missing If-Match", "treasurer", http.MethodPost, "finance/savings/cards/" + testCardID + "/block", testUnit, nil, `{"reason":"lost"}`, http.StatusPreconditionRequired},
		{"block card invalid reason", "treasurer", http.MethodPost, "finance/savings/cards/" + testCardID + "/block", testUnit, map[string]string{"If-Match": `"1"`}, `{"reason":"stolen"}`, http.StatusUnprocessableEntity},
		{"card sheet missing classGroupId", "treasurer", http.MethodGet, "finance/savings/cards/sheet", testUnit, map[string]string{"Accept": "application/pdf"}, "", http.StatusUnprocessableEntity},
		{"card sheet invalid classGroupId", "treasurer", http.MethodGet, "finance/savings/cards/sheet?classGroupId=bad", testUnit, map[string]string{"Accept": "application/pdf"}, "", http.StatusUnprocessableEntity},
		{"card sheet invalid accept", "treasurer", http.MethodGet, "finance/savings/cards/sheet?classGroupId=" + testClassGroupID, testUnit, map[string]string{"Accept": "application/json"}, "", http.StatusUnprocessableEntity},

		// existing operations remain scoped and validated
		{"existing getSavingsAccount unauthenticated", "", http.MethodGet, "finance/savings/accounts/" + testAccountID, testUnit, nil, "", http.StatusUnauthorized},
		{"existing getSavingsAccount invalid id", "treasurer", http.MethodGet, "finance/savings/accounts/not-a-uuid", testUnit, nil, "", http.StatusUnprocessableEntity},
		{"existing createCollectiveDeposit board forbidden", "board", http.MethodPost, "finance/savings/deposits/collective", testUnit, map[string]string{"Idempotency-Key": testIdempHeader}, `{"lines":[{"accountId":"` + testAccountID + `","amount":10000}]}`, http.StatusForbidden},
		{"existing createCollectiveDeposit empty lines", "treasurer", http.MethodPost, "finance/savings/deposits/collective", testUnit, map[string]string{"Idempotency-Key": testIdempHeader}, `{"lines":[]}`, http.StatusUnprocessableEntity},
		{"existing createCollectiveDeposit missing key", "treasurer", http.MethodPost, "finance/savings/deposits/collective", testUnit, nil, `{"lines":[{"accountId":"` + testAccountID + `","amount":10000}]}`, http.StatusUnprocessableEntity},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := callFinanceReq(t, h, tc.subject, tc.method, tc.path, tc.unitID, tc.headers, tc.body)
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestSavingsMissingIfMatchProblem(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)

	w := callFinanceReq(t, h, "treasurer", http.MethodPost, "finance/savings/accounts/"+testAccountID+"/close", testUnit, nil, "")
	var problem app.ProblemDetails
	if w.Code != http.StatusPreconditionRequired || json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
		problem.Type != "https://cendekia.app/problems/precondition-required" {
		t.Fatalf("missing If-Match: got %d %s, want 428 precondition-required", w.Code, w.Body.String())
	}

}

func parseID(t *testing.T, s string) value.ID {
	t.Helper()
	id, err := value.ParseID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSavingsAccountContractAndEvents(t *testing.T) {
	t.Parallel()
	if finance.SavingsAccountOpened != "finance.savings_account_opened" {
		t.Fatalf("SavingsAccountOpened = %q", finance.SavingsAccountOpened)
	}
	if finance.SavingsAccountStatusChanged != "finance.savings_account_status_changed" {
		t.Fatalf("SavingsAccountStatusChanged = %q", finance.SavingsAccountStatusChanged)
	}

	openedDate, err := value.ParseDate("2027-01-11")
	if err != nil {
		t.Fatal(err)
	}
	openedRaw, err := json.Marshal(finance.SavingsAccountOpenedV1{
		SchemaVersion: 1,
		AccountID:     parseID(t, testAccountID),
		StudentID:     parseID(t, testStudentID),
		UnitID:        parseID(t, testUnit),
		OpenedOn:      openedDate,
	})
	if err != nil {
		t.Fatal(err)
	}
	var openedMap map[string]any
	if err := json.Unmarshal(openedRaw, &openedMap); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema_version", "account_id", "student_id", "unit_id", "opened_on"} {
		if _, ok := openedMap[k]; !ok {
			t.Fatalf("SavingsAccountOpenedV1 missing snake_case field %q: %s", k, string(openedRaw))
		}
	}

	statusRaw, err := json.Marshal(finance.SavingsAccountStatusChangedV1{
		SchemaVersion: 1,
		AccountID:     parseID(t, testAccountID),
		UnitID:        parseID(t, testUnit),
		From:          "active",
		To:            "frozen",
		ChangedBy:     parseID(t, testStudentID),
	})
	if err != nil {
		t.Fatal(err)
	}
	var statusMap map[string]any
	if err := json.Unmarshal(statusRaw, &statusMap); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema_version", "account_id", "unit_id", "from", "to", "changed_by"} {
		if _, ok := statusMap[k]; !ok {
			t.Fatalf("SavingsAccountStatusChangedV1 missing snake_case field %q: %s", k, string(statusRaw))
		}
	}
}
