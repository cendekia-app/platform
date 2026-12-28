package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type unitAccess map[value.ID]error

func (g unitAccess) Check(ctx context.Context, _ string, _ bool) error {
	scope, _ := tenancy.From(ctx)
	return g[scope.Unit]
}

func TestEntitlementScope(t *testing.T) {
	keys := EntitlementKeys([]Manifest{{Name: "people", Kind: Foundation}, {Name: "audit", Kind: Platform}, {Name: "finance", Kind: Daily}, {Name: "exam", Kind: Pack}})
	if len(keys) != 3 || keys["people"] != "core" || keys["finance"] != "finance" || keys["exam"] != "exam" {
		t.Fatal(keys)
	}
	u, v := value.NewID(), value.NewID()
	ids := []value.ID{u, v}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Units: ids})
	scope, err := filterUnits(ctx, unitAccess{u: ErrModuleNotActive}, "finance")
	if err != nil || !slices.Equal(scope.Units, []value.ID{v}) || ids[0] != u {
		t.Fatalf("filtered scope: %v %v", scope, err)
	}
	if _, err := filterUnits(ctx, unitAccess{v: errors.New("offline")}, "finance"); err == nil {
		t.Fatal("lookup failure ignored")
	}
}

type emptyDirectory struct{}

func (emptyDirectory) Bindings(context.Context) (map[value.ID]value.ID, error) { return nil, nil }
func TestProductionRequiresGuard(t *testing.T) {
	_, err := NewHandler(HandlerIn{Config: config.Config{Env: config.Production, ClerkSecretKey: "test"}, Directory: emptyDirectory{}})
	if err == nil || !strings.Contains(err.Error(), "entitlement guard") {
		t.Fatalf("production without guard: %v", err)
	}
}

func TestHostedGuardRequired(t *testing.T) {
	for _, env := range []string{config.Development, config.Staging} {
		_, err := NewHandler(HandlerIn{Config: config.Config{Env: env, ClerkSecretKey: "configured"}, Directory: emptyDirectory{}, Log: slog.New(slog.DiscardHandler)})
		if err == nil || !strings.Contains(err.Error(), "entitlement guard") {
			t.Errorf("missing guard in %s: %v", env, err)
		}
	}
}

func TestEntitlementRejectsUnscopedOperation(t *testing.T) {
	defer func() {
		if msg, ok := recover().(string); !ok || !strings.Contains(msg, "explicit scope") {
			t.Error("mounted unscoped operation")
		}
	}()
	_, err := NewHandler(HandlerIn{Config: config.Config{Env: config.Local}, Log: slog.New(slog.DiscardHandler), Guard: unitAccess{}, Manifests: []Manifest{{Name: "finance", Kind: Daily}}, Routes: []Routes{{Module: "finance", Register: func(api huma.API) {
		huma.Get(api, "/unchecked", func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	}}}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEntitlementFailureLog(t *testing.T) {
	var buf bytes.Buffer
	_, api := humatest.New(t)
	in := HandlerIn{Log: slog.New(slog.NewJSONHandler(&buf, nil)), Guard: unitAccess{value.ID{}: errors.New("synthetic diagnostic")}, Manifests: []Manifest{{Name: "finance", Kind: Daily}}}
	grp := huma.NewGroup(api)
	servingMiddleware(in, api).entitle(grp, "finance", true)
	huma.Get(grp, "/guard", func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	if r := api.Get("/guard"); r.Code != http.StatusServiceUnavailable || !strings.Contains(buf.String(), "error_type") || strings.Contains(buf.String(), "synthetic diagnostic") {
		t.Errorf("unsafe or missing failure log, status %d", r.Code)
	}
}

func TestBodyReadRequiresExplicitUnitRead(t *testing.T) {
	for _, tc := range []struct {
		method, scope, permission string
		marked, write             bool
	}{
		{http.MethodPost, "unit", "finance.account.read", true, false},
		{http.MethodPost, "unit", "finance.account.read", false, true},
		{http.MethodPost, "unit", "finance.account.create", true, true},
		{http.MethodPost, "foundation", "finance.account.read", true, true},
		{http.MethodDelete, "unit", "finance.account.read", true, true},
	} {
		op := &huma.Operation{Metadata: map[string]any{BodyRead: tc.marked, "permission": tc.permission}, Extensions: map[string]any{"x-scope": tc.scope}}
		if writesData(tc.method, op) != tc.write {
			t.Errorf("unexpected write classification for %+v", tc)
		}
	}
}

type lapsedCore struct{}

func (lapsedCore) Check(_ context.Context, key string, write bool) error {
	if key != "core" {
		return errors.New("unexpected entitlement")
	}
	if write {
		return ErrModuleReadOnly
	}
	return nil
}

func TestImporterReadOnlyCore(t *testing.T) {
	for _, tc := range []struct {
		id, permission, method string
		status                 int
	}{
		{"createImport", "importer.import.create", "POST", 403}, {"commitImport", "importer.import.commit", "POST", 403},
		{"downloadImportTemplate", "importer.template.read", "GET", 204}, {"getImportErrorReport", "importer.import.read", "GET", 204},
		{"createExport", "importer.export.create", "POST", 204}, {"createExport", "importer.import.create", "POST", 403},
	} {
		_, api := humatest.New(t)
		group := huma.NewGroup(api)
		group.UseMiddleware(entitled(api, lapsedCore{}, "core", true, slog.New(slog.DiscardHandler)))
		huma.Register(group, huma.Operation{OperationID: tc.id, Path: "/check", Method: tc.method, DefaultStatus: 204, Metadata: map[string]any{"permission": tc.permission}}, func(context.Context, *struct{}) (*struct{}, error) { return &struct{}{}, nil })
		r := api.Do(tc.method, "/check")
		if r.Code != tc.status || (tc.status == 403 && !strings.Contains(r.Body.String(), "module-read-only")) {
			t.Errorf("%s %d", tc.id, r.Code)
		}
	}
}
