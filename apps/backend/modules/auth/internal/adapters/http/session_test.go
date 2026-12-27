package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

type accounts struct {
	account *application.Account
	reads   int
	fail    bool
	subject string
}

func (a *accounts) ByClerkUser(context.Context, string) (*application.Account, error) {
	a.reads++
	if a.fail {
		return nil, errors.New("offline")
	}
	return a.account, nil
}

func (*accounts) RequiresMFA(context.Context, value.ID) (bool, error) { return true, nil }
func (*accounts) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}

func (a *accounts) Resolve(_ context.Context, subject string, unit value.ID) (tenancy.Scope, error) {
	a.subject = subject
	return tenancy.Scope{Subject: subject, Unit: unit, Write: true}, nil
}

// TestVerifiedSession exercises the real operation metadata and tenant middleware
// after JWT verification (spec 0003 AC-012, AC-014, AC-015 and AC-023).
func TestVerifiedSession(t *testing.T) {
	t.Parallel()
	repo := &accounts{}
	clock := &value.FixedClock{}
	first := application.NewSessions(repo, repo, clock)
	second := application.NewSessions(repo, repo, clock)
	router, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Local, ReqTimeout: time.Second}, Resolver: repo, Routes: []app.Routes{{Module: "auth", Contracts: func(c app.Contracts) {
		c.Allow = func(huma.Context, string) bool { return true }
		RegisterContracts(c)
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	call := func(s *application.Sessions, method, path string, verified bool, status int, fragment string) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1/auth/"+path, strings.NewReader(`{"token":"`+strings.Repeat("A", 43)+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "test")
		req.Header.Set("X-Invitation-Token", strings.Repeat("A", 43))
		req.Header.Set(tenancy.Header, value.NewID().String())
		w := httptest.NewRecorder()
		raw := `{"sub":"user_test","fva":[3,-1]}`
		if verified {
			raw = `{"sub":"user_test","fva":[3,0]}`
		}
		var claims clerk.SessionClaims
		if err := json.Unmarshal([]byte(raw), &claims); err != nil || claims.Subject != "user_test" {
			t.Fatal("invalid test claims")
		}
		NewInvitationLimits(clock, config.Config{}).serveVerified(w, req, router, s, &claims)
		if w.Code != status || !strings.Contains(w.Body.String(), fragment) || strings.Contains(w.Body.String(), "user_test") {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
	}
	call(first, "GET", "accounts", false, 403, "account-not-linked")
	call(first, "GET", "me", false, 200, `"linked":false`)
	call(first, "POST", "invitations/accept", false, 501, "not-implemented")
	call(first, "POST", "invitations/inspect", false, 501, "not-implemented")
	id := value.NewID()
	repo.account = &application.Account{ID: id, Kind: "staff", Status: "active", Version: 1}
	clock.T = clock.T.Add(time.Minute)
	repo.reads = 0
	for range 100 {
		call(first, "GET", "me", false, 200, `"required":true,"verified":false`)
	}
	if repo.reads != 1 {
		t.Fatalf("warm reads: %d", repo.reads)
	}
	call(first, "GET", "accounts", false, 403, "mfa-required")
	call(first, "GET", "accounts", true, 501, "not-implemented")
	if repo.subject != id.String() {
		t.Fatal("tenant did not see account ID")
	}
	call(second, "GET", "me", true, 200, id.String())
	repo.account = &application.Account{ID: id, Status: "deactivated"}
	call(first, "POST", "invitations/accept", true, 403, "account-deactivated")
	clock.T = clock.T.Add(time.Minute)
	for _, s := range []*application.Sessions{first, second} {
		call(s, "GET", "me", true, 403, "account-deactivated")
	}
	repo.fail = true
	call(second, "POST", "invitations/accept", true, 503, "Layanan")
	call(second, "GET", "me", true, 503, "Layanan")
}

func TestConsoleIdentityRequiresVerifiedSecondFactor(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{}
	for _, tc := range []struct {
		kind, factors string
		want          bool
	}{
		{"staff", "[1,1]", false}, {"console", "[1,-1]", false}, {"console", "[1,0]", true},
	} {
		repo := &accounts{account: &application.Account{ID: value.NewID(), Kind: tc.kind, Status: "active"}}
		sessions := application.NewSessions(repo, repo, clock)
		var claims clerk.SessionClaims
		if err := json.Unmarshal([]byte(`{"sub":"test","fva":`+tc.factors+`}`), &claims); err != nil {
			t.Fatal(err)
		}
		called := false
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			called = true
			if tenancy.IsConsoleIdentity(r.Context()) != tc.want || tenancy.IsConsole(r.Context()) {
				t.Errorf("unexpected console identity for %s %s", tc.kind, tc.factors)
			}
		})
		req := httptest.NewRequestWithContext(t.Context(), "GET", "/api/v1/billing/console/support-tickets", nil)
		NewInvitationLimits(clock, config.Config{}).serveVerified(httptest.NewRecorder(), req, next, sessions, &claims)
		if !called {
			t.Fatal("verified handler was not called")
		}
	}
}

type fakeStaffNames struct{ name string }

func (f fakeStaffNames) PersonName(context.Context, value.ID, value.ID, value.ID, value.Date) string {
	return f.name
}

func TestMyAccountIncludesStaffDisplayName(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{}
	staffID, foundationID := value.NewID(), value.NewID()
	repo := &accounts{account: &application.Account{
		ID: value.NewID(), Kind: "staff", Status: "active",
		StaffID: &staffID, FoundationID: &foundationID, Version: 1,
	}}
	sessions := application.NewSessions(repo, repo, clock)
	uc := &application.StaffInvitations{Names: fakeStaffNames{name: "Budi Bendahara"}, Clock: clock}
	router, err := app.NewHandler(app.HandlerIn{
		Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Local, ReqTimeout: time.Second},
		Resolver: repo,
		Routes: []app.Routes{{Module: "auth", Contracts: func(c app.Contracts) {
			c.Allow = func(huma.Context, string) bool { return true }
			NewInvitationLimits(clock, config.Config{}).Contracts(uc, nil, nil)(c)
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var claims clerk.SessionClaims
	if err := json.Unmarshal([]byte(`{"sub":"user_staff","fva":[1,0]}`), &claims); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/auth/me", nil)
	w := httptest.NewRecorder()
	NewInvitationLimits(clock, config.Config{}).serveVerified(w, req, router, sessions, &claims)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"displayName":"Budi Bendahara"`) {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
