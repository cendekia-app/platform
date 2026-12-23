//go:build integration

package integration

import (
	"bytes"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

func TestPrivacyIncidents(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, org.Module, audit.Module, privacy.Module)
	migrate(t, d.OwnerURL, mods)
	f, u, actor := value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u)
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", actor); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.PrivacyEnabled = true
	var h http.Handler
	var svc privacy.Service
	middleware := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), actor.String()))))
		})
	})
	now := time.Date(2027, 3, 1, 5, 0, 0, 0, time.UTC)
	clock := &value.FixedClock{T: now}
	kernel := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, app.Handler(&h), fx.Populate(&svc), fx.Supply(fx.Annotated{Group: "api_middleware", Target: middleware}), fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := kernel.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = kernel.Stop(context.Background()) }()
	callP := func(method, path, body, key string, want int) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/privacy/console/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		if method == "PATCH" {
			req.Header.Set("If-Match", `"`+key+`"`)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("want %d got %d %s", want, w.Code, w.Body)
		}
		return w.Body.String()
	}
	body := fmt.Sprintf(`{"foundationId":"%s","unitIds":["%s"],"detectedAt":"2027-03-01T09:00:00+07:00","processorAwareAt":"2027-03-01T09:00:00+07:00","controllerAwareAt":"2027-03-01T12:00:00+07:00","severity":"critical","summary":"Data kategori identitas"}`, f, u)
	var result struct {
		ID      string
		Notices []struct {
			ID, Recipient string
			DueAt         time.Time
		}
	}
	if err := json.Unmarshal([]byte(callP("POST", "incidents", body, "open", 201)), &result); err != nil || len(result.Notices) != 3 {
		t.Fatal(err)
	}
	path := "incidents/" + result.ID
	ids := map[string]string{}
	for _, n := range result.Notices {
		ids[n.Recipient] = n.ID
		hours := 72
		if n.Recipient == "foundation" {
			hours = 21
		}
		if !n.DueAt.Equal(now.Add(time.Duration(hours) * time.Hour)) {
			t.Fatal(n)
		}
	}
	callP("PATCH", path, `{"controllerAwareAt":"2027-03-01T11:00:00+07:00"}`, "1", 409)
	callP("PATCH", path, `{"status":"contained"}`, "1", 200)
	pool, err := db.OpenPool(ctx, d.ReconcileURL, privacy.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var buf bytes.Buffer
	alert := func(hours int, want int) {
		t.Helper()
		clock.T = now.Add(time.Duration(hours) * time.Hour)
		if e := privacy.AlertNotices(ctx, pool, slog.New(slog.NewJSONHandler(&buf, nil)), clock); e != nil {
			t.Fatal(e)
		}
		if n := bytes.Count(buf.Bytes(), []byte("CRITICAL")); n != want {
			t.Fatalf("alerts %d want %d", n, want)
		}
	}
	alert(17, 1)
	alert(17, 1)
	alert(21, 2)
	send := func(group string, complete bool, want int) {
		t.Helper()
		callP("POST", "incident-notices/"+ids[group]+"/send", fmt.Sprintf(`{"channel":"letter","sentAt":"%s","exposureCategories":"identity","exposureTimingAndMethod":"written report","mitigationAndRecovery":"access disabled","evidenceRef":"%s","complete":%t}`, clock.T.Format(time.RFC3339), value.NewID(), complete), "proof", want)
	}
	send("foundation", true, 200)
	send("foundation", true, 409)
	send("data_subjects", false, 200)
	send("authority", true, 200)
	callP("PATCH", path, `{"status":"closed"}`, "2", 409)
	alert(68, 3)
	alert(72, 4)
	send("data_subjects", true, 200)
	callP("PATCH", path, `{"status":"closed"}`, "2", 200)
	got, err := svc.CriticalIncidents(tenancy.WithConsole(ctx), f, value.DayOf(now), value.DayOf(clock.T))
	if err != nil || len(got) != 1 || got[0].ResolvedAt == nil {
		t.Fatal(got, err)
	}
	var n int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM privacy.incident_notice_attempt").Scan(&n); err != nil || n != 4 {
		t.Fatal(n, err)
	}
}
