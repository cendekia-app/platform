package app

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type sessionKey struct{}

// RestrictedSession marks a verified caller who still needs to link an
// account or verify a second factor. Only auth sets this before routing.
type RestrictedSession struct {
	Unlinked   bool
	MissingMFA bool
}

// WithRestrictions lets the router enforce session checks against operation
// metadata before looking up a tenant or checking permissions.
func WithRestrictions(ctx context.Context, session RestrictedSession) context.Context {
	return context.WithValue(ctx, sessionKey{}, session)
}

func allowsUnlinked(ctx huma.Context) bool {
	s, _ := ctx.Context().Value(sessionKey{}).(RestrictedSession)
	return s.Unlinked && hasFlag(ctx.Operation(), AllowUnlinked)
}

func checkSession(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		s, _ := ctx.Context().Value(sessionKey{}).(RestrictedSession)
		op := ctx.Operation()
		var code, title string
		switch {
		case s.Unlinked && !allowsUnlinked(ctx) && (!hasFlag(op, Public) || op.OperationID != "inspectInvitation"):
			code, title = "account-not-linked", "Akun Anda belum terhubung ke sekolah"
		case s.MissingMFA && op.OperationID != "getMyAccount":
			code, title = "mfa-required", "Aktifkan verifikasi dua langkah untuk melanjutkan"
		default:
			next(ctx)
			return
		}
		p := &ProblemDetails{Type: "https://cendekia.app/problems/" + code, Status: http.StatusForbidden, Title: title}
		_ = huma.WriteErr(api, ctx, p.Status, title, p)
	}
}
