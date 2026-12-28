//go:build integration

package integration

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

// 2027-01-10 10:00 WIB.
var entitlementToday = time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC)

func (fx *entitlementFixture) agreement(start, end string) value.ID {
	fx.t.Helper()
	body := fmt.Sprintf(`{"foundationId":"%s","reference":"PKS/CDK/2026/001","planCode":"pilot","studentQuota":1000,"startsOn":"%s","endsOn":"%s"}`, fx.f, start, end)
	return fx.created(fx.console("POST", "/console/agreements", body, value.NewID().String(), ""))
}

func (fx *entitlementFixture) created(w *httptest.ResponseRecorder) value.ID {
	fx.t.Helper()
	if w.Code != 201 {
		fx.t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var out struct{ ID value.ID }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		fx.t.Fatal(err)
	}
	return out.ID
}

func (fx *entitlementFixture) activate(agreement, unit value.ID, module, start, end string) *httptest.ResponseRecorder {
	fx.t.Helper()
	body := fmt.Sprintf(`{"unitId":"%s","module":"%s","startsOn":"%s","endsOn":"%s"}`, unit, module, start, end)
	return fx.console("POST", "/console/agreements/"+agreement.String()+"/activations", body, value.NewID().String(), "")
}

func (fx *entitlementFixture) count(query string, args ...any) int {
	fx.t.Helper()
	var n int
	if err := fx.d.Owner.QueryRow(fx.ctx, query, args...).Scan(&n); err != nil {
		fx.t.Fatal(err)
	}
	return n
}

func (fx *entitlementFixture) exec(query string, args ...any) {
	fx.t.Helper()
	if _, err := fx.d.Owner.Exec(fx.ctx, query, args...); err != nil {
		fx.t.Fatal(err)
	}
}

func (fx *entitlementFixture) notices() error {
	return entitlement.RunNotices(fx.ctx, fx.d.ConsoleURL, fx.clock)
}

func (fx *entitlementFixture) clearSavings(unit value.ID, reviewBy string) {
	fx.t.Helper()
	fx.exec(`UPDATE org.unit SET regency = 'Kota Contoh' WHERE id = $1`, unit)
	fx.exec(`INSERT INTO finance.regional_check(unit_id, id, checked_on, review_by, region, authority, scope, outcome, sources, recorded_by, submission_key)
		VALUES ($1, $2, '2027-01-05', $3, 'Kota Contoh', 'Dinas Contoh', 'school_held_voluntary_savings', 'no_ban_found', 'Contoh sumber untuk data uji saja', $4, $5)`,
		unit, value.NewID(), reviewBy, fx.actor, value.NewID().String())
}

const (
	activatedEvents = `SELECT count(*) FROM entitlement.outbox WHERE name = 'entitlement.module_activated' AND payload->>'activation_id' = $1`
	lapsedEvents    = `SELECT count(*) FROM entitlement.outbox WHERE name = 'entitlement.module_lapsed' AND payload->>'activation_id' = $1`
)

// AC-015: activation and lapse are published once, with the V1 payloads.
func TestEntitlementNotices(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	ag := fx.agreement("2026-12-15", "2027-12-14")

	// An activation that starts today is published at creation (FR-016).
	today := fx.created(fx.activate(ag, fx.u1, "core", "2027-01-10", "2027-03-31"))
	if n := fx.count(activatedEvents, today.String()); n != 1 {
		t.Fatalf("activated events at creation = %d, want 1", n)
	}
	var payload string
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT payload::text FROM entitlement.outbox WHERE name = 'entitlement.module_activated'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{fx.u1.String(), fx.f.String(), today.String(), `"module": "core"`, `"starts_on": "2027-01-10"`, `"ends_on": "2027-03-31"`} {
		if !strings.Contains(payload, want) {
			t.Fatalf("activated payload misses %s: %s", want, payload)
		}
	}
	renewal := fx.created(fx.activate(ag, fx.u1, "core", "2027-04-01", "2027-06-30"))
	if n := fx.count(activatedEvents, renewal.String()); n != 0 {
		t.Fatalf("future activation published early: %d", n)
	}

	// After both ended, only the last one lapsed: the first was followed.
	fx.clock.T = time.Date(2027, 7, 1, 3, 0, 0, 0, time.UTC)
	for range 2 {
		if err := fx.notices(); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := fx.count(lapsedEvents, today.String()), fx.count(lapsedEvents, renewal.String()); a != 0 || b != 1 {
		t.Fatalf("lapse events = %d followed, %d last; want 0 and 1", a, b)
	}
	if n := fx.count(activatedEvents, renewal.String()); n != 1 {
		t.Fatalf("renewal activated events = %d, want 1", n)
	}
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT payload::text FROM entitlement.outbox WHERE name = 'entitlement.module_lapsed'`).Scan(&payload); err != nil || !strings.Contains(payload, `"ended_on": "2027-06-30"`) {
		t.Fatalf("lapsed payload: %s %v", payload, err)
	}

	// An extended activation lapses again when its new end passes.
	if w := fx.console("PATCH", "/console/activations/"+renewal.String(), `{"endsOn":"2027-09-30"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("extend: %d %s", w.Code, w.Body)
	}
	fx.clock.T = time.Date(2027, 10, 1, 3, 0, 0, 0, time.UTC)
	for range 2 {
		if err := fx.notices(); err != nil {
			t.Fatal(err)
		}
	}
	if n := fx.count(lapsedEvents, renewal.String()); n != 2 {
		t.Fatalf("lapse events after extension = %d, want 2", n)
	}
}

// One activation that cannot be published must not hold back the others.
func TestEntitlementNoticesContinueAfterAFailure(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	ag := fx.agreement("2026-12-15", "2027-12-14")
	first := fx.created(fx.activate(ag, fx.u1, "core", "2027-02-01", "2027-03-31"))
	second := fx.created(fx.activate(ag, fx.u2, "core", "2027-02-02", "2027-03-31"))
	fx.exec(fmt.Sprintf(`CREATE FUNCTION entitlement.test_refuse() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF NEW.payload->>'activation_id' = '%s' THEN RAISE EXCEPTION 'synthetic'; END IF; RETURN NEW; END $$`, first))
	fx.exec(`CREATE TRIGGER test_refuse BEFORE INSERT ON entitlement.outbox FOR EACH ROW EXECUTE FUNCTION entitlement.test_refuse()`)
	fx.clock.T = time.Date(2027, 2, 2, 3, 0, 0, 0, time.UTC)
	if err := fx.notices(); err == nil {
		t.Fatal("failure not reported")
	}
	if n := fx.count(activatedEvents, second.String()); n != 1 {
		t.Fatalf("second activation published %d times, want 1", n)
	}
}

// AC-004, AC-005, AC-006: refused activations, and nothing written.
func TestEntitlementActivationRefusals(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	ag := fx.agreement("2026-12-15", "2027-12-14")
	otherUnit := value.NewID()
	seedOrgUnits(t, fx.d.Owner, value.NewID(), otherUnit)

	// AC-005: finance from the day core starts, not before.
	fx.created(fx.activate(ag, fx.u1, "core", "2027-01-11", "2027-12-14"))
	if w := fx.activate(ag, fx.u1, "finance", "2027-01-04", "2027-06-30"); w.Code != 422 || !strings.Contains(w.Body.String(), "core-required") {
		t.Fatalf("AC-005 before core: %d %s", w.Code, w.Body)
	}
	activations := `SELECT count(*) FROM entitlement.activation`
	audits := `SELECT count(*) FROM audit.entry WHERE action LIKE 'entitlement.activation.%'`
	before, audited := fx.count(activations), fx.count(audits)

	// AC-006: finance without the regional check.
	if w := fx.activate(ag, fx.u1, "finance", "2027-01-11", "2027-06-30"); w.Code != 409 || !strings.Contains(w.Body.String(), "savings-not-cleared") {
		t.Fatalf("AC-006: %d %s", w.Code, w.Body)
	}
	for _, tc := range []struct {
		unit                        value.ID
		module, start, end, problem string
	}{
		{otherUnit, "core", "2027-01-11", "2027-06-30", "unit-not-in-foundation"},
		{fx.u1, "canteenx", "2027-01-11", "2027-06-30", "unknown-module"},
		{fx.u2, "core", "2026-12-01", "2027-01-01", "dates-outside-agreement"},
		{fx.u2, "core", "2027-06-30", "2027-01-11", "invalid-date-range"},
		{fx.u1, "core", "2027-02-01", "2027-03-01", "activation-overlap"},
	} {
		if w := fx.activate(ag, tc.unit, tc.module, tc.start, tc.end); w.Code != 422 || !strings.Contains(w.Body.String(), tc.problem) {
			t.Fatalf("AC-004 %s: %d %s", tc.problem, w.Code, w.Body)
		}
	}
	if got, gotAudit := fx.count(activations), fx.count(audits); got != before || gotAudit != audited {
		t.Fatalf("refusals wrote %d activations and %d audit entries", got-before, gotAudit-audited)
	}
	fx.clearSavings(fx.u1, "2030-01-01")
	fx.created(fx.activate(ag, fx.u1, "finance", "2027-01-11", "2027-06-30"))
}

// AC-007: a missing version is 428, a stale one 412, and simultaneous finance activations give one record.
func TestEntitlementActivationConcurrency(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	ag := fx.agreement("2026-12-15", "2027-12-14")
	core := fx.created(fx.activate(ag, fx.u1, "core", "2026-12-15", "2027-12-14"))
	path := "/console/activations/" + core.String()
	if w := fx.console("PATCH", path, `{"endsOn":"2027-12-01"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("first edit: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", path, `{"endsOn":"2027-11-01"}`, "", `"1"`); w.Code != 412 || !strings.Contains(w.Body.String(), `"currentVersion":2`) {
		t.Fatalf("stale: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", path, `{"endsOn":"2027-11-01"}`, "", ""); w.Code != 428 {
		t.Fatalf("without If-Match: %d %s", w.Code, w.Body)
	}
	fx.clearSavings(fx.u1, "2030-01-01")
	var wg sync.WaitGroup
	codes, bodies := make([]int, 2), make([]string, 2)
	for i := range 2 {
		wg.Go(func() {
			w := fx.activate(ag, fx.u1, "finance", "2027-01-11", "2027-06-30")
			codes[i], bodies[i] = w.Code, w.Body.String()
		})
	}
	wg.Wait()
	if codes[0] > codes[1] {
		codes[0], codes[1], bodies[1] = codes[1], codes[0], bodies[0]
	}
	if codes[0] != 201 || codes[1] != 422 || !strings.Contains(bodies[1], "activation-overlap") {
		t.Fatalf("race: %v %v", codes, bodies)
	}
}

// AC-008: ending an activation yesterday refuses writes from midnight WIB.
// Moving a start runs the module's guard again (FR-005).
func TestEntitlementActivationDateEdits(t *testing.T) {
	t.Parallel()
	// 2027-01-09 23:00 WIB.
	fx := newEntitlementFixture(t, time.Date(2027, 1, 9, 16, 0, 0, 0, time.UTC))
	ag := fx.agreement("2026-12-15", "2027-12-14")
	core := fx.created(fx.activate(ag, fx.u1, "core", "2026-12-15", "2027-12-14"))
	fx.clearSavings(fx.u1, "2027-03-01")
	finance := fx.created(fx.activate(ag, fx.u1, "finance", "2027-02-01", "2027-06-30"))
	if w := fx.console("PATCH", "/console/activations/"+finance.String(), `{"startsOn":"2027-04-01"}`, "", `"1"`); w.Code != 409 || !strings.Contains(w.Body.String(), "savings-not-cleared") {
		t.Fatalf("start after the check lapses: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", "/console/activations/"+finance.String(), `{"startsOn":"2027-02-15"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("start within clearance: %d %s", w.Code, w.Body)
	}
	fx.exec(`DELETE FROM entitlement.activation WHERE id = $1`, finance)

	scope := tenancy.With(fx.ctx, tenancy.Scope{Unit: fx.u1, Foundation: fx.f, Write: true})
	fx.clock.T = time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC)
	if w := fx.console("PATCH", "/console/activations/"+core.String(), `{"endsOn":"2027-01-09"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("end yesterday: %d %s", w.Code, w.Body)
	}
	fx.clock.T = time.Date(2027, 1, 9, 17, 0, 0, 0, time.UTC) // 2027-01-10 00:00 WIB
	if err := fx.entService.CheckStudentQuota(scope, 1, 1, value.Today(fx.clock)); !errors.Is(err, entitlement.ErrModuleReadOnly) {
		t.Fatalf("write at midnight = %v, want ErrModuleReadOnly", err)
	}
}

// AC-001, AC-016, AC-028: replays, audit values, atomic audit and plan codes.
func TestEntitlementAuditAndReplay(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	body := fmt.Sprintf(`{"foundationId":"%s","reference":"PKS/CDK/2026/001","planCode":"pilot","studentQuota":1000,"startsOn":"2026-12-15","endsOn":"2027-12-14"}`, fx.f)
	first := fx.console("POST", "/console/agreements", body, "ag-1", "")
	ag := fx.created(first)
	again := fx.console("POST", "/console/agreements", body, "ag-1", "")
	if again.Code != 201 || again.Header().Get("Idempotent-Replayed") != "true" || again.Body.String() != first.Body.String() {
		t.Fatalf("replay: %d %s", again.Code, again.Body)
	}
	other := strings.Replace(body, "1000", "500", 1)
	if w := fx.console("POST", "/console/agreements", other, "ag-1", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "idempotency-key-reused") || strings.Contains(w.Body.String(), "entitlement:") {
		t.Fatalf("reuse: %d %s", w.Code, w.Body)
	}
	var changes string
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT changes::text FROM audit.entry WHERE action = 'entitlement.agreement.create' AND target_id = $1`, ag).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PKS/CDK/2026/001", "pilot", "1000", "2026-12-15", "2027-12-14"} {
		if !strings.Contains(changes, want) {
			t.Fatalf("audit misses %s: %s", want, changes)
		}
	}

	// AC-028: update with an unknown plan changes and records nothing; a known one succeeds.
	updates := `SELECT count(*) FROM audit.entry WHERE action = 'entitlement.agreement.update'`
	path := "/console/agreements/" + ag.String()
	if w := fx.console("PATCH", path, `{"planCode":"premium_x"}`, "", `"1"`); w.Code != 422 || !strings.Contains(w.Body.String(), "unknown-plan") {
		t.Fatalf("unknown plan update: %d %s", w.Code, w.Body)
	}
	if n, v := fx.count(updates), fx.count(`SELECT version FROM entitlement.agreement WHERE id = $1`, ag); n != 0 || v != 1 {
		t.Fatalf("refused update wrote %d entries, version %d", n, v)
	}
	if w := fx.console("PATCH", path, `{"planCode":"standard_2027"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("known plan update: %d %s", w.Code, w.Body)
	}

	// A note-only change is recorded, with the free text redacted.
	if w := fx.console("PATCH", path, `{"note":"catatan sintetis"}`, "", `"2"`); w.Code != 200 {
		t.Fatalf("note update: %d %s", w.Code, w.Body)
	}
	if n := fx.count(`SELECT count(*) FROM audit.entry WHERE action = 'entitlement.agreement.update' AND target_id = $1 AND changes::text LIKE '%"note"%' AND changes::text NOT LIKE '%sintetis%'`, ag); n != 1 {
		t.Fatalf("note change entries = %d, want 1", n)
	}

	// AC-016: extending is in the unit's chain; a failed audit write leaves neither.
	core := fx.created(fx.activate(ag, fx.u1, "core", "2026-12-15", "2027-06-30"))
	fx.exec(`CREATE FUNCTION audit.test_refuse() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF NEW.action = 'entitlement.activation.update' THEN RAISE EXCEPTION 'synthetic'; END IF; RETURN NEW; END $$`)
	fx.exec(`CREATE TRIGGER test_refuse BEFORE INSERT ON audit.entry FOR EACH ROW EXECUTE FUNCTION audit.test_refuse()`)
	edit := "/console/activations/" + core.String()
	if w := fx.console("PATCH", edit, `{"endsOn":"2027-12-14"}`, "", `"1"`); w.Code != 503 || strings.Contains(w.Body.String(), "synthetic") {
		t.Fatalf("failed audit: %d %s", w.Code, w.Body)
	}
	if n := fx.count(`SELECT count(*) FROM entitlement.activation WHERE id = $1 AND ends_on = '2027-06-30' AND version = 1`, core); n != 1 {
		t.Fatal("activation changed without its audit entry")
	}
	fx.exec(`DROP TRIGGER test_refuse ON audit.entry`)
	if w := fx.console("PATCH", edit, `{"endsOn":"2027-12-14"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("extend: %d %s", w.Code, w.Body)
	}
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT changes::text FROM audit.entry WHERE unit_id = $1 AND actor_kind = 'console' AND action = 'entitlement.activation.update' AND target_id = $2`, fx.u1, core).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(changes, "2027-06-30") || !strings.Contains(changes, "2027-12-14") {
		t.Fatalf("audit changes: %s", changes)
	}
}

// AC-017: school roles cannot run console operations or write activations.
func TestEntitlementSchoolRolesAreRefused(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	ag := fx.agreement("2026-12-15", "2027-12-14")
	for _, role := range []string{"principal", "operator"} {
		for _, tc := range []struct{ method, path, body string }{
			{"POST", "/console/agreements/" + ag.String() + "/activations", fmt.Sprintf(`{"unitId":"%s","module":"core","startsOn":"2027-01-11","endsOn":"2027-06-30"}`, fx.u1)},
			{"PATCH", "/console/agreements/" + ag.String(), `{"studentQuota":5}`},
			{"POST", "/console/flag-values", `{"key":"finance.teller_deposit","enabled":true,"reason":"synthetic"}`},
		} {
			req := httptest.NewRequestWithContext(fx.ctx, tc.method, "/api/v1/entitlement"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-Test-Role", role)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", value.NewID().String())
			req.Header.Set("If-Match", `"1"`)
			w := httptest.NewRecorder()
			fx.handler.ServeHTTP(w, req)
			if w.Code != 403 {
				t.Fatalf("%s %s %s: %d %s", role, tc.method, tc.path, w.Code, w.Body)
			}
		}
	}
	err := fx.asApp(fx.u1, `INSERT INTO entitlement.activation(id, agreement_id, unit_id, module, starts_on, ends_on, created_by)
		VALUES ($1, $2, $3, 'core', '2027-01-11', '2027-06-30', 'synthetic')`, value.NewID(), ag, fx.u1)
	if err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatalf("tenant insert = %v, want insufficient privilege", err)
	}
}

// AC-018, AC-019, AC-020: flag history by every path, newest first, and paged flag lists.
func TestEntitlementFlagHistoryAndPaging(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, entitlementToday)
	create := func(unit, reason string) value.ID {
		t.Helper()
		return fx.created(fx.console("POST", "/console/flag-values", fmt.Sprintf(`{"key":"finance.teller_deposit",%s"enabled":true,"reason":"%s"}`, unit, reason), value.NewID().String(), ""))
	}
	u1 := create(fmt.Sprintf(`"unitId":"%s",`, fx.u1), "uji coba unit TK")
	if n := fx.count(`SELECT count(*) FROM flag.feature_flag_change WHERE unit_id = $1 AND old_enabled IS NULL AND new_enabled AND actor = $2 AND reason = 'uji coba unit TK'`, fx.u1, fx.actor.String()); n != 1 {
		t.Fatalf("console history rows = %d", n)
	}
	fx.exec(`UPDATE flag.feature_flags SET enabled = false WHERE unit_id = $1`, fx.u1)
	if n := fx.count(`SELECT count(*) FROM flag.feature_flag_change WHERE unit_id = $1 AND NOT new_enabled AND actor LIKE 'sql:%' AND reason = 'direct SQL'`, fx.u1); n != 1 {
		t.Fatalf("direct SQL history rows = %d", n)
	}
	create(fmt.Sprintf(`"unitId":"%s",`, fx.u2), "uji coba unit lain")
	if w := fx.console("PATCH", "/console/flag-values/"+u1.String(), `{"enabled":true,"reason":"nyalakan lagi"}`, "", `"2"`); w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}

	type page struct {
		Items []struct {
			Key, Reason string
			UnitID      *value.ID
		}
		NextCursor string
	}
	walk := func(get func(string) *httptest.ResponseRecorder, path string) []string {
		t.Helper()
		var seen []string
		cursor := ""
		for range 200 {
			w := get(path + cursor)
			var p page
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil {
				t.Fatalf("%s: %d %s", path+cursor, w.Code, w.Body)
			}
			for _, i := range p.Items {
				seen = append(seen, i.Key+"|"+i.Reason)
			}
			if p.NextCursor == "" {
				return seen
			}
			cursor = "&cursor=" + p.NextCursor
		}
		t.Fatalf("%s never ends", path)
		return nil
	}
	console := func(path string) *httptest.ResponseRecorder { return fx.console("GET", path, "", "", "") }
	history := "/console/flag-changes?key=finance.teller_deposit&unitId=" + fx.u1.String()
	want := "finance.teller_deposit|nyalakan lagi,finance.teller_deposit|direct SQL,finance.teller_deposit|uji coba unit TK"
	if got := strings.Join(walk(console, history), ","); got != want {
		t.Fatalf("newest first: %s", got)
	}
	if got := strings.Join(walk(console, history+"&limit=1"), ","); got != want {
		t.Fatalf("paged history: %s", got)
	}
	unit := func(path string) *httptest.ResponseRecorder { return fx.unit("GET", path, fx.u1) }
	for _, list := range []struct {
		get  func(string) *httptest.ResponseRecorder
		path string
	}{{console, "/console/flags?"}, {unit, "/flags?"}} {
		all := strings.Join(walk(list.get, list.path+"limit=200"), ",")
		if one := strings.Join(walk(list.get, list.path+"limit=1"), ","); one != all || !strings.Contains(all, ",") {
			t.Fatalf("%s paged %q, whole %q", list.path, one, all)
		}
	}
	if w := console("/console/flags?cursor=a"); w.Code != 400 {
		t.Fatalf("bad cursor: %d %s", w.Code, w.Body)
	}

	// Removing: twice is already-removed, an unknown ID is not found (A9).
	remove := func(id value.ID) *httptest.ResponseRecorder {
		return fx.console("POST", "/console/flag-values/"+id.String()+"/remove", `{"reason":"selesai diuji"}`, "", "")
	}
	if w := remove(u1); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	if w := remove(u1); w.Code != 409 || !strings.Contains(w.Body.String(), "already-removed") {
		t.Fatalf("remove twice: %d %s", w.Code, w.Body)
	}
	if w := remove(value.NewID()); w.Code != 404 {
		t.Fatalf("remove unknown: %d %s", w.Code, w.Body)
	}
	// Only the trigger writes history, and the application role reads none (A16).
	for _, role := range []struct{ url, query string }{
		{fx.d.AppURL, `SELECT count(*) FROM flag.feature_flag_change`},
		{fx.d.ConsoleURL, `INSERT INTO flag.feature_flag_change(key, actor, reason, value_id) VALUES ('finance.day_close', 'x', 'forged', uuidv7())`},
	} {
		pool, err := db.OpenPool(fx.ctx, role.url, "flag", 1)
		if err != nil {
			t.Fatal(err)
		}
		_, err = pool.Exec(fx.ctx, role.query)
		pool.Close()
		if err == nil || !strings.Contains(err.Error(), "42501") {
			t.Fatalf("%s = %v, want insufficient privilege", role.query, err)
		}
	}

	// AC-019: one global value per flag, audited in the platform chain.
	create("", "nilai dasar")
	if w := fx.console("POST", "/console/flag-values", `{"key":"finance.teller_deposit","enabled":false,"reason":"nilai kedua"}`, "second-global", ""); w.Code != 409 || !strings.Contains(w.Body.String(), "flag-value-exists") {
		t.Fatalf("second global: %d %s", w.Code, w.Body)
	}
	if n := fx.count(`SELECT count(*) FROM audit.entry WHERE unit_id = $1 AND action = 'entitlement.flag.update'`, value.ID{}); n != 1 {
		t.Fatalf("platform flag audit entries = %d, want 1", n)
	}
}

// asApp runs one statement as the application role in the unit's tenant scope.
func (fx *entitlementFixture) asApp(unit value.ID, query string, args ...any) error {
	fx.t.Helper()
	pool, err := db.OpenPool(fx.ctx, fx.d.AppURL, "entitlement", 1)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer pool.Close()
	ctx := tenancy.With(fx.ctx, tenancy.Scope{Unit: unit, Foundation: fx.f, Write: true})
	return db.InTenantBatch(ctx, pool, func(b *pgx.Batch) { b.Queue(query, args...) })
}
