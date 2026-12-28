//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

type recordingAudit struct {
	mu      sync.Mutex
	entries []audit.Entry
	failErr error
}

func (r *recordingAudit) Record(_ context.Context, tx pgx.Tx, e audit.Entry) error {
	if tx == nil {
		return errors.New("expected non-nil pgx.Tx")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failErr != nil {
		return r.failErr
	}
	r.entries = append(r.entries, e)
	return nil
}

func (r *recordingAudit) RecordRead(context.Context, audit.Read) error { return nil }

type noopResolver struct{}

func (noopResolver) Resolve(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}

type planFixture struct {
	handler   http.Handler
	appPlans  billing.Plans
	consolePl billing.Plans
	audits    *recordingAudit
	appURL    string
}

func newPlanFixture(t *testing.T) *planFixture {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, billing.Module)

	// 2027-01-02 00:00:00 Asia/Jakarta (2027-01-01 17:00:00 UTC)
	clock := &value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}
	aud := &recordingAudit{}

	var consoleRoutes app.RoutesIn
	var consolePlans billing.Plans
	// As deployed: the app login serves tenants and only the console login writes plans, tariffs and top-ups.
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	consoleApp := fx.New(
		fx.NopLogger,
		app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)),
		billing.Module,
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
		fx.Provide(fx.Annotate(func() audit.Service { return aud }, fx.As(new(audit.Service)))),
		fx.Populate(&consoleRoutes, &consolePlans),
	)
	if err := consoleApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = consoleApp.Stop(context.Background()) })

	for i, r := range consoleRoutes.All {
		if r.Contracts != nil {
			orig := r.Contracts
			consoleRoutes.All[i].Contracts = func(c app.Contracts) {
				c.Allow = func(huma.Context, string) bool { return true }
				orig(c)
			}
		}
	}
	h, err := app.NewHandler(app.HandlerIn{
		Log:      slog.New(slog.DiscardHandler),
		Routes:   consoleRoutes.All,
		Resolver: noopResolver{},
		Config:   config.Config{Env: config.Local, ReqTimeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}

	var appPlans billing.Plans
	tenantApp := fx.New(
		fx.NopLogger,
		app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)),
		billing.Module,
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
		fx.Populate(&appPlans),
	)
	if err := tenantApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tenantApp.Stop(context.Background()) })

	return &planFixture{
		handler:   h,
		appPlans:  appPlans,
		consolePl: consolePlans,
		audits:    aud,
		appURL:    d.AppURL,
	}
}

func (f *planFixture) do(t *testing.T, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := tenancy.WithSubject(t.Context(), "console-admin-1")
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/billing"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, req)
	return w
}

// AC-009, AC-011, FR-001..FR-005: plans CRUD, pagination, Plans.Plan contract,
// platform-chain audit atomicity, and cendekia_app write refusal.
func TestBillingPlansAndContract(t *testing.T) {
	t.Parallel()
	f := newPlanFixture(t)

	// Create two plans
	w := f.do(t, http.MethodPost, "/console/plans",
		`{"code":"pilot_2027","name":"Paket Uji Coba","term":"pilot","ratePerStudentMonth":2500,"termMultiplierBp":10000,"unitFloorMonth":100000,"onboardingFee":0}`,
		map[string]string{"Idempotency-Key": "p1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create pilot_2027: %d %s", w.Code, w.Body.String())
	}
	var pilot struct {
		ID      value.ID `json:"id"`
		Code    string   `json:"code"`
		Version int32    `json:"version"`
		Active  bool     `json:"active"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &pilot); err != nil || pilot.Version != 1 || !pilot.Active {
		t.Fatalf("pilot = %+v err=%v", pilot, err)
	}

	w = f.do(t, http.MethodPost, "/console/plans",
		`{"code":"alpha_2027","name":"Paket Alpha","term":"one_year","ratePerStudentMonth":5000,"termMultiplierBp":9000,"unitFloorMonth":250000,"onboardingFee":150000,"active":false}`,
		map[string]string{"Idempotency-Key": "p2"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create alpha_2027: %d %s", w.Code, w.Body.String())
	}

	// Duplicate code -> 409 plan-exists
	w = f.do(t, http.MethodPost, "/console/plans",
		`{"code":"pilot_2027","name":"Duplikat","term":"pilot","ratePerStudentMonth":2500,"termMultiplierBp":10000,"unitFloorMonth":100000,"onboardingFee":0}`,
		map[string]string{"Idempotency-Key": "p3"})
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate code: got %d want 409: %s", w.Code, w.Body.String())
	}

	// List plans ordered by code with pagination (limit=1)
	w = f.do(t, http.MethodGet, "/console/plans?limit=1", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list page 1: %d %s", w.Code, w.Body.String())
	}
	var page1 struct {
		Items      []struct{ Code string } `json:"items"`
		NextCursor string                  `json:"nextCursor"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &page1); err != nil || len(page1.Items) != 1 || page1.Items[0].Code != "alpha_2027" || page1.NextCursor == "" {
		t.Fatalf("page1 = %+v err=%v", page1, err)
	}
	w = f.do(t, http.MethodGet, "/console/plans?limit=1&cursor="+page1.NextCursor, "", nil)
	var page2 struct {
		Items      []struct{ Code string } `json:"items"`
		NextCursor string                  `json:"nextCursor"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &page2) != nil || len(page2.Items) != 1 || page2.Items[0].Code != "pilot_2027" || page2.NextCursor != "" {
		t.Fatalf("page2 = %d %+v", w.Code, page2)
	}

	// Update plan with If-Match -> version 2; stale If-Match -> 412 with currentVersion=2
	w = f.do(t, http.MethodPatch, "/console/plans/"+pilot.ID.String(),
		`{"name":"Paket Uji Coba 2027","ratePerStudentMonth":3000}`,
		map[string]string{"If-Match": `"1"`})
	if w.Code != http.StatusOK {
		t.Fatalf("update plan: %d %s", w.Code, w.Body.String())
	}
	w = f.do(t, http.MethodPatch, "/console/plans/"+pilot.ID.String(),
		`{"active":false}`,
		map[string]string{"If-Match": `"1"`})
	var vc app.VersionConflict
	if w.Code != http.StatusPreconditionFailed || json.Unmarshal(w.Body.Bytes(), &vc) != nil || vc.CurrentVersion != 2 {
		t.Fatalf("stale update: %d %s", w.Code, w.Body.String())
	}

	// Plans.Plan contract (FR-005): readable from both cendekia_app and cendekia_console
	got, err := f.appPlans.Plan(t.Context(), "pilot_2027")
	if err != nil || got.ID != pilot.ID || got.RatePerStudentMonth != 3000 || got.Name != "Paket Uji Coba 2027" {
		t.Fatalf("app Plans.Plan: %+v err=%v", got, err)
	}
	if _, err := f.appPlans.Plan(t.Context(), "unknown_plan"); !errors.Is(err, billing.ErrPlanNotFound) {
		t.Fatalf("app Plans.Plan missing: got %v, want ErrPlanNotFound", err)
	}
	gotConsole, err := f.consolePl.Plan(tenancy.WithConsole(t.Context()), "alpha_2027")
	if err != nil || gotConsole.Code != "alpha_2027" || gotConsole.Active {
		t.Fatalf("console Plans.Plan: %+v err=%v", gotConsole, err)
	}

	// AC-011: 3 successful writes -> 3 platform-chain audit entries (Unit == nil)
	if len(f.audits.entries) != 3 {
		t.Fatalf("got %d audit entries, want 3", len(f.audits.entries))
	}
	wantActions := []string{"billing.plan.create", "billing.plan.create", "billing.plan.update"}
	for i, wantAction := range wantActions {
		e := f.audits.entries[i]
		if e.Unit != nil || e.Action != wantAction || e.TargetType != "billing.plan" {
			t.Fatalf("audit[%d] = %+v, want platform chain action %s", i, e, wantAction)
		}
	}

	// Audit failure rolls back the Postgres transaction
	f.audits.failErr = errors.New("audit unavailable")
	w = f.do(t, http.MethodPost, "/console/plans",
		`{"code":"rolled_back","name":"Batal","term":"pilot","ratePerStudentMonth":1000,"termMultiplierBp":10000,"unitFloorMonth":0,"onboardingFee":0}`,
		map[string]string{"Idempotency-Key": "p4"})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("audit failure: got %d, want 500", w.Code)
	}
	if _, err := f.appPlans.Plan(t.Context(), "rolled_back"); !errors.Is(err, billing.ErrPlanNotFound) {
		t.Fatalf("rolled back plan should not exist: %v", err)
	}
	f.audits.failErr = nil

	// RLS check: cendekia_app cannot insert into billing.plan
	appPool, err := db.OpenPool(t.Context(), f.appURL, billing.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	_, err = appPool.Exec(t.Context(), `INSERT INTO plan (id,code,name,term,rate_per_student_month,term_multiplier_bp,unit_floor_month,onboarding_fee,created_by)
 VALUES ($1,'hack','Hack','pilot',0,10000,0,0,'app')`, value.NewID())
	requireCreditRefusal(t, err, "42501")
}

// AC-009 & AC-011: credit tariffs date guard (Asia/Jakarta), uniqueness, history ordering, pagination, and audit.
func TestBillingTariffsIntegration(t *testing.T) {
	t.Parallel()
	f := newPlanFixture(t)

	// Today in Jakarta (2027-01-02) -> 422 effective-date-passed
	w := f.do(t, http.MethodPost, "/console/tariffs",
		`{"feature":"sms","unitLabel":"segment","unitPrice":350,"effectiveFrom":"2027-01-02"}`,
		map[string]string{"Idempotency-Key": "t0"})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("today tariff: got %d want 422: %s", w.Code, w.Body.String())
	}

	// Create 3 future tariffs across services
	for i, body := range []string{
		`{"feature":"sms","unitLabel":"segment","unitPrice":350,"effectiveFrom":"2027-01-03"}`,
		`{"feature":"sms","unitLabel":"segment","unitPrice":400,"effectiveFrom":"2027-02-01"}`,
		`{"feature":"ai","unitLabel":"1k_tokens","unitPrice":25,"effectiveFrom":"2027-01-10"}`,
	} {
		w = f.do(t, http.MethodPost, "/console/tariffs", body, map[string]string{"Idempotency-Key": "t" + string(rune('1'+i))})
		if w.Code != http.StatusCreated {
			t.Fatalf("create tariff %d: %d %s", i, w.Code, w.Body.String())
		}
	}

	// Duplicate (feature, effectiveFrom) -> 409 tariff-exists
	w = f.do(t, http.MethodPost, "/console/tariffs",
		`{"feature":"sms","unitLabel":"segment","unitPrice":999,"effectiveFrom":"2027-01-03"}`,
		map[string]string{"Idempotency-Key": "tdup"})
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate tariff: got %d want 409: %s", w.Code, w.Body.String())
	}

	// List all ordered by feature ASC, effective_from DESC with limit=2 pagination
	w = f.do(t, http.MethodGet, "/console/tariffs?limit=2", "", nil)
	var p1 struct {
		Items []struct {
			Feature       string `json:"feature"`
			EffectiveFrom string `json:"effectiveFrom"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &p1) != nil || len(p1.Items) != 2 ||
		p1.Items[0].Feature != "ai" || p1.Items[1].Feature != "sms" || p1.Items[1].EffectiveFrom != "2027-02-01" || p1.NextCursor == "" {
		t.Fatalf("tariffs p1 = %d %+v", w.Code, p1)
	}
	w = f.do(t, http.MethodGet, "/console/tariffs?limit=2&cursor="+p1.NextCursor, "", nil)
	var p2 struct {
		Items []struct {
			Feature       string `json:"feature"`
			EffectiveFrom string `json:"effectiveFrom"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &p2) != nil || len(p2.Items) != 1 ||
		p2.Items[0].Feature != "sms" || p2.Items[0].EffectiveFrom != "2027-01-03" || p2.NextCursor != "" {
		t.Fatalf("tariffs p2 = %d %+v", w.Code, p2)
	}

	// Filter by feature=sms
	w = f.do(t, http.MethodGet, "/console/tariffs?feature=sms", "", nil)
	var filtered struct {
		Items []struct{ Feature string } `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &filtered) != nil || len(filtered.Items) != 2 {
		t.Fatalf("filtered tariffs = %d %+v", w.Code, filtered)
	}

	// AC-011: 3 successful tariff creates -> 3 platform-chain audit entries
	if len(f.audits.entries) != 3 {
		t.Fatalf("got %d audit entries, want 3", len(f.audits.entries))
	}
	for i, e := range f.audits.entries {
		if e.Unit != nil || e.Action != "billing.tariff.create" || e.TargetType != "billing.credit_tariff" {
			t.Fatalf("audit[%d] = %+v", i, e)
		}
	}
}

func (noopResolver) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}
