package http

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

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
	handler, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{ReqTimeout: time.Second}, Resolver: &accounts{}, Routes: []app.Routes{{Module: "auth", Contracts: func(c app.Contracts) {
		c.Allow = func(huma.Context, string) bool { return true }
		Contracts(&application.StaffInvitations{Clock: clock})(c)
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
			if w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "/rate-limited") {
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
