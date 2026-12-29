//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

func TestMonthlyClientReport(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := []fx.Option{org.Module, audit.Module, finance.Module, privacy.Module, billing.Module}
	migrate(t, d.OwnerURL, mods...)
	foundation, unit, actor, other := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, foundation, unit)
	seedOrgUnits(t, d.Owner, other, value.NewID())
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var routes app.RoutesIn
	clock := &value.FixedClock{T: time.Date(2027, 2, 15, 5, 0, 0, 0, time.UTC)}
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), fx.Options(mods...), fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), fx.Populate(&routes))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("reports", "1"))
	for _, route := range routes.All {
		if route.Module == billing.Name {
			route.Contracts(app.Contracts{Global: api, Unit: api, Allow: func(c huma.Context, p string) bool {
				sub, _ := tenancy.SubjectFrom(c.Context())
				return sub == actor.String() && slices.Contains([]string{"billing.client_report.create", "billing.client_report.read", "billing.client_report.update"}, p)
			}})
		}
	}
	_, err := d.Owner.Exec(ctx, `INSERT INTO finance.pilot_usage_week(unit_id,week_start,open_days,treasurers_total,treasurers_active,homeroom_total,homeroom_active,deposits_count,deposits_total,daily_closes,unexplained_differences,computed_at)
 VALUES($1,'2027-01-04',5,2,2,30,25,140,4200000,5,0,now())`, unit)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Owner.Exec(ctx, `INSERT INTO billing.support_ticket(id,foundation_id,channel,category,reporter_role,summary,created_by,received_at,first_response_working_minutes)
 VALUES(gen_random_uuid(),$1,'phone','other','operator','Synthetic request',$2,'2026-12-31 17:00Z',17)`, foundation, actor)
	if err != nil {
		t.Fatal(err)
	}
	const base = "/console/client-reports"
	query := "?foundationId=" + foundation.String()
	body := fmt.Sprintf(`{"foundationId":"%s","month":"2027-01","availability":9987,"backupDaysSucceeded":31,"restoreDrillOutcome":"passed"}`, foundation)
	call := func(subject, path, payload, key, match, accept string) *httptest.ResponseRecorder {
		method := "GET"
		var reader io.Reader
		if payload != "" {
			method = "POST"
			reader = strings.NewReader(payload)
		}
		scope := tenancy.WithSubject(ctx, subject)
		if subject == actor.String() {
			scope = tenancy.WithConsoleIdentity(scope)
		}
		req := httptest.NewRequestWithContext(scope, method, path, reader)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("If-Match", match)
		req.Header.Set("Accept", accept)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("wanted %d %s, got %d %.500s", status, contains, w.Code, w.Body.String())
		}
	}
	user := actor.String()
	check(call(user, base, body, "first", "", ""), 201, "4200000")
	w := call(user, base, body, "first", "", "")
	check(w, 201, `"medianFirstResponseWorkingMinutes":17`)
	if w.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("no replay header")
	}
	var r struct {
		ID      string
		Figures json.RawMessage
	}
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	item := base + "/" + r.ID
	send := item + "/sent"
	const sent = `{"sentAt":"2027-02-15T05:00:00Z","sentChannel":"email"}`
	for _, role := range []string{"principal", "foundation_board"} {
		check(call(role, base+query, "", "", "", ""), 403, "forbidden")
		check(call(role, base, body, "deny", "", ""), 403, "forbidden")
		check(call(role, item+query, "", "", "", "application/pdf"), 403, "forbidden")
		check(call(role, send+query, sent, "", `"1"`, ""), 403, "forbidden")
	}
	check(call(user, base, body, "second", "", ""), 409, "report-exists")
	check(call(user, base, strings.Replace(body, "2027-01", "2027-02", 1), "feb", "", ""), 422, "month-not-closed")
	check(call(user, base+query, "", "", "", ""), 200, r.ID)
	wrong := "?foundationId=" + other.String()
	check(call(user, item+wrong, "", "", "", ""), 404, "not-found")
	check(call(user, send+wrong, sent, "", `"1"`, ""), 404, "not-found")
	check(call(user, base+wrong, "", "", "", ""), 200, `"items":[]`)
	if _, err := d.Owner.Exec(ctx, "UPDATE finance.pilot_usage_week SET deposits_total=1 WHERE unit_id=$1", unit); err != nil {
		t.Fatal(err)
	}
	check(call(user, item+query, "", "", "", ""), 200, string(r.Figures))
	responses := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { responses <- call(user, send+query, sent, "", `"1"`, "") }()
	}
	first, second := <-responses, <-responses
	if first.Code != 200 {
		first, second = second, first
	}
	check(first, 200, `"version":2`)
	check(second, 412, "version-conflict")
	check(call(user, send+query, sent, "", `"2"`, ""), 409, "report-already-sent")
	if _, err := d.Owner.Exec(ctx, "UPDATE billing.client_report SET notes='changed' WHERE id=$1", r.ID); err == nil {
		t.Fatal("sent report changed")
	}
	check(call(user, item+query, "", "", "", ""), 200, string(r.Figures))
	pdf := call(user, item+query, "", "", "", "application/pdf")
	check(pdf, 200, "99,87%")
	if pdf.Header().Get("Content-Type") != "application/pdf" || !strings.Contains(pdf.Body.String(), "Rp4.200.000") || strings.Contains(pdf.Body.String(), user) {
		t.Fatal("invalid report PDF")
	}
	var created, updated, read int
	err = d.Owner.QueryRow(ctx, `SELECT count(*) FILTER(WHERE action='billing.client_report.create' AND changes::text LIKE '%9987%'),
 count(*) FILTER(WHERE action='billing.client_report.update' AND changes::text LIKE '%email%'),count(*) FILTER(WHERE action='billing.client_report.read')
 FROM audit.entry WHERE actor_subject=$1`, user).Scan(&created, &updated, &read)
	if err != nil || created != 1 || updated != 1 || read < 6 {
		t.Fatalf("audit %d/%d/%d: %v", created, updated, read, err)
	}
}
