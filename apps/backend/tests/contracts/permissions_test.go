package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// allModules builds every module's routes and access's catalogue, without a
// database.
func allModules(t *testing.T) ([]app.Routes, authz.Catalogue) {
	t.Helper()
	var routes app.RoutesIn
	var cat authz.Catalogue
	a := fx.New(fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() value.Clock { return value.SystemClock{} }, func() context.Context { return t.Context() }),
		modules.All, fx.Populate(&routes, &cat))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	return routes.All, cat
}

// TestEveryOperationDeclaresAPermission starts the API with every module and
// access's catalogue (spec 0005 FR-002): it refuses to start if any operation
// declares no permission, an unknown one, or a console one outside /console.
func TestEveryOperationDeclaresAPermission(t *testing.T) {
	t.Parallel()
	routes, cat := allModules(t)
	if _, err := handlerWith(routes, authz.Func(func(context.Context, string) error { return nil }), cat); err != nil {
		t.Fatal(err)
	}
}

// TestContractsStateWhoMayCall reads the documents callers get: each operation tells its permission and its scope there too.
func TestContractsStateWhoMayCall(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../modules/*/openapi.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no documents: %v", err)
	}
	for _, file := range files {
		doc, err := os.ReadFile(file) //nolint:gosec // the generated documents of this repository
		if err != nil {
			t.Fatal(err)
		}
		operations := strings.Count(string(doc), "\n      operationId: ")
		for _, key := range []string{"x-permission", "x-scope"} {
			if n := strings.Count(string(doc), "\n      "+key+": "); n != operations {
				t.Errorf("%s: %d of %d operations state %s", file, n, operations, key)
			}
		}
	}
}

// TestStartUpRefusesUndeclaredPermissions is AC-002's second half: an
// operation with an unknown permission or none stops the server, and the
// error names each operation.
func TestStartUpRefusesUndeclaredPermissions(t *testing.T) {
	t.Parallel()
	_, cat := allModules(t)
	bad := app.Routes{Module: "probe", Tenant: true, Register: func(api huma.API) {
		huma.Get(api, "/nothing", noop, func(o *huma.Operation) {
			o.OperationID, o.Metadata = "createNothing", map[string]any{"permission": "finance.nothing.create"}
		})
		huma.Get(api, "/undeclared", noop, func(o *huma.Operation) { o.OperationID = "getUndeclared" })
		huma.Get(api, "/runs", noop, func(o *huma.Operation) {
			o.OperationID, o.Metadata = "listRunsOutsideConsole", map[string]any{"permission": "finance.reconciliation_run.read"}
		})
	}}
	_, err := handlerWith([]app.Routes{bad}, authz.Func(func(context.Context, string) error { return nil }), cat)
	if err == nil {
		t.Fatal("the server started with undeclared permissions")
	}
	for _, op := range []string{"createNothing", "getUndeclared", "listRunsOutsideConsole"} {
		if !strings.Contains(err.Error(), op) {
			t.Errorf("error does not name %s: %v", op, err)
		}
	}
}

// TestPermitRunsBeforeHandler proves the kernel refuses a request before the
// handler runs when the caller lacks the operation's permission (FR-003,
// AC-001), answers an undecidable request 503 and passes the scope and the
// declared permission to the authorizer.
func TestPermitRunsBeforeHandler(t *testing.T) {
	t.Parallel()
	ran := 0
	probe := app.Routes{Module: "probe", Tenant: true, Register: func(api huma.API) {
		huma.Get(api, "/deposits", func(context.Context, *struct{}) (*struct{}, error) {
			ran++
			return &struct{}{}, nil
		}, func(o *huma.Operation) {
			o.OperationID, o.Metadata = "listProbeDeposits", map[string]any{"permission": "finance.deposit.read"}
		})
	}}
	_, cat := allModules(t)
	for _, tc := range []struct {
		name    string
		decide  error
		subject string
		want    int
		runs    bool
	}{
		{"held", nil, "treasurer", http.StatusNoContent, true},
		{"not held", authz.ErrForbidden, "treasurer", http.StatusForbidden, false},
		{"undecidable", errors.New("db down"), "treasurer", http.StatusServiceUnavailable, false},
		{"not signed in", nil, "", http.StatusUnauthorized, false},
	} {
		ran = 0
		var asked string
		var scoped bool
		h, err := handlerWith([]app.Routes{probe}, authz.Func(func(ctx context.Context, p string) error {
			asked = p
			s, ok := tenancy.From(ctx)
			scoped = ok && s.Unit.String() == testUnit
			return tc.decide
		}), cat)
		if err != nil {
			t.Fatal(err)
		}
		ctx := t.Context()
		if tc.subject != "" {
			ctx = tenancy.WithSubject(ctx, tc.subject)
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/probe/deposits", nil)
		req.Header.Set(tenancy.Header, testUnit)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want || (ran == 1) != tc.runs {
			t.Errorf("%s: got %d (handler ran %d times), want %d", tc.name, w.Code, ran, tc.want)
		}
		if tc.subject != "" && (asked != "finance.deposit.read" || !scoped) {
			t.Errorf("%s: authorizer asked %q, scoped %v", tc.name, asked, scoped)
		}
	}
}

// TestListRoles is AC-019: the roles come from the catalogue in display order,
// with the second factor required of treasurer, operator and console staff.
func TestListRoles(t *testing.T) {
	t.Parallel()
	h := accessRouter(t, allowAccess)
	w := accessCall{method: http.MethodGet, path: "roles"}.do(t, h, "treasurer")
	var page struct {
		Items []struct {
			Key         string   `json:"key"`
			MFARequired bool     `json:"mfaRequired"`
			ReadOnly    bool     `json:"readOnly"`
			GrantableBy []string `json:"grantableBy"`
			Permissions []struct{ Key, Relation string }
		} `json:"items"`
		NextCursor *string `json:"nextCursor"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &page) != nil {
		t.Fatalf("got %d: %s", w.Code, w.Body.String())
	}
	keys := make([]string, 0, len(page.Items))
	var mfa []string
	for _, r := range page.Items {
		keys = append(keys, r.Key)
		if r.MFARequired {
			mfa = append(mfa, r.Key)
		}
	}
	want := []string{"operator", "principal", "treasurer", "teller", "homeroom_teacher", "teacher", "foundation_board", "guardian", "console_staff"}
	if !slices.Equal(keys, want) || page.NextCursor != nil {
		t.Fatalf("roles %v (next %v), want %v", keys, page.NextCursor, want)
	}
	if !slices.Equal(mfa, []string{"operator", "treasurer", "console_staff"}) {
		t.Fatalf("second factor required of %v", mfa)
	}
	board := page.Items[slices.Index(keys, "foundation_board")]
	if !board.ReadOnly || len(board.GrantableBy) != 0 || len(board.Permissions) == 0 {
		t.Fatalf("foundation board: %+v", board)
	}
	for _, p := range board.Permissions {
		if !strings.HasSuffix(p.Key, ".read") && !strings.HasSuffix(p.Key, ".list") {
			t.Fatalf("the foundation board holds a write: %s", p.Key)
		}
	}

	w = accessCall{method: http.MethodGet, path: "roles?limit=3"}.do(t, h, "treasurer")
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || len(page.Items) != 3 || page.NextCursor == nil || *page.NextCursor != "teller" {
		t.Fatalf("first page of 3: %d %s", w.Code, w.Body.String())
	}
	w = accessCall{method: http.MethodGet, path: "roles?limit=3&cursor=" + *page.NextCursor}.do(t, h, "treasurer")
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || len(page.Items) != 3 || page.Items[0].Key != "teller" {
		t.Fatalf("second page: %d %s", w.Code, w.Body.String())
	}
	if w := (accessCall{method: http.MethodGet, path: "roles?cursor=nobody"}).do(t, h, "treasurer"); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown cursor: got %d, want 400", w.Code)
	}
}

func noop(context.Context, *struct{}) (*struct{}, error) { return &struct{}{}, nil }

func handlerWith(routes []app.Routes, az authz.Authorizer, cat authz.Catalogue) (http.Handler, error) {
	return app.NewHandler(app.HandlerIn{
		Log:        slog.New(slog.DiscardHandler),
		Routes:     routes,
		Resolver:   testMemberships{},
		Authorizer: az,
		Catalogue:  cat,
		Config:     config.Config{Env: config.Local, ReqTimeout: 5 * time.Second},
	})
}
