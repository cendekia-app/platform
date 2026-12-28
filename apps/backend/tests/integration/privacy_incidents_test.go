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

// TestPrivacyIncidents proves spec 0009 AC-023, AC-024 and AC-029 on the console login.
func TestPrivacyIncidents(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, org.Module)
	migrate(t, d.OwnerURL, fx.Options(mods, privacy.Module))
	staff, outsider := value.NewID(), value.NewID()
	foundation, unit, otherFoundation, otherUnit := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", staff)
	for _, f := range [][2]value.ID{{foundation, unit}, {otherFoundation, otherUnit}} {
		institution := value.NewID()
		exec("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Contoh')", f[0])
		exec("INSERT INTO org.institution(id,foundation_id,name) VALUES($1,$2,'Lembaga Contoh')", institution, f[0])
		exec("INSERT INTO org.unit(id,institution_id,name,level) VALUES($1,$2,'SD Contoh','sd')", f[1], institution)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.DBMaxConns = 2
	var h http.Handler
	var svc privacy.Service
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), staff.String()))
			switch r.Header.Get("X-Test-As") {
			case "operator":
				c = tenancy.WithSubject(r.Context(), staff.String())
			case "outsider":
				c = tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), outsider.String()))
			}
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	now := time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)
	clock := &value.FixedClock{T: now}
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, privacy.Module, app.OnFirstUse, app.Handler(&h), fx.Populate(&svc),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: auth}),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })

	type notice struct {
		ID        string    `json:"id"`
		Recipient string    `json:"recipient"`
		DueAt     time.Time `json:"dueAt"`
		Status    string    `json:"status"`
	}
	type incident struct {
		ID      string   `json:"id"`
		Status  string   `json:"status"`
		Version int32    `json:"version"`
		Notices []notice `json:"notices"`
	}
	keys := 0
	send := func(method, path, body, version, key, as string) *httptest.ResponseRecorder {
		if key == "" {
			keys++
			key = fmt.Sprintf("auto-%d", keys)
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/privacy/console/"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("X-Test-As", as)
		if version != "" {
			req.Header.Set("If-Match", version)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	want := func(w *httptest.ResponseRecorder, status int, contains string, into any) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %s, got %d %s", status, contains, w.Code, w.Body)
		}
		if into != nil {
			if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
				t.Fatal(err)
			}
		}
	}
	at := func(hours int) string { return now.Add(time.Duration(hours) * time.Hour).Format(time.RFC3339) }
	report := func(unit value.ID, detected, summary, extra string) string {
		return fmt.Sprintf(`{"foundationId":%q,"unitIds":[%q],"detectedAt":%q,"severity":"critical","summary":%q%s}`, foundation, unit, detected, summary, extra)
	}
	const summary = "Berkas ekspor terbuka untuk satu sekolah lain"
	body := report(unit, at(-2), summary, `,"processorAwareAt":"`+at(-1)+`"`)

	for _, as := range []string{"operator", "outsider"} {
		want(send("GET", "incidents", "", "", "", as), 403, "forbidden", nil)
		want(send("POST", "incidents", body, "", "", as), 403, "forbidden", nil)
	}
	want(send("POST", "incidents", report(unit, at(1), summary, ""), "", "", ""), 422, "detected-in-future", nil)
	want(send("POST", "incidents", report(otherUnit, at(-2), summary, ""), "", "", ""), 422, "body.unitIds", nil)
	want(send("POST", "incidents", report(unit, at(-2), "Hubungi contoh@example.com segera", ""), "", "", ""), 422, "body.summary", nil)
	// AC-024: nobody enters a due time.
	want(send("POST", "incidents", report(unit, at(-2), summary, `,"dueAt":"`+at(9)+`"`), "", "", ""), 422, "dueAt", nil)

	// AC-023: Cendekia's awareness starts one 24 hour notice to the foundation.
	var i, again incident
	want(send("POST", "incidents", body, "", "first", ""), 201, `"version":1`, &i)
	if len(i.Notices) != 1 || i.Notices[0].Recipient != "foundation" || !i.Notices[0].DueAt.Equal(now.Add(23*time.Hour)) {
		t.Fatalf("foundation notice: %+v", i.Notices)
	}
	retry := send("POST", "incidents", body, "", "first", "")
	want(retry, 201, i.ID, &again)
	if retry.Header().Get("Idempotent-Replayed") != "true" || again.ID != i.ID {
		t.Fatal("a retry recorded a second incident")
	}
	want(send("POST", "incidents", report(unit, at(-3), summary, ""), "", "first", ""), 422, "idempotency-key-reused", nil)
	path := "incidents/" + i.ID
	want(send("POST", path+"/notices", `{"recipient":"public"}`, "", "", ""), 409, "invalid-transition", nil)

	// AC-029: the foundation's awareness starts its own 72 hour clock, and no edit moves either clock.
	want(send("PATCH", path, `{"controllerAwareAt":"`+at(0)+`"}`, `"1"`, "", ""), 200, `"version":2`, &i)
	due := map[string]time.Time{"foundation": now.Add(23 * time.Hour), "data_subjects": now.Add(72 * time.Hour), "authority": now.Add(72 * time.Hour)}
	check := func() {
		t.Helper()
		if len(i.Notices) != len(due) {
			t.Fatalf("notices: %+v", i.Notices)
		}
		for _, n := range i.Notices {
			if !n.DueAt.Equal(due[n.Recipient]) {
				t.Fatalf("%s is due %s", n.Recipient, n.DueAt)
			}
		}
	}
	check()
	want(send("PATCH", path, `{"severity":"minor"}`, `"1"`, "", ""), 412, `"currentVersion":2`, nil)
	want(send("PATCH", path, `{"controllerAwareAt":"`+at(-1)+`"}`, `"2"`, "", ""), 409, "invalid-transition", nil)
	want(send("PATCH", path, `{"status":"closed"}`, `"2"`, "", ""), 409, "invalid-transition", nil)
	var public notice
	want(send("POST", path+"/notices", `{"recipient":"public"}`, "", "", ""), 201, `"recipient":"public"`, &public)
	var same notice
	want(send("POST", path+"/notices", `{"recipient":"public"}`, "", "", ""), 201, public.ID, &same)
	due["public"] = now.Add(72 * time.Hour)
	want(send("PATCH", path, `{"status":"contained","affectedSubjectCount":12}`, `"3"`, "", ""), 200, `"version":4`, &i)
	check()

	// AC-023: each unfinished notice warns once four hours ahead and once when overdue, naming no incident.
	jobs, err := db.OpenPool(ctx, d.ReconcileURL, privacy.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer jobs.Close()
	var alerts bytes.Buffer
	for _, tc := range []struct{ hours, logged int }{{18, 0}, {19, 1}, {19, 1}, {23, 2}, {68, 5}, {72, 8}, {80, 8}} {
		at := &value.FixedClock{T: now.Add(time.Duration(tc.hours) * time.Hour)}
		if err := privacy.AlertNotices(ctx, jobs, slog.New(slog.NewJSONHandler(&alerts, nil)), at); err != nil {
			t.Fatal(err)
		}
		if n := bytes.Count(alerts.Bytes(), []byte("privacy-notice-due")); n != tc.logged {
			t.Fatalf("after %d hours: %d alerts, want %d", tc.hours, n, tc.logged)
		}
	}
	if strings.Contains(alerts.String(), i.ID) || strings.Contains(alerts.String(), summary) {
		t.Fatal("an alert names the incident")
	}

	dispatch := func(channel string, evidence value.ID, complete bool) string {
		return fmt.Sprintf(`{"channel":%q,"sentAt":%q,"exposureCategories":"Nama dan kelas siswa","exposureTimingAndMethod":"Tautan ekspor terbuka selama satu jam","mitigationAndRecovery":"Tautan ditutup dan diganti","evidenceRef":%q,"complete":%t}`,
			channel, at(0), evidence, complete)
	}
	channel := map[string]string{"foundation": "email", "data_subjects": "letter", "authority": "statutory_portal", "public": "public_notice"}
	for _, n := range i.Notices {
		to := "incident-notices/" + n.ID + "/send"
		wrong := "public_notice"
		if n.Recipient == "public" {
			wrong = "email"
		}
		want(send("POST", to, dispatch(wrong, value.NewID(), true), "", "", ""), 422, "body.channel", nil)
		first := value.NewID()
		want(send("POST", to, dispatch(channel[n.Recipient], first, false), "", "", ""), 200, `"status":"partial"`, nil)
		want(send("POST", to, dispatch(channel[n.Recipient], first, true), "", "", ""), 422, "body.evidenceRef", nil)
		// A partial delivery still blocks closing.
		want(send("PATCH", path, `{"status":"closed"}`, `"4"`, "", ""), 409, "invalid-transition", nil)
		want(send("POST", to, dispatch(channel[n.Recipient], value.NewID(), true), "", "", ""), 200, `"status":"sent"`, nil)
		want(send("POST", to, dispatch(channel[n.Recipient], value.NewID(), true), "", "", ""), 409, "already-sent", nil)
	}
	want(send("PATCH", path, `{"status":"closed"}`, `"4"`, "", ""), 200, `"status":"closed"`, &i)
	check()
	want(send("PATCH", path, `{"severity":"minor"}`, `"5"`, "", ""), 409, "invalid-transition", nil)
	want(send("POST", "incident-notices/"+value.NewID().String()+"/send", dispatch("email", value.NewID(), true), "", "", ""), 404, "not-found", nil)

	critical, err := svc.CriticalIncidents(tenancy.WithConsole(ctx), foundation, value.DayOf(now), value.DayOf(now))
	if err != nil || len(critical) != 1 || critical[0].ResolvedAt == nil {
		t.Fatalf("critical incidents: %+v %v", critical, err)
	}
	var versions int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM privacy.incident_version WHERE incident_id=$1", i.ID).Scan(&versions); err != nil || versions != 5 {
		t.Fatalf("%d versions kept, %v", versions, err)
	}

	// Listing: newest detection first, filtered and paged.
	want(send("POST", "incidents", report(unit, at(-5), summary, ""), "", "", ""), 201, "", nil)
	var page struct {
		Items      []incident `json:"items"`
		NextCursor string     `json:"nextCursor"`
	}
	want(send("GET", "incidents?limit=1", "", "", "", ""), 200, i.ID, &page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("first page: %+v", page)
	}
	cursor := page.NextCursor
	page.NextCursor = ""
	want(send("GET", "incidents?limit=1&cursor="+cursor, "", "", "", ""), 200, `"status":"open"`, &page)
	if len(page.Items) != 1 || page.Items[0].ID == i.ID || page.NextCursor != "" {
		t.Fatalf("second page: %+v", page)
	}
	want(send("GET", "incidents?status=closed", "", "", "", ""), 200, i.ID, &page)
	if len(page.Items) != 1 {
		t.Fatalf("closed incidents: %+v", page.Items)
	}
	want(send("GET", "incidents?cursor="+value.NewID().String(), "", "", "", ""), 422, "query.cursor", nil)

	// The trail has every write and never the free text.
	var entries, leaked int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE e::text LIKE '%Berkas ekspor%') FROM audit.entry e WHERE action LIKE 'privacy.incident%'`).Scan(&entries, &leaked); err != nil {
		t.Fatal(err)
	}
	// Two creates, controller awareness, public notice, contained, closed, and two dispatches for each of four notices.
	if entries != 14 || leaked != 0 {
		t.Fatalf("audit entries %d, with free text %d", entries, leaked)
	}
	if _, err := d.Owner.Exec(ctx, "DELETE FROM privacy.incident_notice_attempt"); err == nil {
		t.Fatal("notice attempts can be deleted")
	}
}
