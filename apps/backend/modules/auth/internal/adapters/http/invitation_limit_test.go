package http

import (
	"context"
	"encoding/json"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"strconv"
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

func TestInvitationLimits(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{}
	handler, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Local, ReqTimeout: time.Second}, Resolver: &accounts{}, Routes: []app.Routes{{Module: "auth", Contracts: func(c app.Contracts) {
		c.Allow = func(huma.Context, string) bool { return true }
		NewInvitationLimits(clock, config.Config{}).Contracts(&application.StaffInvitations{Clock: clock}, nil, nil)(c)
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	call := func(ip, user, path string, limited bool) {
		t.Helper()
		ctx := context.WithValue(t.Context(), clerkUserKey{}, user)
		if user != "" {
			ctx = tenancy.WithSubject(ctx, "account")
		}
		req := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/auth/invitations/"+path, nil)
		req.RemoteAddr = ip + ":" + strconv.FormatInt(clock.T.Unix()+62135596801, 10)
		req.Header.Set("X-Forwarded-For", "192.0.2.100")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if limited {
			if w.Code != 429 || w.Header().Get("Retry-After") != "50" || !strings.Contains(w.Body.String(), "/rate-limited") {
				t.Fatalf("%s: expected rate limit, got %d", path, w.Code)
			}
		} else if w.Code != 422 && w.Code != 400 {
			t.Fatalf("%s: expected input validation, got %d", path, w.Code)
		}
	}
	for i := range 10 {
		call("192.0.2.1", "", "inspect", false)
		call("198.51.100."+strconv.Itoa(i+1), "user_test", "accept", false)
		clock.T = clock.T.Add(time.Second)
	}
	call("192.0.2.1", "user_second", "accept", true)
	call("203.0.113.1", "user_test", "inspect", true)
	call("203.0.113.2", "user_other", "inspect", false)
	clock.T = clock.T.Add(time.Minute)
	call("192.0.2.1", "user_test", "accept", false)
}

func TestInvitationPeerBuckets(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	for _, tc := range []struct {
		a, b    string
		limited bool
	}{
		{"[2001:db8::1]:1", "[2001:db8::2]:2", true},
		{"[2001:db8::1]:1", "[2001:db8:0:1::1]:2", false},
		{"peer-a:1", "peer-b:2", false},
	} {
		l := invitationWindow{hits: make(map[string][]time.Time)}
		for range 10 {
			l.take(now, tc.a, "")
		}
		got := l.take(now.Add(5*time.Second), tc.b, "")
		if (got > 0) != tc.limited || (tc.limited && got != 55*time.Second) {
			t.Errorf("unexpected peer bucket wait %v", got)
		}
	}
}

func TestInvitationCapacity(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	l := invitationWindow{hits: make(map[string][]time.Time)}
	for i := range 65536 {
		l.hits[strconv.Itoa(i)] = []time.Time{now}
	}
	if l.take(now, "192.0.2.1:1", "") > 0 || len(l.hits) > 65536 {
		t.Error("full limiter denied a new peer or grew past cap")
	}
	l.take(now.Add(time.Minute), "192.0.2.2:1", "")
	if len(l.hits) != 1 {
		t.Error("sweep retained expired peers")
	}
}

func TestInvitationConcurrency(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	l := invitationWindow{hits: make(map[string][]time.Time)}
	results := make(chan time.Duration, 100)
	for range 100 {
		go func() { results <- l.take(now, "192.0.2.1:1", "user") }()
	}
	allowed := 0
	for range 100 {
		if <-results == 0 {
			allowed++
		}
	}
	if allowed != 10 {
		t.Fatalf("allowed %d concurrent requests", allowed)
	}
}

func TestCloudRunInvitationPeers(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{}
	handler, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Local, ReqTimeout: time.Second}, Resolver: &accounts{}, Routes: []app.Routes{{Module: "auth", Contracts: func(c app.Contracts) {
		c.Allow = func(huma.Context, string) bool { return true }
		NewInvitationLimits(clock, config.Config{Env: config.Staging, CloudRunService: "api"}).Contracts(&application.StaffInvitations{Clock: clock}, nil, nil)(c)
	}}}})
	if err != nil {
		t.Fatal(err)
	}

	call := func(client string) int {
		req := httptest.NewRequestWithContext(t.Context(), "POST", "/api/v1/auth/invitations/inspect", nil)
		req.RemoteAddr = "192.0.2.8:3210"
		req.Header.Set("X-Forwarded-For", "203.0.113.5, "+client)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w.Code
	}
	for range 10 {
		call("198.51.100.1")
	}
	if call("198.51.100.1") != 429 || call("198.51.100.2") == 429 {
		t.Fatal("trusted proxy must isolate client quotas")
	}
}

func TestInvitationBeforeSessionLookup(t *testing.T) {
	t.Parallel()
	repo := &accounts{}
	clock := &value.FixedClock{}
	sessions := application.NewSessions(repo, repo, clock)
	var claims clerk.SessionClaims
	if err := json.Unmarshal([]byte(`{"sub":"user_test"}`), &claims); err != nil {
		t.Fatal(err)
	}
	limits := NewInvitationLimits(clock, config.Config{})
	for i := range 11 {
		req := httptest.NewRequestWithContext(t.Context(), "POST", "/api/v1/auth/invitations/accept", nil)
		req.RemoteAddr = "192.0.2." + strconv.Itoa(i+1) + ":123"
		w := httptest.NewRecorder()
		limits.serveVerified(w, req, nethttp.HandlerFunc(func(w nethttp.ResponseWriter, _ *nethttp.Request) { w.WriteHeader(nethttp.StatusNoContent) }), sessions, &claims)
		if i == 10 && (w.Code != 429 || repo.reads > 10) {
			t.Errorf("status %d after %d lookups", w.Code, repo.reads)
		}
	}
}
