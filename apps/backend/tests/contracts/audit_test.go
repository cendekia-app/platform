package contracts

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

// auditRouter serves only the audit module, with grant as its authorizer (nil: none).
func auditRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, audit.Module, fx.Populate(&routes))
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

// problemOf decodes w as a problem response with the given status and reports
// whether it carries the media type and every field the problem schema requires.
func problemOf(w *httptest.ResponseRecorder, status int) (app.ProblemDetails, bool) {
	var p app.ProblemDetails
	ok := w.Code == status && strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") &&
		json.Unmarshal(w.Body.Bytes(), &p) == nil && p.Status == status && p.Type != "" && p.Title != ""
	return p, ok
}

func isProblem(w *httptest.ResponseRecorder, status int) bool {
	_, ok := problemOf(w, status)
	return ok
}

// notImplemented reports whether w is the contract stub's 501 problem.
func notImplemented(w *httptest.ResponseRecorder) bool {
	p, ok := problemOf(w, http.StatusNotImplemented)
	return ok && p.Type == "https://cendekia.app/problems/not-implemented" && p.Title == "Fitur ini belum tersedia"
}

func TestAuditContracts(t *testing.T) {
	closed := auditRouter(t, nil)
	for _, tc := range []struct{ subject, method, path, permission, body string }{
		{"operator", "GET", "audit/entries?from=2027-01-01&to=2027-01-31&action=finance.deposit.create", "audit.entry.read", ""},
		{"operator", "GET", "audit/entries/" + unit, "audit.entry.read", ""},
		{"operator", "GET", "audit/reads?targetId=" + unit, "audit.sensitive_read.read", ""},
		{"operator", "POST", "audit/exports", "audit.entry.export", `{"from":"2027-01-01","to":"2027-01-31"}`},
		{"operator", "GET", "audit/exports/" + unit, "audit.entry.export", ""},
		{"operator", "GET", "audit/chain-status", "audit.entry.read", ""},
		{"console", "GET", "audit/console/entries?unitId=" + unit, "audit.platform_entry.read", ""},
		{"console", "GET", "audit/console/chain-breaks?resolved=false", "audit.platform_entry.read", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var u string
			if tc.subject == "operator" {
				u = unit
			}
			if w := call(t, closed, tc.subject, tc.method, tc.path, tc.body, u, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := auditRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, u, ""); !notImplemented(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
}

func TestAuditScopesAndValidation(t *testing.T) {
	h := auditRouter(t, allow)
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "audit/entries", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "audit/entries", "", "", http.StatusBadRequest},
		{"operator", "GET", "audit/entries", "", foundation, http.StatusForbidden},
		{"board", "POST", "audit/exports", `{"from":"2027-01-01","to":"2027-01-31"}`, unit, http.StatusForbidden},
		{"operator", "GET", "audit/console/entries", "", "", http.StatusForbidden},
		{"operator", "GET", "audit/entries?limit=201", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "audit/entries?from=2027-13-01", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "audit/entries?action=Finance.Deposit", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "audit/entries?targetId=nope", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "audit/exports", `{"from":"2027-01-01"}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "audit/exports", `{"from":"2027-01-01","to":"2027-01-31","extra":1}`, unit, http.StatusUnprocessableEntity},
		{"console", "GET", "audit/console/chain-breaks?resolved=maybe", "", "", http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s: %d want %d: %s", tc.method, tc.path, w.Code, tc.status, w.Body)
		}
	}
}
