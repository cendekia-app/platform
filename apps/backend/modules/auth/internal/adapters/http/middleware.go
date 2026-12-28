// Package http is auth's HTTP adapter: middleware that verifies Clerk session
// tokens, and the auth operations of spec 0003.
package http

import (
	"context"
	"log/slog"
	nethttp "net/http"
	"slices"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/clerk/clerk-sdk-go/v2/jwks"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// SessionKeys fetches the public keys that session tokens are signed with.
type SessionKeys = clerk.Backend

// Middleware verifies the session JWT against Clerk's JWKS. Verification is
// local after the first key fetch, so it adds no network call per request.
//
// A request without an Authorization header passes on with no subject: the
// kernel answers it 401 unless its operation is public (app.Public). A token
// that is present but fails verification is refused here. Nil keys fetch from Clerk with secretKey; the SDK's global key
// stays unset, so two servers in one process cannot swap keys.
func (l *InvitationLimits) Middleware(secretKey string, log *slog.Logger, sessions *application.Sessions, keys SessionKeys) func(nethttp.Handler) nethttp.Handler {
	if secretKey == "" {
		log.Warn("CLERK_SECRET_KEY is empty: authentication is disabled")
		return func(next nethttp.Handler) nethttp.Handler {
			return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
				next.ServeHTTP(w, r.WithContext(tenancy.WithSubject(r.Context(), tenancy.LocalSubject)))
			})
		}
	}
	if keys == nil {
		keys = clerk.NewBackend(&clerk.BackendConfig{Key: &secretKey})
	}
	verify := clerkhttp.WithHeaderAuthorization(clerkhttp.JWKSClient(&jwks.Client{Backend: keys}))
	return func(next nethttp.Handler) nethttp.Handler {
		checked := verify(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			claims, ok := clerk.SessionClaimsFromContext(r.Context())
			if !ok || claims.Subject == "" {
				server.WriteProblem(w, server.Problem{Status: nethttp.StatusUnauthorized, Title: "Silakan masuk terlebih dahulu"})
				return
			}
			l.serveVerified(w, r, next, sessions, claims)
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

// limitedPaths take an invitation token, so guessing is limited before the account is read.
var limitedPaths = []string{
	"/api/v1/auth/invitations/inspect", "/api/v1/auth/invitations/accept",
	"/api/v1/auth/guardian-invitations/inspect", "/api/v1/auth/guardian-invitations/accept",
	"/api/v1/auth/student-invitations/inspect", "/api/v1/auth/student-invitations/accept",
}

type callerKey struct{}

// clerkUserKey carries the verified Clerk user ID, which an unlinked caller
// needs to accept an invitation. It is never serialised.
type clerkUserKey struct{}

// SignedInUser is the verified Clerk user ID of the request, empty when nobody signed in. It stays inside auth.
func SignedInUser(ctx context.Context) string {
	user, _ := ctx.Value(clerkUserKey{}).(string)
	return user
}

func (l *InvitationLimits) serveVerified(w nethttp.ResponseWriter, r *nethttp.Request, next nethttp.Handler, sessions *application.Sessions, claims *clerk.SessionClaims) {
	verified := claims.FactorVerificationAge[1] >= 0
	ctx := application.WithProofAge(r.Context(), claims.FactorVerificationAge[0], claims.FactorVerificationAge[1])
	// Reject repeated attempts before loading the account. Huma also checks
	// the matched operation for anonymous callers and alternate path encodings.
	if r.Method == nethttp.MethodPost && slices.Contains(limitedPaths, r.URL.Path) {
		var forwarded string
		if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
			forwarded = values[len(values)-1]
		}
		if retry := l.retryAfter(r.RemoteAddr, forwarded, claims.Subject); retry != "" {
			w.Header().Set("Retry-After", retry)
			server.WriteProblem(w, server.Problem{Type: problemBase + "rate-limited", Status: 429, Title: limitTitle})
			return
		}
		ctx = context.WithValue(ctx, limitedKey{}, true)
	}
	s, err := sessions.Lookup(ctx, claims.Subject, r.Method != nethttp.MethodGet && r.Method != nethttp.MethodHead)
	if err != nil {
		server.WriteProblem(w, server.Problem{Status: nethttp.StatusServiceUnavailable, Title: "Layanan sedang sibuk, coba lagi sebentar"})
		return
	}
	me := MyAccount{Linked: s.Account != nil, MFA: MFAState{Required: s.Required, Verified: verified}}
	if a := s.Account; a != nil {
		if a.Status != "active" {
			server.WriteProblem(w, server.Problem{Type: "https://cendekia.app/problems/account-deactivated", Status: nethttp.StatusForbidden, Title: "Akun Anda dinonaktifkan"})
			return
		}
		ctx = tenancy.WithSubject(ctx, a.ID.String())
		if a.Kind == "console" && verified {
			ctx = tenancy.WithConsoleIdentity(ctx)
		}
		me.Account = &Account{ID: a.ID, Kind: a.Kind, Status: a.Status, StaffID: a.StaffID, FoundationID: a.FoundationID, CreatedAt: a.CreatedAt, Version: a.Version}
	}
	ctx = app.WithRestrictions(ctx, app.RestrictedSession{Unlinked: !me.Linked, MissingMFA: s.Required && !verified})
	ctx = context.WithValue(ctx, callerKey{}, me)
	next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, clerkUserKey{}, claims.Subject)))
}

func (h invitationHandlers) me(ctx context.Context, _ *struct{}) (*result[MyAccount], error) {
	me, ok := ctx.Value(callerKey{}).(MyAccount)
	if !ok {
		// Contract-only routers supply a subject without a verified session.
		return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: nethttp.StatusNotImplemented}
	}
	if a := me.Account; a != nil && a.StaffID != nil && a.FoundationID != nil && h.uc != nil {
		if name := h.uc.PersonName(ctx, a.ID, *a.StaffID, *a.FoundationID); name != "" {
			me.DisplayName = &name
		}
	}
	return &result[MyAccount]{Body: me}, nil
}
