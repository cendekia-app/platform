package contracts

import (
	"context"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

// auditRouter serves only the audit module, with grant as its authorizer (nil: none).
func auditRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, fx.Supply(config.Config{AuditViewerEnabled: true, DatabaseURL: "postgres://127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() context.Context { return t.Context() }, fx.Annotate(event.NewLocalBus, fx.As(new(event.Bus)))), audit.Module, fx.Populate(&routes))
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// problemSchemas holds the ProblemDetails schema that every module's
// openapi.yaml publishes, generated from the same type.
var problemSchemas = huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)

var problemSchema = problemSchemas.Schema(reflect.TypeFor[app.ProblemDetails](), false, "")

func problemConforms(body []byte) bool {
	var value any
	if json.Unmarshal(body, &value) != nil {
		return false
	}
	res := huma.ValidateResult{}
	huma.Validate(problemSchemas, problemSchema, huma.NewPathBuffer(make([]byte, 0, 64), 0), huma.ModeReadFromServer, value, &res)
	return len(res.Errors) == 0
}

// problemOf decodes w as a problem response with the given status and reports
// whether it carries the media type and matches the published problem schema,
// field limits included.
func problemOf(w *httptest.ResponseRecorder, status int) (app.ProblemDetails, bool) {
	var p app.ProblemDetails
	if w.Code != status || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
		!problemConforms(w.Body.Bytes()) || json.Unmarshal(w.Body.Bytes(), &p) != nil {
		return p, false
	}
	return p, p.Status == status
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
			w := call(t, h, tc.subject, tc.method, tc.path, tc.body, u, "")
			if tc.permission == "audit.sensitive_read.read" || tc.permission == "audit.entry.read" || tc.permission == "audit.entry.export" {
				if p, ok := problemOf(w, 503); !ok || p.Type != "https://cendekia.app/problems/audit-unavailable" {
					t.Fatalf("expected unavailable problem, got %d %s", w.Code, w.Body)
				}
				return
			}
			if !notImplemented(w) {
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

// TestProblemOfChecksSchema keeps the helper strict: a problem that breaks the
// published schema fails every contract test that uses it.
func TestProblemOfChecksSchema(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want bool
	}{
		"valid":         {`{"type":"about:blank","title":"Data tidak ditemukan","status":404}`, true},
		"long detail":   {`{"type":"about:blank","title":"x","status":404,"detail":"` + strings.Repeat("a", 2001) + `"}`, false},
		"unknown field": {`{"type":"about:blank","title":"x","status":404,"extra":1}`, false},
		"no title":      {`{"type":"about:blank","status":404}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.WriteString(tc.body)
			if _, ok := problemOf(w, http.StatusNotFound); ok != tc.want {
				t.Fatalf("problemOf = %v, want %v", ok, tc.want)
			}
		})
	}
}
