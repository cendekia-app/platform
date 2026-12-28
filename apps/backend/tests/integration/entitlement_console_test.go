//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

type entitlementFixture struct {
	t          *testing.T
	ctx        context.Context
	d          *testpg.Database
	f, u1, u2  value.ID
	actor      value.ID
	clock      *value.FixedClock
	handler    http.Handler
	entService entitlement.Service
}

func newEntitlementFixture(t *testing.T, today time.Time) *entitlementFixture {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	f, u1, u2, actor := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u1, u2)
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.console_member(account_id, created_by) VALUES ($1, $1)`, actor); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership(unit_id, subject, read_only) VALUES ($1, 'operator', false), ($2, 'operator', false)`, u1, u2); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id, subject, role) VALUES ($1, 'operator', 'operator'), ($2, 'operator', 'operator')`, u1, u2); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership(unit_id, subject, read_only) VALUES ($1, 'principal', false)`, u1); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id, subject, role) VALUES ($1, 'principal', 'principal')`, u1); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `
		INSERT INTO billing.plan(id, code, name, term, rate_per_student_month, term_multiplier_bp, unit_floor_month, onboarding_fee, active, version, created_by)
		VALUES ($1, 'pilot', 'Paket Uji Coba', 'semester', 5000, 10000, 0, 0, true, 1, 'test'),
		       ($2, 'standard_2027', 'Paket Standar', 'one_year', 6000, 9000, 0, 0, true, 1, 'test')`,
		value.NewID(), value.NewID()); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.ClerkSecretKey = "sk_test_synthetic"
	cfg.DBMaxConns = 4
	clock := &value.FixedClock{T: today}
	authMW := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := r.Context()
			switch r.Header.Get("X-Test-Role") {
			case "console":
				c = tenancy.WithConsoleIdentity(tenancy.WithSubject(c, actor.String()))
			case "operator":
				c = tenancy.WithSubject(c, "operator")
			case "principal":
				c = tenancy.WithSubject(c, "principal")
			}
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	var h http.Handler
	var svc entitlement.Service
	a := fx.New(fx.NopLogger,
		app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)),
		modules.All,
		app.OnFirstUse, app.Handler(&h),
		fx.Populate(&svc),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: authMW}),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
	)
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })
	return &entitlementFixture{t: t, ctx: ctx, d: d, f: f, u1: u1, u2: u2, actor: actor, clock: clock, handler: h, entService: svc}
}

func (fx *entitlementFixture) console(method, path, body, key, ifMatch string) *httptest.ResponseRecorder {
	fx.t.Helper()
	req := httptest.NewRequestWithContext(fx.ctx, method, "/api/v1/entitlement"+path, strings.NewReader(body))
	req.Header.Set("X-Test-Role", "console")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	rec := httptest.NewRecorder()
	fx.handler.ServeHTTP(rec, req)
	return rec
}

func (fx *entitlementFixture) unit(method, path string, unitID value.ID) *httptest.ResponseRecorder {
	fx.t.Helper()
	req := httptest.NewRequestWithContext(fx.ctx, method, "/api/v1/entitlement"+path, nil)
	req.Header.Set("X-Test-Role", "operator")
	req.Header.Set(tenancy.Header, unitID.String())
	rec := httptest.NewRecorder()
	fx.handler.ServeHTTP(rec, req)
	return rec
}

func TestEntitlementAgreementsActivationsAndQuota(t *testing.T) {
	t.Parallel()
	// 2027-01-10 10:00 WIB
	fx := newEntitlementFixture(t, time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC))

	// AC-028: unknown planCode rejected.
	badPlan := fmt.Sprintf(`{"foundationId":"%s","reference":"PKS/BAD","planCode":"does_not_exist","studentQuota":100,"startsOn":"2026-12-15","endsOn":"2027-12-14"}`, fx.f)
	if w := fx.console("POST", "/console/agreements", badPlan, "bad-plan", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "unknown-plan") {
		t.Fatalf("unknown plan: %d %s", w.Code, w.Body)
	}

	// AC-001: create agreement + idempotent replay + key reuse conflict + platform audit entry.
	agBody := fmt.Sprintf(`{"foundationId":"%s","reference":"PKS/CDK/2026/001","planCode":"pilot","studentQuota":1000,"startsOn":"2026-12-15","endsOn":"2027-12-14"}`, fx.f)
	w := fx.console("POST", "/console/agreements", agBody, "ag-1", "")
	if w.Code != 201 {
		t.Fatalf("create agreement: %d %s", w.Code, w.Body)
	}
	var ag struct {
		ID      value.ID
		Version int32
	}
	if err := json.Unmarshal(w.Body.Bytes(), &ag); err != nil {
		t.Fatal(err)
	}
	replay := fx.console("POST", "/console/agreements", agBody, "ag-1", "")
	if replay.Code != 201 || replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay agreement: %d header=%q %s", replay.Code, replay.Header().Get("Idempotent-Replayed"), replay.Body)
	}
	if reuse := fx.console("POST", "/console/agreements", strings.Replace(agBody, "1000", "500", 1), "ag-1", ""); reuse.Code != 422 || !strings.Contains(reuse.Body.String(), "idempotency-key-reused") {
		t.Fatalf("reuse key: %d %s", reuse.Code, reuse.Body)
	}
	var auditCount int
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT count(*) FROM audit.entry WHERE unit_id = $1 AND action = 'entitlement.agreement.create' AND target_id = $2`, value.ID{}, ag.ID).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("platform audit count = %d, %v", auditCount, err)
	}

	// AC-004: overlap refused.
	overlapAg := fmt.Sprintf(`{"foundationId":"%s","reference":"PKS/OVR","planCode":"pilot","studentQuota":200,"startsOn":"2027-06-01","endsOn":"2028-05-31"}`, fx.f)
	if w := fx.console("POST", "/console/agreements", overlapAg, "ag-ovr", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "agreement-overlap") {
		t.Fatalf("overlap agreement: %d %s", w.Code, w.Body)
	}

	// AC-005: paid module without core refused.
	finBody := fmt.Sprintf(`{"unitId":"%s","module":"finance","startsOn":"2027-01-01","endsOn":"2027-06-30"}`, fx.u1)
	if w := fx.console("POST", "/console/agreements/"+ag.ID.String()+"/activations", finBody, "act-fin-nocore", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "core-required") {
		t.Fatalf("finance without core: %d %s", w.Code, w.Body)
	}

	// Activate core on u1.
	coreBody := fmt.Sprintf(`{"unitId":"%s","module":"core","startsOn":"2026-12-15","endsOn":"2027-12-14"}`, fx.u1)
	cw := fx.console("POST", "/console/agreements/"+ag.ID.String()+"/activations", coreBody, "act-core-1", "")
	if cw.Code != 201 {
		t.Fatalf("create core: %d %s", cw.Code, cw.Body)
	}
	var coreAct struct {
		ID      value.ID
		Version int32
	}
	if err := json.Unmarshal(cw.Body.Bytes(), &coreAct); err != nil {
		t.Fatal(err)
	}

	// AC-006: finance activation without regional clearance returns 409 activation-precondition-failed with savings-not-cleared.
	fw := fx.console("POST", "/console/agreements/"+ag.ID.String()+"/activations", finBody, "act-fin-guard", "")
	if fw.Code != 409 || !strings.Contains(fw.Body.String(), "activation-precondition-failed") || !strings.Contains(fw.Body.String(), "savings-not-cleared") {
		t.Fatalf("finance guard refusal: %d %s", fw.Code, fw.Body)
	}
	var refusedRows int
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT count(*) FROM entitlement.activation WHERE unit_id = $1 AND module = 'finance'`, fx.u1).Scan(&refusedRows); err != nil || refusedRows != 0 {
		t.Fatalf("refused activation persisted: %d %v", refusedRows, err)
	}

	// AC-007: concurrent overlapping activations for exam serialize cleanly (one 201, one 422).
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			body := fmt.Sprintf(`{"unitId":"%s","module":"exam","startsOn":"2027-01-15","endsOn":"2027-06-30"}`, fx.u1)
			codes[idx] = fx.console("POST", "/console/agreements/"+ag.ID.String()+"/activations", body, fmt.Sprintf("race-%d", idx), "").Code
		}(i)
	}
	wg.Wait()
	if (codes[0] != 201 || codes[1] != 422) && (codes[0] != 422 || codes[1] != 201) {
		t.Fatalf("concurrent overlap codes = %v, want one 201 and one 422", codes)
	}

	// AC-008 & AC-016: start-date-passed, end-date-in-past, valid end-date update, audit chain entry, 412 conflict.
	if w := fx.console("PATCH", "/console/activations/"+coreAct.ID.String(), `{"startsOn":"2026-12-20"}`, "", `"1"`); w.Code != 422 || !strings.Contains(w.Body.String(), "start-date-passed") {
		t.Fatalf("start-date-passed: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", "/console/activations/"+coreAct.ID.String(), `{"endsOn":"2027-01-08"}`, "", `"1"`); w.Code != 422 || !strings.Contains(w.Body.String(), "end-date-in-past") {
		t.Fatalf("end-date-in-past: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", "/console/activations/"+coreAct.ID.String(), `{"endsOn":"2027-12-01"}`, "", `"9"`); w.Code != 412 || !strings.Contains(w.Body.String(), `"currentVersion":1`) {
		t.Fatalf("stale If-Match: %d %s", w.Code, w.Body)
	}
	// Create a second unit's core activation and shorten its endsOn to yesterday (2027-01-09).
	core2 := fmt.Sprintf(`{"unitId":"%s","module":"core","startsOn":"2026-12-15","endsOn":"2027-06-30"}`, fx.u2)
	c2w := fx.console("POST", "/console/agreements/"+ag.ID.String()+"/activations", core2, "act-core-2", "")
	if c2w.Code != 201 {
		t.Fatalf("create core2: %d %s", c2w.Code, c2w.Body)
	}
	var core2Act struct{ ID value.ID }
	_ = json.Unmarshal(c2w.Body.Bytes(), &core2Act)
	if w := fx.console("PATCH", "/console/activations/"+core2Act.ID.String(), `{"endsOn":"2027-01-09"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("set endsOn yesterday: %d %s", w.Code, w.Body)
	}
	var unitAuditChanges string
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT changes::text FROM audit.entry WHERE unit_id = $1 AND actor_kind = 'console' AND action = 'entitlement.activation.update' AND target_id = $2`, fx.u2, core2Act.ID).Scan(&unitAuditChanges); err != nil {
		t.Fatalf("missing unit audit entry: %v", err)
	}
	if !strings.Contains(unitAuditChanges, "2027-06-30") || !strings.Contains(unitAuditChanges, "2027-01-09") {
		t.Fatalf("unexpected audit changes: %s", unitAuditChanges)
	}

	// AC-014 & AC-027: CheckStudentQuota on lapsed unit u2 returns ErrModuleReadOnly; active unit u1 records check and serves quota/agreement reads.
	today := value.Today(fx.clock)
	u2Scope := tenancy.With(fx.ctx, tenancy.Scope{Unit: fx.u2, Foundation: fx.f, Write: true})
	if err := fx.entService.CheckStudentQuota(u2Scope, 10, 1, today); !errors.Is(err, entitlement.ErrModuleReadOnly) {
		t.Fatalf("lapsed unit quota check = %v, want ErrModuleReadOnly", err)
	}
	u1Scope := tenancy.With(fx.ctx, tenancy.Scope{Unit: fx.u1, Foundation: fx.f, Write: true})
	if err := fx.entService.CheckStudentQuota(u1Scope, 999, 2, today); !errors.Is(err, entitlement.ErrQuotaExceeded) {
		t.Fatalf("over-quota check = %v, want ErrQuotaExceeded", err)
	}
	if w := fx.console("GET", "/console/agreements/"+ag.ID.String()+"/quota-checks?allowed=false", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"activeCount":999`) || !strings.Contains(w.Body.String(), `"adding":2`) {
		t.Fatalf("listQuotaChecks: %d %s", w.Code, w.Body)
	}
	if w := fx.unit("GET", "/student-quota", fx.u1); w.Code != 200 || !strings.Contains(w.Body.String(), `"limit":1000`) || !strings.Contains(w.Body.String(), `"activeCount":999`) {
		t.Fatalf("getStudentQuota: %d %s", w.Code, w.Body)
	}
	if w := fx.unit("GET", "/agreement", fx.u1); w.Code != 200 || !strings.Contains(w.Body.String(), `"planCode":"pilot"`) || !strings.Contains(w.Body.String(), `"activeCount":999`) {
		t.Fatalf("getCurrentAgreement: %d %s", w.Code, w.Body)
	}

	// AC-017: listModuleCatalogue, listAgreements, listActivations.
	if w := fx.console("GET", "/console/modules", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"key":"core"`) {
		t.Fatalf("listModuleCatalogue: %d %s", w.Code, w.Body)
	}
	if w := fx.console("GET", "/console/agreements?foundationId="+fx.f.String()+"&activeOn=2027-01-10", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), ag.ID.String()) {
		t.Fatalf("listAgreements: %d %s", w.Code, w.Body)
	}
	if w := fx.console("GET", "/console/agreements/"+ag.ID.String()+"/activations?unitId="+fx.u1.String()+"&module=core", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), coreAct.ID.String()) {
		t.Fatalf("listActivations: %d %s", w.Code, w.Body)
	}

	// AC-015: RunNotices run twice produces exactly 1 activated per started activation and 1 lapsed for u2's ended core (not if followed by covering activation).
	if err := entitlement.RunNotices(fx.ctx, fx.d.ConsoleURL, fx.clock); err != nil {
		t.Fatalf("RunNotices first: %v", err)
	}
	if err := entitlement.RunNotices(fx.ctx, fx.d.ConsoleURL, fx.clock); err != nil {
		t.Fatalf("RunNotices second: %v", err)
	}
	var activatedCount, lapsedCount int
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT count(*) FROM entitlement.outbox WHERE name = 'entitlement.module_activated'`).Scan(&activatedCount); err != nil {
		t.Fatal(err)
	}
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT count(*) FROM entitlement.outbox WHERE name = 'entitlement.module_lapsed' AND unit_id = $1`, fx.u2).Scan(&lapsedCount); err != nil {
		t.Fatal(err)
	}
	if activatedCount != 2 || lapsedCount != 1 {
		t.Fatalf("outbox counts: activated=%d (want 2), lapsed=%d (want 1)", activatedCount, lapsedCount)
	}
}

func TestEntitlementExpiredAgreementReturns404(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC))
	agID := value.NewID()
	if _, err := fx.d.Owner.Exec(fx.ctx, `
		INSERT INTO entitlement.agreement(id, foundation_id, reference, plan_code, student_quota, starts_on, ends_on, created_by)
		VALUES ($1, $2, 'PKS/OLD/001', 'pilot', 100, '2026-01-01', '2027-01-09', 'test')`, agID, fx.f); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.d.Owner.Exec(fx.ctx, `
		INSERT INTO entitlement.activation(id, agreement_id, unit_id, module, starts_on, ends_on, created_by)
		VALUES ($1, $2, $3, 'core', '2026-01-01', '2027-01-09', 'test')`, value.NewID(), agID, fx.u1); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/student-quota", "/agreement"} {
		w := fx.unit("GET", path, fx.u1)
		if w.Code != 404 || !strings.Contains(w.Body.String(), "no-agreement") || strings.Contains(w.Body.String(), "PKS/OLD/001") {
			t.Fatalf("%s: got %d %s", path, w.Code, w.Body)
		}
	}
}

func TestEntitlementFeatureFlagsAuditAndIsolation(t *testing.T) {
	t.Parallel()
	fx := newEntitlementFixture(t, time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC))

	// AC-018: direct SQL write records history with actor sql:..., and app role cannot UPDATE/DELETE history.
	if _, err := fx.d.Owner.Exec(fx.ctx, `INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ('finance.teller_deposit', NULL, false)`); err != nil {
		t.Fatal(err)
	}
	var sqlActor string
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT actor FROM flag.feature_flag_change WHERE key = 'finance.teller_deposit' AND unit_id IS NULL`).Scan(&sqlActor); err != nil || !strings.HasPrefix(sqlActor, "sql:") {
		t.Fatalf("direct SQL history actor = %q, %v", sqlActor, err)
	}
	appPool, err := db.OpenPool(fx.ctx, fx.d.AppURL, flag.Schema, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer appPool.Close()
	if _, err := appPool.Exec(fx.ctx, `UPDATE flag.feature_flag_change SET reason = 'tamper'`); err == nil {
		t.Fatal("app role updated flag history")
	}
	if _, err := appPool.Exec(fx.ctx, `DELETE FROM flag.feature_flag_change`); err == nil {
		t.Fatal("app role deleted flag history")
	}

	// AC-019: unknown flag and missing unit refused; valid unit override created and audited.
	if w := fx.console("POST", "/console/flag-values", `{"key":"finance.unknown_flag","enabled":true,"reason":"test"}`, "bad-flag", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "unknown-flag") {
		t.Fatalf("unknown flag: %d %s", w.Code, w.Body)
	}
	if w := fx.console("POST", "/console/flag-values", fmt.Sprintf(`{"key":"finance.teller_deposit","unitId":"%s","enabled":true,"reason":"test unit"}`, value.NewID()), "bad-unit", ""); w.Code != 422 || !strings.Contains(w.Body.String(), "unit-not-found") {
		t.Fatalf("missing unit: %d %s", w.Code, w.Body)
	}
	body := fmt.Sprintf(`{"key":"finance.teller_deposit","unitId":"%s","enabled":true,"reason":"Uji coba setoran teller"}`, fx.u1)
	w := fx.console("POST", "/console/flag-values", body, "fv-1", "")
	if w.Code != 201 {
		t.Fatalf("create flag value: %d %s", w.Code, w.Body)
	}
	var fv struct {
		ID      value.ID
		Version int32
	}
	_ = json.Unmarshal(w.Body.Bytes(), &fv)
	if dup := fx.console("POST", "/console/flag-values", body, "fv-2", ""); dup.Code != 409 || !strings.Contains(dup.Body.String(), "flag-value-exists") {
		t.Fatalf("duplicate flag value: %d %s", dup.Code, dup.Body)
	}

	// AC-021: listUnitFlags returns true for u1, false for u2, and omits server-only flags.
	u1Flags := fx.unit("GET", "/flags?limit=50", fx.u1)
	if u1Flags.Code != 200 || !strings.Contains(u1Flags.Body.String(), `"key":"finance.teller_deposit","enabled":true`) || strings.Contains(u1Flags.Body.String(), "transfer_within_foundation") {
		t.Fatalf("u1 listUnitFlags: %d %s", u1Flags.Code, u1Flags.Body)
	}
	u2Flags := fx.unit("GET", "/flags?limit=50", fx.u2)
	if u2Flags.Code != 200 || !strings.Contains(u2Flags.Body.String(), `"key":"finance.teller_deposit","enabled":false`) {
		t.Fatalf("u2 listUnitFlags: %d %s", u2Flags.Code, u2Flags.Body)
	}

	// Update with stale version -> 412; valid update -> 200; remove twice -> 200 then 409 already-removed.
	if w := fx.console("PATCH", "/console/flag-values/"+fv.ID.String(), `{"enabled":false,"reason":"Kembali ke bawaan"}`, "", `"9"`); w.Code != 412 {
		t.Fatalf("stale flag patch: %d %s", w.Code, w.Body)
	}
	if w := fx.console("PATCH", "/console/flag-values/"+fv.ID.String(), `{"enabled":false,"reason":"Kembali ke bawaan"}`, "", `"1"`); w.Code != 200 {
		t.Fatalf("flag patch: %d %s", w.Code, w.Body)
	}
	if w := fx.console("POST", "/console/flag-values/"+fv.ID.String()+"/remove", `{"reason":"Uji coba selesai"}`, "", ""); w.Code != 200 {
		t.Fatalf("flag remove: %d %s", w.Code, w.Body)
	}
	if w := fx.console("POST", "/console/flag-values/"+fv.ID.String()+"/remove", `{"reason":"Uji coba selesai"}`, "", ""); w.Code != 409 || !strings.Contains(w.Body.String(), "already-removed") {
		t.Fatalf("flag remove twice: %d %s", w.Code, w.Body)
	}
	if w := fx.console("GET", "/console/flag-changes?unitId="+fx.u1.String(), "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Uji coba selesai") {
		t.Fatalf("flag changes: %d %s", w.Code, w.Body)
	}
	var unitAudit int
	if err := fx.d.Owner.QueryRow(fx.ctx, `SELECT count(*) FROM audit.entry WHERE unit_id = $1 AND action = 'entitlement.flag.update'`, fx.u1).Scan(&unitAudit); err != nil || unitAudit != 3 {
		t.Fatalf("unit flag audit entries = %d, %v; want 3", unitAudit, err)
	}
}
