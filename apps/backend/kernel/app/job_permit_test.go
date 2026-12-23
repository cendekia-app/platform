package app

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

func TestJobPermissionFallback(t *testing.T) {
	az := authz.Func(func(_ context.Context, p string) error {
		if p == "importer.export.read" {
			return nil
		}
		return authz.ErrForbidden
	})
	for op, want := range map[string]int{"getImporterJob": 204, "getImport": 403} {
		_, api := humatest.New(t)
		api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
			next(huma.WithContext(c, tenancy.WithSubject(c.Context(), "synthetic")))
		}, permit(az, grants{}, slog.New(slog.DiscardHandler), false)(api))
		huma.Register(api, huma.Operation{OperationID: op, Method: http.MethodGet, Path: "/jobs", Metadata: map[string]any{"permission": "importer.import.read"}}, func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
		if got := api.Get("/jobs").Code; got != want {
			t.Error(op, got)
		}
	}
}
