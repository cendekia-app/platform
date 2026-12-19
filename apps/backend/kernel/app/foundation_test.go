package app

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

func TestFoundationRoutes(t *testing.T) {
	t.Parallel()
	op := huma.Operation{Method: http.MethodGet}
	documentFoundation(&op)
	documentFoundation(&op)
	if op.Extensions["x-scope"] != "foundation" || len(op.Parameters) != 1 || !op.Parameters[0].Required || op.Parameters[0].Name != tenancy.FoundationHeader {
		t.Fatalf("expected a single required foundation header: %+v", op.Parameters)
	}
	if err := registerGroup(nil, Routes{Tenant: true, Foundation: true}); err == nil {
		t.Fatal("accepted two scopes")
	}
	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("registered a foundation %s", method)
				}
			}()
			documentFoundation(&huma.Operation{Method: method})
		})
	}
}
