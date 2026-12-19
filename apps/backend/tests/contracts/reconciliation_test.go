// Package contracts exercises real HTTP registrations without a database.
package contracts

import (
	"context"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

const (
	testUnit      = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"
	otherTestUnit = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"
)

type testMemberships struct{}

func (testMemberships) Resolve(_ context.Context, subject string, id value.ID) (tenancy.Scope, error) {
	if (subject != "treasurer" && subject != "board") || id.String() != testUnit {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	return tenancy.Scope{Subject: subject, Unit: id, Write: subject == "treasurer"}, nil
}

func allowFinance(ctx huma.Context, _ string) bool {
	subject, _ := tenancy.SubjectFrom(ctx.Context())
	switch ctx.Operation().Extensions["x-scope"] {
	case "console":
		return subject == "console"
	case "unit":
		scope, ok := tenancy.From(ctx.Context())
		return ok && scope.Unit.String() == testUnit && (subject == "treasurer" || subject == "board")
	}
	return false
}

func financeRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(
		fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() context.Context { return t.Context() }, func() value.Clock { return value.SystemClock{} }),
		finance.Module,
		fx.Populate(&routes),
	)
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	if grant != nil {
		for i, r := range routes.All {
			if r.Contracts != nil {
				orig := r.Contracts
				routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; orig(c) }
			}
		}
	}
	h, err := app.NewHandler(app.HandlerIn{
		Log:      slog.New(slog.DiscardHandler),
		Routes:   routes.All,
		Resolver: testMemberships{},
		Config:   config.Config{ReqTimeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func callFinance(t *testing.T, h http.Handler, subject, method, path, unitID string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := t.Context()
	if subject != "" {
		ctx = tenancy.WithSubject(ctx, subject)
	}
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/"+path, nil)
	if unitID != "" {
		req.Header.Set(tenancy.Header, unitID)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestReconciliationContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	closed := financeRouter(t, nil)

	cases := []struct {
		name       string
		subject    string
		method     string
		path       string
		unitID     string
		permission string
	}{
		{
			name:       "getLedgerReconciliation",
			subject:    "treasurer",
			method:     http.MethodGet,
			path:       "finance/ledger/reconciliation",
			unitID:     testUnit,
			permission: "finance.reconciliation.read",
		},
		{
			name:       "getLedgerReconciliation_board_readonly",
			subject:    "board",
			method:     http.MethodGet,
			path:       "finance/ledger/reconciliation",
			unitID:     testUnit,
			permission: "finance.reconciliation.read",
		},
		{
			name:       "listReconciliationRuns",
			subject:    "console",
			method:     http.MethodGet,
			path:       "finance/console/ledger/reconciliation-runs",
			permission: "finance.reconciliation_run.read",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if w := callFinance(t, closed, tc.subject, tc.method, tc.path, tc.unitID); w.Code != http.StatusForbidden {
				t.Fatalf("without authorizer: got %d, want 403: %s", w.Code, w.Body.String())
			}

			h := financeRouter(t, func(ctx huma.Context, p string) bool {
				return p == tc.permission && allowFinance(ctx, p)
			})
			w := callFinance(t, h, tc.subject, tc.method, tc.path, tc.unitID)
			var problem app.ProblemDetails
			if w.Code != http.StatusNotImplemented ||
				!strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
				json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
				problem.Status != http.StatusNotImplemented ||
				problem.Type != "https://cendekia.app/problems/not-implemented" ||
				problem.Title != "Fitur ini belum tersedia" {
				t.Fatalf("expected 501 RFC 9457 problem, got %d %v %s", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}

func TestReconciliationScopeAndQueryValidation(t *testing.T) {
	t.Parallel()
	h := financeRouter(t, allowFinance)

	for _, tc := range []struct {
		name    string
		subject string
		path    string
		unitID  string
		want    int
	}{
		{"unauthenticated unit route", "", "finance/ledger/reconciliation", testUnit, http.StatusUnauthorized},
		{"unauthenticated console route", "", "finance/console/ledger/reconciliation-runs", "", http.StatusUnauthorized},
		{"missing unit header", "treasurer", "finance/ledger/reconciliation", "", http.StatusBadRequest},
		{"forged unit header", "treasurer", "finance/ledger/reconciliation", otherTestUnit, http.StatusForbidden},
		{"school role on console route", "treasurer", "finance/console/ledger/reconciliation-runs", "", http.StatusForbidden},
		{"invalid unitId query", "console", "finance/console/ledger/reconciliation-runs?unitId=not-a-uuid", "", http.StatusUnprocessableEntity},
		{"invalid status query", "console", "finance/console/ledger/reconciliation-runs?status=unknown", "", http.StatusUnprocessableEntity},
		{"limit below min", "console", "finance/console/ledger/reconciliation-runs?limit=0", "", http.StatusUnprocessableEntity},
		{"limit above max", "console", "finance/console/ledger/reconciliation-runs?limit=201", "", http.StatusUnprocessableEntity},
		{"invalid cursor chars", "console", "finance/console/ledger/reconciliation-runs?cursor=bad!cursor", "", http.StatusUnprocessableEntity},
		{"valid filters", "console", "finance/console/ledger/reconciliation-runs?unitId=" + testUnit + "&status=difference&limit=20&cursor=abc_123-XYZ", "", http.StatusNotImplemented},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if w := callFinance(t, h, tc.subject, http.MethodGet, tc.path, tc.unitID); w.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func (testMemberships) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}
