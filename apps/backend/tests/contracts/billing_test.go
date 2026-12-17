package contracts

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

// billingRouter serves only the billing module, with grant as its authorizer (nil: none).
func billingRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, billing.Module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// billingProblem decodes w as a problem with the given status, carrying its
// media type and every field the problem schema requires.
func billingProblem(w *httptest.ResponseRecorder, status int) (app.ProblemDetails, bool) {
	var p app.ProblemDetails
	ok := w.Code == status && strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") &&
		problemConforms(w.Body.Bytes()) && json.Unmarshal(w.Body.Bytes(), &p) == nil &&
		p.Status == status && p.Type != "" && p.Title != ""
	return p, ok
}

// problemRegistry holds the ProblemDetails schema the OpenAPI documents are
// generated from, so a response is checked against its declared constraints
// (required fields, lengths, patterns), not only against Go types.
var problemRegistry, problemSchema = func() (huma.Registry, *huma.Schema) {
	r := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	return r, r.Schema(reflect.TypeFor[app.ProblemDetails](), true, "")
}()

// problemConforms reports whether body is valid against the ProblemDetails schema.
func problemConforms(body []byte) bool {
	var v any
	if json.Unmarshal(body, &v) != nil {
		return false
	}
	res := &huma.ValidateResult{}
	huma.Validate(problemRegistry, problemSchema, huma.NewPathBuffer(make([]byte, 0, 64), 0), huma.ModeReadFromServer, v, res)
	return len(res.Errors) == 0
}

// billingStub reports whether w is the contract stub's 501 problem.
func billingStub(w *httptest.ResponseRecorder) bool {
	p, ok := billingProblem(w, http.StatusNotImplemented)
	return ok && p.Type == "https://cendekia.app/problems/not-implemented" && p.Title == "Fitur ini belum tersedia"
}

func TestBillingContracts(t *testing.T) {
	const (
		transfer = `{"receivedAmount":100000,"bankReference":"TRF 2027/01/15-001","receivedOn":"2027-01-15"}`
		plan     = `{"code":"tahunan_2027","name":"Paket Tahunan","term":"one_year","ratePerStudentMonth":5000,` +
			`"termMultiplierBp":9000,"unitFloorMonth":250000,"onboardingFee":0}`
		reason = `{"reason":"Transfer tidak ditemukan di rekening"}`
	)
	closed := billingRouter(t, nil)
	for _, tc := range []struct{ subject, method, path, permission, body string }{
		{"operator", "GET", "billing/plans/lookup?code=tahunan_2027", "billing.plan.read", ""},
		{"operator", "GET", "billing/plans/" + unit, "billing.plan.read", ""},
		{"operator", "GET", "billing/credits/balance", "billing.credit.read", ""},
		{"operator", "GET", "billing/credits/entries?feature=whatsapp&kind=consume&from=2027-01-01&to=2027-01-31", "billing.credit.read", ""},
		{"operator", "GET", "billing/credits/usage?month=2027-01", "billing.credit.read", ""},
		{"operator", "GET", "billing/credits/usage?month=2027-12", "billing.credit.read", ""},
		{"operator", "GET", "billing/credits/tariffs", "billing.credit.read", ""},
		{"operator", "GET", "billing/credits/top-up-requests?status=pending", "billing.credit.read", ""},
		{"operator", "POST", "billing/credits/top-up-requests", "billing.topup.create", `{"amount":100000}`},
		{"operator", "POST", "billing/credits/top-up-requests/" + unit + "/cancel", "billing.topup.create", ""},
		{"console", "GET", "billing/console/plans", "billing.plan.read", ""},
		{"console", "POST", "billing/console/plans", "billing.plan.create", plan},
		{"console", "PATCH", "billing/console/plans/" + unit, "billing.plan.update", `{"active":false}`},
		{"console", "GET", "billing/console/tariffs?feature=sms", "billing.tariff.read", ""},
		{"console", "POST", "billing/console/tariffs", "billing.tariff.create", `{"feature":"sms","unitLabel":"segment","unitPrice":350,"effectiveFrom":"2027-02-01"}`},
		{"console", "GET", "billing/console/top-up-requests?foundationId=" + foundation, "billing.topup.verify", ""},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/verify", "billing.topup.verify", transfer},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/reject", "billing.topup.verify", reason},
		{"console", "POST", "billing/console/foundations/" + foundation + "/top-ups", "billing.topup.verify", transfer},
		{"console", "POST", "billing/console/foundations/" + foundation + "/adjustments", "billing.credit.adjust", `{"amount":-5000,"reason":"Koreksi salah catat"}`},
		{"console", "GET", "billing/console/foundations/" + foundation + "/credits", "billing.credit.adjust", ""},
		{"console", "GET", "billing/console/foundations/" + foundation + "/credits/entries?kind=topup", "billing.credit.adjust", ""},
		{"console", "PATCH", "billing/console/foundations/" + foundation + "/credits", "billing.credit.adjust", `{"lowBalanceAlert":50000}`},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var u string
			if tc.subject == "operator" {
				u = unit
			}
			if w := call(t, closed, tc.subject, tc.method, tc.path, tc.body, u, ""); !billingForbidden(w) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := billingRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, u, ""); !billingStub(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
}

func TestBillingScopesAndValidation(t *testing.T) {
	h := billingRouter(t, allow)
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "billing/credits/balance", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "billing/credits/balance", "", "", http.StatusBadRequest},
		{"operator", "GET", "billing/credits/balance", "", foundation, http.StatusForbidden},
		{"board", "POST", "billing/credits/top-up-requests", `{"amount":100000}`, unit, http.StatusForbidden},
		{"operator", "GET", "billing/console/plans", "", "", http.StatusForbidden},
		{"operator", "GET", "billing/plans/lookup", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/plans/lookup?code=Tahunan", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/credits/usage", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/credits/usage?month=2027-13", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/credits/usage?month=2027-00", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/credits/entries?limit=201", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "billing/credits/entries?feature=email", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "billing/credits/top-up-requests", `{"amount":9999}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "billing/credits/top-up-requests", `{"amount":50000001}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "billing/credits/top-up-requests", `{"amount":100000,"unitId":"x"}`, unit, http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/plans", `{"code":"x"}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "billing/console/plans/" + unit, `{}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/tariffs", `{"feature":"sms","unitLabel":"segment","unitPrice":0,"effectiveFrom":"2027-02-01"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/verify", `{"receivedAmount":1,"bankReference":"a;b","receivedOn":"2027-01-15"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/verify", `{"receivedAmount":1,"bankReference":"ABC123 ","receivedOn":"2027-01-15"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/verify", `{"receivedAmount":1,"bankReference":"ABC  123","receivedOn":"2027-01-15"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/top-up-requests/" + unit + "/reject", `{"reason":"pendek"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/foundations/" + foundation + "/adjustments", `{"amount":0,"reason":"Koreksi salah catat"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/foundations/" + foundation + "/adjustments", `{"amount":1000000001,"reason":"Koreksi salah catat"}`, "", http.StatusUnprocessableEntity},
		{"console", "POST", "billing/console/foundations/" + foundation + "/adjustments", `{"amount":5000,"reason":"singkat"}`, "", http.StatusUnprocessableEntity},
		{"console", "PATCH", "billing/console/foundations/" + foundation + "/credits", `{"lowBalanceAlert":-1}`, "", http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !billingIs(w, tc.status) {
			t.Errorf("%s %s %s: %d want %d: %s", tc.method, tc.path, tc.body, w.Code, tc.status, w.Body)
		}
	}
}

func billingForbidden(w *httptest.ResponseRecorder) bool { return billingIs(w, http.StatusForbidden) }

func billingIs(w *httptest.ResponseRecorder, status int) bool {
	_, ok := billingProblem(w, status)
	return ok
}

// Writes against a version need If-Match (428 without it); creates need an Idempotency-Key.
func TestBillingRequiredHeaders(t *testing.T) {
	h := billingRouter(t, allow)
	for _, tc := range []struct {
		method, path, body, ifMatch string
		status                      int
	}{
		{"PATCH", "billing/console/plans/" + unit, `{"active":false}`, "", http.StatusPreconditionRequired},
		{"PATCH", "billing/console/foundations/" + foundation + "/credits", `{"lowBalanceAlert":1}`, "", http.StatusPreconditionRequired},
		{"PATCH", "billing/console/plans/" + unit, `{"active":false}`, `"0"`, http.StatusUnprocessableEntity},
		{"POST", "billing/console/tariffs", `{"feature":"ai","unitLabel":"1k_tokens","unitPrice":20,"effectiveFrom":"2027-02-01"}`, "", http.StatusUnprocessableEntity},
		{"POST", "billing/console/foundations/" + foundation + "/top-ups", `{"receivedAmount":1,"bankReference":"TRF-1","receivedOn":"2027-01-15"}`, "", http.StatusUnprocessableEntity},
	} {
		if w := raw(t, h, "console", tc.method, tc.path, tc.body, "", tc.ifMatch); !billingIs(w, tc.status) {
			t.Errorf("%s %s: %d want %d: %s", tc.method, tc.path, w.Code, tc.status, w.Body)
		}
	}
}

// A problem missing a required field fails the schema check that every
// assertion above applies.
func TestBillingProblemSchema(t *testing.T) {
	valid := `{"type":"https://cendekia.app/problems/not-implemented","title":"Fitur ini belum tersedia","status":501}`
	if !problemConforms([]byte(valid)) {
		t.Fatal("a complete problem should conform")
	}
	for _, body := range []string{
		`{"type":"about:blank","title":"x","status":501,"errors":[{}]}`,
		`{"type":"about:blank","status":501}`,
		`{"type":"about:blank","title":"x","status":200}`,
	} {
		if problemConforms([]byte(body)) {
			t.Errorf("%s should not conform", body)
		}
	}
}
