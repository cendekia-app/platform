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

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestConsoleStructure proves spec 0004 AC-001 to AC-006 and FR-027 on the console login.
func TestConsoleStructure(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, org.Module)
	migrate(t, d.OwnerURL, mods)
	staff, outsider, principal := value.NewID(), value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", staff); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.DBMaxConns = 2
	var h http.Handler
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := tenancy.WithSubject(r.Context(), staff.String())
			switch r.Header.Get("X-Test-As") {
			case "operator":
			case "principal":
				c = tenancy.WithSubject(r.Context(), principal.String())
			case "outsider":
				c = tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), outsider.String()))
			default:
				c = tenancy.WithConsoleIdentity(c)
			}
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

	type record struct {
		ID            string  `json:"id"`
		Name          string  `json:"name"`
		InstitutionID string  `json:"institutionId"`
		NPSN          *string `json:"npsn"`
		Version       int32   `json:"version"`
	}
	type list struct {
		Items      []record `json:"items"`
		NextCursor string   `json:"nextCursor"`
	}
	keys := 0
	school := ""
	send := func(method, path, body, version, key, as string) *httptest.ResponseRecorder {
		if !strings.HasPrefix(path, "/") {
			path = "/org/console/" + path
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1"+path, strings.NewReader(body))
		if as == "principal" {
			req.Header.Set(tenancy.Header, school)
		}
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
	call := func(method, path, body, version string) *httptest.ResponseRecorder {
		keys++
		return send(method, path, body, version, fmt.Sprintf("key-%d", keys), "")
	}
	want := func(w *httptest.ResponseRecorder, status int, contains string) record {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %s, got %d %s", status, contains, w.Code, w.Body)
		}
		var r record
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	pageOf := func(path string) list {
		t.Helper()
		w := call("GET", path, "", "")
		var l list
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &l) != nil {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return l
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := d.Owner.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// AC-006: only a console member with a console identity.
	for _, as := range []string{"operator", "outsider"} {
		want(send("GET", "foundations", "", "", "x", as), 403, "forbidden")
		want(send("POST", "foundations", `{"name":"Yayasan"}`, "", "x", as), 403, "forbidden")
	}

	// AC-001: the tree, and a retry that returns the first answer.
	f := want(call("POST", "foundations", `{"name":" Yayasan 100% Contoh "}`, ""), 201, `"version":1`)
	if f.Name != "Yayasan 100% Contoh" {
		t.Fatalf("name kept its spaces: %q", f.Name)
	}
	retry := send("POST", "foundations", `{"name":"Yayasan 100% Contoh"}`, "", "key-1", "")
	if again := want(retry, 201, f.ID); again.ID != f.ID || retry.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("retry created a second foundation")
	}
	want(send("POST", "foundations", `{"name":"Lain"}`, "", "key-1", ""), 422, "idempotency-key-reused")
	want(call("POST", "foundations", `{"name":"   "}`, ""), 422, "body.name")
	other := want(call("POST", "foundations", `{"name":"Yayasan Kedua"}`, ""), 201, "")
	if l := pageOf("foundations?limit=1"); len(l.Items) != 1 || l.Items[0].ID != f.ID || len(pageOf("foundations?limit=1&cursor="+l.NextCursor).Items) != 1 {
		t.Fatalf("foundation pages: %+v", l)
	}
	if l := pageOf("foundations?q=0%25"); len(l.Items) != 1 || l.Items[0].ID != f.ID {
		t.Fatalf("search treats %% as a wildcard: %+v", l)
	}
	want(call("GET", "foundations?cursor="+value.NewID().String(), "", ""), 422, "query.cursor")
	want(call("GET", "foundations/"+value.NewID().String(), "", ""), 404, "not-found")

	inst := func(foundation, name string) record {
		t.Helper()
		return want(call("POST", "institutions", fmt.Sprintf(`{"foundationId":"%s","name":"%s"}`, foundation, name), ""), 201, foundation)
	}
	first, second, foreign := inst(f.ID, "Lembaga A"), inst(f.ID, "Lembaga B"), inst(other.ID, "Lembaga C")
	want(call("POST", "institutions", fmt.Sprintf(`{"foundationId":"%s","name":"X"}`, value.NewID()), ""), 422, "body.foundationId")
	if l := pageOf("institutions?foundationId=" + f.ID); len(l.Items) != 2 {
		t.Fatalf("institutions: %+v", l)
	}

	check := func(namespace, unitType, on string) string {
		return fmt.Sprintf(`{"namespace":"%s","evidenceRef":"%s","checkedOn":"%s","registryUnitType":"%s"}`, namespace, value.NewID(), on, unitType)
	}
	unit := func(level, numbers string, checks ...string) string {
		return fmt.Sprintf(`{"institutionId":"%s","name":"Sekolah %s","level":"%s",%s,"identifierChecks":[%s]}`, first.ID, level, level, numbers, strings.Join(checks, ","))
	}
	const day = "2027-01-04"
	want(call("POST", "units", unit("tk", `"npsn":"20212345"`, check("npsn", "Taman Kanak-Kanak", day)), ""), 201, `"timeZone":"Asia/Jakarta"`)
	want(call("POST", "units", unit("mi", `"npsn":"20212346","nsm":"111232010001"`, check("npsn", "MI", day), check("nsm", "Madrasah Ibtidaiyah", day)), ""), 201, "111232010001")
	mts := want(call("POST", "units", unit("mts", `"nsm":"121232010001"`, check("nsm", "MTs", day)), ""), 201, `"version":1`)
	if l := pageOf("units?foundationId=" + f.ID); len(l.Items) != 3 || l.Items[0].Name != "Sekolah tk" || l.Items[2].ID != mts.ID {
		t.Fatalf("units: %+v", l)
	}
	l := pageOf("units?limit=2&foundationId=" + f.ID)
	if rest := pageOf("units?foundationId=" + f.ID + "&cursor=" + l.NextCursor); len(l.Items) != 2 || len(rest.Items) != 1 || rest.Items[0].ID != mts.ID {
		t.Fatalf("second page of units: %+v", rest)
	}
	if n := count("SELECT count(*) FROM org.outbox WHERE name='org.unit_created'"); n != 3 {
		t.Fatalf("%d unit_created events, want 3", n)
	}

	// AC-002, AC-003 and FR-027: refused numbers store nothing.
	for body, field := range map[string]string{
		unit("sd", `"npsn":"1234567"`, check("npsn", "SD", day)):                "npsn",
		unit("mi", `"nsm":"12345678901"`, check("nsm", "MI", day)):              "nsm",
		unit("kampus", `"npsn":"20212399"`, check("npsn", "SD", day)):           "level",
		unit("sd", `"npsn":"20212399"`, check("npsn", "SMP", day)):              "registryUnitType",
		unit("sd", `"npsn":"20212399"`, check("npsn", "SD", "2027-01-05")):      "checkedOn",
		unit("mi", `"npsn":"20212399"`, check("nsm", "MI", day)):                "identifierChecks",
		fmt.Sprintf(`{"institutionId":"%s","name":"X","level":"sd"}`, first.ID): "validation-failed",
	} {
		want(call("POST", "units", body, ""), 422, field)
	}
	want(call("POST", "units", unit("sd", `"npsn":"20212345"`, check("npsn", "SD", day)), ""), 409, "school-number-taken")
	if n := count("SELECT count(*) FROM org.unit"); n != 3 {
		t.Fatalf("a refused unit was stored: %d units", n)
	}

	// AC-005 and FR-007: edits name the current version and never change the level.
	item := "units/" + mts.ID
	want(call("PATCH", item, `{"name":"MTs Contoh"}`, ""), 428, "precondition-required")
	want(call("PATCH", item, `{"level":"ma"}`, `"1"`), 422, "validation-failed")
	want(call("PATCH", item, `{"name":"MTs Contoh"}`, `"1"`), 200, `"version":2`)
	want(call("PATCH", item, `{"name":"Lain"}`, `"1"`), 412, `"currentVersion":2`)
	want(call("PATCH", item, `{"nsm":null}`, `"2"`), 422, "npsn")
	want(call("PATCH", item, `{"npsn":"20212347"}`, `"2"`), 422, "identifierChecks")
	want(call("PATCH", item, fmt.Sprintf(`{"npsn":"20212345","identifierChecks":[%s]}`, check("npsn", "MTs", day)), `"2"`), 409, "school-number-taken")
	want(call("PATCH", item, fmt.Sprintf(`{"npsn":"20212347","nsm":null,"identifierChecks":[%s,%s]}`, check("npsn", "MTs", day), check("nsm", "MTs", day)), `"2"`), 200, `"version":3`)
	if n := count("SELECT count(*) FROM org.unit_identifier_history WHERE unit_id=$1 AND actor=$2", mts.ID, staff); n != 3 {
		t.Fatalf("%d history rows, want the first NSM, the new NPSN and the cleared NSM", n)
	}
	if n := count(`SELECT count(*) FROM org.outbox WHERE name='org.unit_identity_changed' AND payload->'changedFields' @> '["npsn","nsm"]'`); n != 1 {
		t.Fatalf("%d identity events with both numbers, want 1", n)
	}
	if _, err := d.Owner.Exec(ctx, "UPDATE org.unit_identifier_history SET current_value=NULL"); err == nil {
		t.Fatal("identifier history was rewritten")
	}

	// AC-004: a unit moves only inside its foundation.
	move := func(institution string) string { return fmt.Sprintf(`{"institutionId":"%s"}`, institution) }
	want(call("POST", item+"/move", move(foreign.ID), `"3"`), 422, "unit-move-across-foundation")
	want(call("POST", item+"/move", move(value.NewID().String()), `"3"`), 422, "body.institutionId")
	if r := want(call("POST", item+"/move", move(second.ID), `"3"`), 200, `"version":4`); r.InstitutionID != second.ID {
		t.Fatalf("moved to %s", r.InstitutionID)
	}
	if n := count("SELECT count(*) FROM org.outbox WHERE name='org.unit_moved' AND payload->>'fromInstitutionId'=$1", first.ID); n != 1 {
		t.Fatalf("%d unit_moved events, want 1", n)
	}

	want(call("PATCH", "foundations/"+f.ID, `{"name":"Yayasan Baru"}`, `"1"`), 200, `"version":2`)
	want(call("PATCH", "foundations/"+f.ID, `{"name":"Lama"}`, `"1"`), 412, `"currentVersion":2`)
	want(call("PATCH", "institutions/"+first.ID, `{"name":"Lembaga Baru"}`, `"1"`), 200, `"version":2`)

	// FR-025: every change has its entry: 2 foundations, 3 institutions, 3 units, 2 identity edits, 1 move, 2 renames.
	if n := count("SELECT count(*) FROM audit.entry WHERE actor_kind='console' AND actor_subject=$1", staff.String()); n != 13 {
		t.Fatalf("%d audit entries, want 13", n)
	}

	// Spec 0009 FR-004 and FR-012: the console reads every chain, and a principal only the school's own.
	type trail struct {
		Items []struct {
			ID, Action, UnitID, SourceIP string
			Seq                          int64
			Changes                      []map[string]any
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	read := func(path, as string) trail {
		t.Helper()
		w := send("GET", path, "", "", "x", as)
		var l trail
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &l) != nil {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return l
	}
	all := read("/audit/console/entries?limit=10", "")
	if len(all.Items) != 10 || all.Items[0].Action != "org.institution.update" || len(read("/audit/console/entries?limit=10&cursor="+all.NextCursor, "").Items) != 3 {
		t.Fatalf("platform pages: %+v", all)
	}
	if l := read("/audit/console/entries?unitId="+mts.ID, ""); len(l.Items) != 4 || l.Items[0].Seq != 4 || l.Items[0].Action != "org.unit.move" || l.Items[0].UnitID != mts.ID {
		t.Fatalf("one school's chain: %+v", l)
	}
	if l := read("/audit/console/entries?from=2000-01-01&to=2000-01-31", ""); len(l.Items) != 0 {
		t.Fatalf("entries outside the period: %+v", l)
	}
	want(send("GET", "/audit/console/entries?from=2027-01-02&to=2027-01-01", "", "", "x", ""), 422, "invalid-date-range")
	want(send("GET", "/audit/console/entries", "", "", "x", "operator"), 403, "forbidden")
	// FR-008: the console sees every break the nightly verification found.
	if _, err := d.Owner.Exec(ctx, `INSERT INTO audit.chain_break(id,unit_id,kind,seq,day,detected_at,resolved_at,resolution_note) VALUES
 (uuidv7(),$1,'sequence_gap',2,'2027-01-03','2027-01-04 01:00+07',NULL,NULL),
 (uuidv7(),$1,'digest_missing',NULL,'2027-01-02','2027-01-03 01:00+07','2027-01-03 09:00+07','Berkas dibuat ulang')`, mts.ID); err != nil {
		t.Fatal(err)
	}
	want(send("GET", "/audit/console/chain-breaks?resolved=false", "", "", "x", ""), 200, `"kind":"sequence_gap"`)
	if l := read("/audit/console/chain-breaks?limit=1", ""); len(l.Items) != 1 || len(read("/audit/console/chain-breaks?limit=1&cursor="+l.NextCursor, "").Items) != 1 {
		t.Fatalf("chain breaks: %+v", l)
	}
	want(send("GET", "/audit/console/chain-breaks", "", "", "x", "operator"), 403, "forbidden")
	want(send("GET", "/audit/console/entries", "", "", "x", "outsider"), 403, "forbidden")
	if n := count("SELECT count(*) FROM audit.read_entry WHERE actor_kind='console' AND operation='listPlatformAuditEntries' AND actor_subject=$1", staff.String()); n != 4 {
		t.Fatalf("%d logged console reads, want 4", n)
	}

	school = mts.ID
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership(unit_id,subject) VALUES($1,$2)", mts.ID, principal.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,'principal')", mts.ID, principal.String()); err != nil {
		t.Fatal(err)
	}
	own := read("/audit/entries?action=org.unit_identity.update", "principal")
	if len(own.Items) != 2 || own.Items[0].Seq != 3 {
		t.Fatalf("the school's own entries: %+v", own)
	}
	want(send("GET", "/audit/entries/"+own.Items[0].ID, "", "", "x", "principal"), 200, `"npsn"`)
	want(send("GET", "/audit/entries/"+all.Items[0].ID, "", "", "x", "principal"), 404, "not-found")
	want(send("GET", "/audit/entries?cursor="+all.Items[0].ID, "", "", "x", "principal"), 422, "query.cursor")
	if l := read("/audit/reads", "principal"); len(l.Items) != 3 {
		t.Fatalf("logged reads of the school: %+v", l)
	}
	console, err := pgxpool.New(ctx, d.ConsoleURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(console.Close)
	if _, err := console.Exec(ctx, "SELECT source_ip FROM audit.entry"); !isPrivilegeError(err) {
		t.Fatalf("the console login may read where school staff connected from: %v", err)
	}
}
