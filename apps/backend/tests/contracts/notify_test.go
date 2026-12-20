package contracts

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
)

// notifyRouter serves only the notify module, with grant as its authorizer (nil: none).
func notifyRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger, fx.Supply(config.Config{DatabaseURL: "postgres://localhost/unused", DBMaxConns: 1}), fx.Provide(func() context.Context { return t.Context() }), notify.Module, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	for i, r := range routes.All {
		if r.Contracts != nil && grant != nil {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

const providerBatch = `[{"type":"email.delivered","messageId":"sintetis-1"}]`

func TestNotifyContracts(t *testing.T) {
	closed := notifyRouter(t, nil)
	for _, tc := range []struct{ method, path, permission, body string }{
		{"GET", "notify/notifications?status=unread&limit=20", "notify.notification.read", ""},
		{"GET", "notify/notifications/unread-count", "notify.notification.read", ""},
		{"POST", "notify/notifications/" + unit + "/read", "notify.notification.update", ""},
		{"POST", "notify/notifications/read-all", "notify.notification.update", `{"before":"2027-01-04T08:00:00+07:00"}`},
		{"GET", "notify/email-deliveries?status=failed&template=invitation&recipientStaffId=" + unit +
			"&queuedFrom=2027-01-01T00:00:00Z&queuedTo=2027-01-31T00:00:00Z", "notify.delivery.read", ""},
		{"POST", "notify/email-deliveries/" + unit + "/retry", "notify.delivery.retry", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if w := call(t, closed, "operator", tc.method, tc.path, tc.body, unit, ""); !isProblem(w, http.StatusForbidden) {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := notifyRouter(t, func(ctx huma.Context, p string) bool { return p == tc.permission && allow(ctx, p) })
			if w := call(t, h, "operator", tc.method, tc.path, tc.body, unit, ""); !notImplemented(w) {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
		})
	}
}

// The provider webhook requires no user session; until ST-17.3 it answers 501 to everyone and reads nothing.
func TestNotifyProviderEvents(t *testing.T) {
	for _, h := range []http.Handler{notifyRouter(t, nil), notifyRouter(t, allow)} {
		for _, subject := range []string{"", "operator"} {
			if w := call(t, h, subject, "POST", "notify/provider-events", providerBatch, "", ""); !notImplemented(w) {
				t.Errorf("subject %q: expected 501 problem, got %d %s", subject, w.Code, w.Body)
			}
		}
	}
	big := `["` + strings.Repeat("x", 256<<10) + `"]`
	if w := call(t, notifyRouter(t, nil), "", "POST", "notify/provider-events", big, "", ""); !isProblem(w, http.StatusRequestEntityTooLarge) {
		t.Errorf("oversized body: %d", w.Code)
	}
}

func TestNotifyScopesAndValidation(t *testing.T) {
	h := notifyRouter(t, allow)
	for _, tc := range []struct {
		subject, method, path, body, u string
		status                         int
	}{
		{"", "GET", "notify/notifications", "", unit, http.StatusUnauthorized},
		{"operator", "GET", "notify/notifications", "", "", http.StatusBadRequest},
		{"board", "GET", "notify/notifications/unread-count", "", unit, http.StatusForbidden},
		{"operator", "GET", "notify/notifications?status=archived", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "notify/notifications?limit=0", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "notify/notifications/nope/read", "", unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "notify/notifications/read-all", `{}`, unit, http.StatusUnprocessableEntity},
		{"operator", "POST", "notify/notifications/read-all", `{"before":"kemarin"}`, unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "notify/email-deliveries?status=lost", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "notify/email-deliveries?template=newsletter", "", unit, http.StatusUnprocessableEntity},
		{"operator", "GET", "notify/email-deliveries?queuedFrom=2027-01-01", "", unit, http.StatusUnprocessableEntity},
	} {
		if w := call(t, h, tc.subject, tc.method, tc.path, tc.body, tc.u, ""); !isProblem(w, tc.status) {
			t.Errorf("%s %s %s: %d want %d: %s", tc.method, tc.path, tc.body, w.Code, tc.status, w.Body)
		}
	}
}
