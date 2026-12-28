//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestConsoleSupport(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, billing.Module, org.Module, people.Module)
	migrate(t, d.OwnerURL, mods)
	f, u, other, actor := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u)
	seedOrgUnits(t, d.Owner, value.NewID(), other)
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", actor); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.DBMaxConns = 2
	var h http.Handler
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := tenancy.WithSubject(r.Context(), actor.String())
			c = tenancy.WithConsoleIdentity(c)
			c = app.WithRestrictions(c, app.RestrictedSession{MissingMFA: r.Header.Get("X-Test-MFA") == "missing"})
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, app.OnFirstUse, app.Handler(&h),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: auth}),
		fx.Replace(fx.Annotate(&value.FixedClock{T: time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)}, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	const base = "/api/v1/billing/console/support-tickets"
	call := func(method, path, body, version string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "ticket")
		switch version {
		case "tenant":
			req.Header.Set(tenancy.Header, u.String())
		case "mfa":
			req.Header.Set("X-Test-MFA", "missing")
		case "":
		default:
			req.Header.Set("If-Match", version)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %s, got %d %s", status, contains, w.Code, w.Body.String())
		}
	}
	check(call("GET", base, "", "mfa"), 403, "mfa-required")
	check(call("GET", base, "", "tenant"), 403, "forbidden")
	for _, v := range []string{"", "tenant"} {
		check(call("GET", "/api/v1/people/students", "", v), 403, "no-membership")
	}
	body := fmt.Sprintf(`{"foundationId":"%s","unitId":"%s","channel":"whatsapp","category":"bug","reporterRole":"operator","summary":"Import blocked","receivedAt":"2027-01-04T02:00:00Z"}`, f, u)
	invalid := call("POST", base, strings.Replace(body, "Import blocked", "test@example.invalid", 1), "")
	check(invalid, 422, "personal-data-in-summary")
	if strings.Contains(invalid.Body.String(), "test@example.invalid") || !strings.Contains(invalid.Body.String(), "body.summary") {
		t.Error("summary problem must name the field without echoing it")
	}
	check(call("POST", base, strings.Replace(body, u.String(), other.String(), 1), ""), 422, "unit-not-in-foundation")
	pair := func(method, path, data, version string) (*httptest.ResponseRecorder, *httptest.ResponseRecorder) {
		ch := make(chan *httptest.ResponseRecorder, 2)
		for range 2 {
			go func() { ch <- call(method, path, data, version) }()
		}
		return <-ch, <-ch
	}
	check(call("POST", base, strings.Replace(body, "02:00:00", "04:00:00", 1), ""), 422, "body.receivedAt")
	first, second := pair("POST", base, body, "")
	check(first, 201, `"version":1`)
	check(second, 201, `"version":1`)
	if first.Body.String() != second.Body.String() || first.Header().Get("Idempotent-Replayed") == second.Header().Get("Idempotent-Replayed") {
		t.Fatal("create replay mismatch")
	}
	check(call("POST", base, strings.Replace(body, "02:00:00Z", "09:00:00+07:00", 1), ""), 201, `"version":1`)
	var ticket struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	item := base + "/" + ticket.ID
	check(call("GET", item, "", ""), 200, ticket.ID)
	check(call("GET", base+"?status=open&receivedFrom=2027-01-04&receivedTo=2027-01-04", "", ""), 200, ticket.ID)
	check(call("POST", item+"/reopen", "", "\"1\""), 409, "ticket-open")
	const patch = `{"category":"other"}`
	check(call("PATCH", item, fmt.Sprintf(`{"unitId":"%s"}`, other), `"1"`), 422, "unit-not-in-foundation")
	check(call("PATCH", item, patch, ""), 428, "precondition-required")
	one, two := pair("PATCH", item, patch, `"1"`)
	if one.Code == 412 {
		one, two = two, one
	}
	check(one, 200, `"version":2`)
	check(two, 412, `"currentVersion":2`)
	check(call("POST", item+"/respond", `{"respondedAt":"2027-01-04T01:40:00Z"}`, `"2"`), 422, "body.respondedAt")
	check(call("POST", item+"/respond", `{"respondedAt":"2027-01-04T02:40:00Z"}`, `"2"`), 200, `"firstResponseWorkingMinutes":40`)
	check(call("POST", item+"/respond", `{"respondedAt":"2027-01-04T02:45:00Z"}`, `"3"`), 409, "already-responded")
	check(call("POST", item+"/resolve", `{"resolution":"test@example.invalid"}`, `"3"`), 422, "personal-data-in-summary")
	check(call("POST", item+"/resolve", `{"resolution":"Import completed"}`, `"3"`), 200, `"status":"resolved"`)
	check(call("POST", item+"/respond", `{"respondedAt":"2027-01-04T02:45:00Z"}`, `"4"`), 409, "ticket-resolved")
	check(call("PATCH", item, patch, `"4"`), 409, "ticket-resolved")
	check(call("POST", item+"/reopen", "", `"4"`), 200, `"status":"open"`)
	check(call("POST", base, body, ""), 201, `"version":1`)
	check(call("POST", base, strings.Replace(body, "blocked", "failed", 1), ""), 422, "idempotency-key-reused")
	var history, entries int
	if err := d.Owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM billing.support_transition WHERE ticket_id=$1 AND actor=$2),(SELECT count(*) FROM audit.entry WHERE target_id=$1 AND actor_kind='console' AND actor_subject=$2::uuid::text AND changes::text NOT LIKE '%Import blocked%')`, ticket.ID, actor).Scan(&history, &entries); err != nil || history != 5 || entries != 5 {
		t.Fatalf("history %d audit %d: %v", history, entries, err)
	}
	if _, err := d.Owner.Exec(ctx, "DELETE FROM access.console_member WHERE account_id=$1", actor); err != nil {
		t.Fatal(err)
	}
	check(call("GET", item, "", ""), 403, "forbidden")

	for _, tc := range []struct{ day, want int }{{10, 1}, {12, 0}} {
		if err := billing.Retain(ctx, d.ConsoleURL, &value.FixedClock{T: time.Date(2027, 1, tc.day, 3, 0, 0, 0, time.UTC)}); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM billing.console_idempotency").Scan(&got); err != nil || got != tc.want {
			t.Fatalf("day %d replay keys %d: %v", tc.day, got, err)
		}
	}
}

func TestConsoleRetentionMissingURL(t *testing.T) {
	t.Parallel()
	if err := billing.Retain(t.Context(), "", value.SystemClock{}); err == nil || !strings.Contains(err.Error(), "CONSOLE_DATABASE_URL") {
		t.Fatalf("missing console database: %v", err)
	}
}
