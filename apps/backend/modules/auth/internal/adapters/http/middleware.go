// Package http is auth's HTTP adapter: middleware that verifies Clerk session
// tokens, and the auth operations of spec 0003. Until the use cases land,
// every operation is a contract stub that answers 501.
package http

import (
	"log/slog"
	nethttp "net/http"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// Middleware verifies the session JWT against Clerk's JWKS. Verification is
// local after the first key fetch, so it adds no network call per request.
//
// A request without an Authorization header passes on with no subject: the
// kernel answers it 401 unless its operation is public (app.Public). A token
// that is present but fails verification is refused here.
func Middleware(secretKey string, log *slog.Logger) func(nethttp.Handler) nethttp.Handler {
	if secretKey == "" {
		log.Warn("CLERK_SECRET_KEY is empty: authentication is disabled")
		return func(next nethttp.Handler) nethttp.Handler {
			return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
				next.ServeHTTP(w, r.WithContext(tenancy.WithSubject(r.Context(), tenancy.LocalSubject)))
			})
		}
	}
	clerk.SetKey(secretKey)
	verify := clerkhttp.WithHeaderAuthorization()
	return func(next nethttp.Handler) nethttp.Handler {
		checked := verify(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			if !ok {
				server.WriteProblem(w, server.Problem{Status: nethttp.StatusUnauthorized, Title: "Silakan masuk terlebih dahulu"})
				return
			}
			next.ServeHTTP(w, r.WithContext(tenancy.WithSubject(r.Context(), claims.Subject)))
		}))
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.Header.Get("Authorization") == "" {
				next.ServeHTTP(w, r)
				return
			}
			checked.ServeHTTP(w, r)
		})
	}
}
