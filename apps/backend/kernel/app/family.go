package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// documentChild adds the child header to an operation's document, once.
func documentChild(o *huma.Operation) {
	if slices.ContainsFunc(o.Parameters, func(p *huma.Param) bool { return p.In == "header" && p.Name == tenancy.ChildHeader }) {
		return
	}
	o.Parameters = append(o.Parameters, &huma.Param{
		Name: tenancy.ChildHeader, In: "header", Required: true,
		Description: "The child the request is about, from listMyChildren.",
		Schema:      &huma.Schema{Type: "string", Format: "uuid", MaxLength: new(36)},
		Example:     "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69",
	})
}

// child resolves the request of a guardian or a student to one child, asking on every request (spec 0036 FR-006). Every refusal is the
// same 404, so a child's ID tells nobody whether the child exists.
func child(r tenancy.FamilyResolver, log *slog.Logger) groupMiddleware {
	return func(api huma.API) func(huma.Context, func(huma.Context)) {
		return func(ctx huma.Context, next func(huma.Context)) {
			subject, ok := tenancy.SubjectFrom(ctx.Context())
			if !ok {
				_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan masuk terlebih dahulu")
				return
			}
			id, err := value.ParseID(ctx.Header(tenancy.ChildHeader))
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "Anak belum dipilih")
				return
			}
			if r == nil {
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
				return
			}
			s, err := r.ResolveChild(tenancy.WithFresh(ctx.Context()), subject, id)
			switch {
			case err != nil && !errors.Is(err, tenancy.ErrForbidden):
				log.ErrorContext(ctx.Context(), "resolve family scope", "error_type", fmt.Sprintf("%T", err))
				_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
			case err != nil || s.Child != id || s.Subject != subject || s.Unit == (value.ID{}) || s.Foundation == (value.ID{}) || (s.Guardian == (value.ID{})) != s.Self || len(s.Units) > 0:
				_ = huma.WriteErr(api, ctx, http.StatusNotFound, "", &ProblemDetails{Status: http.StatusNotFound, Title: "Data anak ini tidak bisa ditampilkan", Type: "https://cendekia.app/problems/child-not-found"})
			default:
				next(huma.WithContext(ctx, tenancy.With(ctx.Context(), s)))
			}
		}
	}
}
