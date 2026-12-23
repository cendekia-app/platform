package http_test

import (
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	authhttp "github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestMiddlewareLeavesUnsignedRequestsToTheKernel checks that a request with no
// Authorization header reaches the next handler with no subject (the kernel
// then refuses it unless the operation is public), and that a token which does
// not verify never does.
func TestMiddlewareLeavesUnsignedRequestsToTheKernel(t *testing.T) {
	mw := authhttp.NewInvitationLimits(value.SystemClock{}, config.Config{}).Middleware("not-a-real-key", slog.New(slog.DiscardHandler), nil, nil)
	for _, tc := range []struct {
		name, header string
		want         int
		reached      bool
	}{
		{"no header", "", nethttp.StatusNoContent, true},
		{"token that does not parse", "Bearer not-a-jwt", nethttp.StatusUnauthorized, false},
	} {
		reached, subject := false, false
		h := mw(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			reached = true
			_, subject = tenancy.SubjectFrom(r.Context())
			w.WriteHeader(nethttp.StatusNoContent)
		}))
		req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, "/api/v1/auth/me", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want || reached != tc.reached || subject {
			t.Errorf("%s: got %d, reached %v, subject %v; want %d, reached %v, no subject", tc.name, w.Code, reached, subject, tc.want, tc.reached)
		}
	}
}

// TestMiddlewareWithoutAKeyIsTheLocalSubject keeps local development signed in
// as the fixed local subject when no Clerk key is set.
func TestMiddlewareWithoutAKeyIsTheLocalSubject(t *testing.T) {
	var got string
	h := authhttp.NewInvitationLimits(value.SystemClock{}, config.Config{}).Middleware("", slog.New(slog.DiscardHandler), nil, nil)(nethttp.HandlerFunc(func(_ nethttp.ResponseWriter, r *nethttp.Request) {
		got, _ = tenancy.SubjectFrom(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, "/", nil))
	if got != tenancy.LocalSubject {
		t.Errorf("subject %q, want %q", got, tenancy.LocalSubject)
	}
}
