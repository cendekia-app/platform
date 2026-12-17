package contracts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// TestPublicOperations checks the kernel Public flag: a public operation runs
// without a session and its document asks for none, while its neighbour in the
// same module still answers 401 to a caller who has not signed in.
func TestPublicOperations(t *testing.T) {
	t.Parallel()
	var doc *huma.OpenAPI
	probe := app.Routes{Module: "probe", Register: func(api huma.API) {
		doc = api.OpenAPI()
		huma.Get(api, "/invitations/{token}", func(context.Context, *struct {
			Token string `path:"token"`
		}) (*struct{}, error) {
			return &struct{}{}, nil
		}, func(o *huma.Operation) {
			o.OperationID = "inspectProbeInvitation"
			o.Metadata = map[string]any{"permission": "auth.me.read", app.Public: true}
		})
		huma.Get(api, "/me", noop, func(o *huma.Operation) {
			o.OperationID, o.Metadata = "getProbeMe", map[string]any{"permission": "auth.me.read"}
		})
	}}
	_, cat := allModules(t)
	h, err := handlerWith([]app.Routes{probe}, authz.Func(func(context.Context, string) error { return nil }), cat)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path, subject string
		want                int
	}{
		{"public without a session", "/api/v1/probe/invitations/abc", "", http.StatusNoContent},
		{"public with a session", "/api/v1/probe/invitations/abc", "guardian", http.StatusNoContent},
		{"private without a session", "/api/v1/probe/me", "", http.StatusUnauthorized},
		{"private with a session", "/api/v1/probe/me", "guardian", http.StatusNoContent},
	} {
		ctx := t.Context()
		if tc.subject != "" {
			ctx = tenancy.WithSubject(ctx, tc.subject)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, w.Code, tc.want)
		}
	}

	for path, item := range doc.Paths {
		if item.Get == nil {
			continue
		}
		secured := len(item.Get.Security) > 0
		public := item.Get.OperationID == "inspectProbeInvitation"
		if secured == public {
			t.Errorf("%s: secured %v, want %v", path, secured, !public)
		}
		// A raw registration documents the flag just as Handle does.
		if flagged, _ := item.Get.Extensions["x-public"].(bool); flagged != public {
			t.Errorf("%s: x-public %v, want %v", path, flagged, public)
		}
	}
	if len(doc.Paths) != 2 {
		t.Fatalf("document has %d paths, want 2", len(doc.Paths))
	}
}

// TestPublicOperationOnAUnitStopsTheServer checks that a tenant group refuses
// a public operation even when the module registers it with huma directly,
// so the mistake fails at startup instead of answering 401 later.
func TestPublicOperationOnAUnitStopsTheServer(t *testing.T) {
	t.Parallel()
	probe := app.Routes{Module: "probe", Tenant: true, Register: func(api huma.API) {
		huma.Get(api, "/invitations/{token}", func(context.Context, *struct {
			Token string `path:"token"`
		}) (*struct{}, error) {
			return &struct{}{}, nil
		}, func(o *huma.Operation) {
			o.OperationID = "inspectProbeUnitInvitation"
			o.Metadata = map[string]any{"permission": "auth.me.read", app.Public: true}
		})
	}}
	_, cat := allModules(t)
	defer func() {
		if recover() == nil {
			t.Fatal("a public operation on a unit group registered without a panic")
		}
	}()
	_, _ = handlerWith([]app.Routes{probe}, authz.Func(func(context.Context, string) error { return nil }), cat)
}
