package app

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// Contracts shares the module prefix and document across both route groups.
// Allow is absent on the running server. Contract tests supply a scoped fake.
type Contracts struct {
	Global, Unit huma.API
	Allow        func(huma.Context, string) bool
}

// Stub documents the final success type but never reads or writes data.
func Stub[I, O any](c Contracts, scope, permission string, op huma.Operation) {
	api := c.Global
	if scope == "unit" {
		api = c.Unit
	}
	if len(op.Tags) == 0 {
		tag, _, _ := strings.Cut(permission, ".")
		op.Tags = []string{tag}
	}
	op.Metadata = map[string]any{"permission": permission}
	op.Extensions = map[string]any{"x-permission": permission, "x-scope": scope}
	op.Errors = append(op.Errors, 400, 401, 403, 404, 422, 429, 501, 503)
	DocumentVersionConflict(api, &op)
	op.Middlewares = huma.Middlewares{func(ctx huma.Context, next func(huma.Context)) {
		if _, ok := tenancy.SubjectFrom(ctx.Context()); !ok {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
			return
		}
		if c.Allow == nil || !c.Allow(ctx, permission) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Anda tidak punya akses")
			return
		}
		next(ctx)
	}}
	huma.Register(api, op, func(context.Context, *I) (*O, error) {
		return nil, &ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: http.StatusNotImplemented}
	})
}
