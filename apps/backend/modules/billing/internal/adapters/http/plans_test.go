package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type stubPlanRepo struct {
	plans  map[value.ID]domain.Plan
	byCode map[string]value.ID
}

func newStubPlanRepo() *stubPlanRepo {
	return &stubPlanRepo{plans: map[value.ID]domain.Plan{}, byCode: map[string]value.ID{}}
}

func (r *stubPlanRepo) ListPlans(_ context.Context, cursor string, _ int) (domain.PlanPage, error) {
	if cursor == "bad" {
		return domain.PlanPage{}, domain.ErrInvalidCursor
	}
	out := make([]domain.Plan, 0, len(r.plans))
	for _, p := range r.plans {
		out = append(out, p)
	}
	return domain.PlanPage{Items: out}, nil
}

func (r *stubPlanRepo) GetPlanByID(_ context.Context, id value.ID) (domain.Plan, error) {
	p, ok := r.plans[id]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	return p, nil
}

func (r *stubPlanRepo) GetPlanByCode(_ context.Context, code string) (domain.Plan, error) {
	id, ok := r.byCode[code]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	return r.plans[id], nil
}

func (r *stubPlanRepo) CreatePlan(_ context.Context, plan domain.Plan, _ string, _ time.Time, _ domain.AuditRecord) (domain.Plan, error) {
	if _, ok := r.byCode[plan.Code]; ok {
		return domain.Plan{}, domain.ErrPlanExists
	}
	r.plans[plan.ID] = plan
	r.byCode[plan.Code] = plan.ID
	return plan, nil
}

func (r *stubPlanRepo) UpdatePlan(_ context.Context, id value.ID, expectedVersion int32, next domain.Plan, _ time.Time, _ domain.AuditRecord) (domain.Plan, error) {
	cur, ok := r.plans[id]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	if cur.Version != expectedVersion {
		return domain.Plan{}, domain.VersionConflictError{CurrentVersion: cur.Version}
	}
	r.plans[id] = next
	return next, nil
}

type stubTariffRepo struct {
	items map[string]domain.CreditTariff
}

func newStubTariffRepo() *stubTariffRepo {
	return &stubTariffRepo{items: map[string]domain.CreditTariff{}}
}

func (r *stubTariffRepo) ListTariffs(_ context.Context, _ domain.Feature, cursor string, _ int) (domain.CreditTariffPage, error) {
	if cursor == "bad" {
		return domain.CreditTariffPage{}, domain.ErrInvalidCursor
	}
	out := make([]domain.CreditTariff, 0, len(r.items))
	for _, t := range r.items {
		out = append(out, t)
	}
	return domain.CreditTariffPage{Items: out}, nil
}

func (r *stubTariffRepo) ListCurrentAndNext(_ context.Context, _ value.Date) ([]domain.ServiceTariff, error) {
	return domain.AssembleServiceTariffs(nil, nil), nil
}

func (r *stubTariffRepo) CreateTariff(_ context.Context, tariff domain.CreditTariff, _ string, _ time.Time, _ domain.AuditRecord) (domain.CreditTariff, error) {
	key := string(tariff.Feature) + "|" + tariff.EffectiveFrom.String()
	if _, ok := r.items[key]; ok {
		return domain.CreditTariff{}, domain.ErrTariffExists
	}
	r.items[key] = tariff
	return tariff, nil
}

type staticPlanUsage struct{ used map[string]bool }

func (s staticPlanUsage) InUse(_ context.Context, code string) (bool, error) {
	return s.used[code], nil
}

func newConsoleTestMux(t *testing.T, plans *application.Plans, tariffs *application.Tariffs) nethttp.Handler {
	t.Helper()
	mux := nethttp.NewServeMux()
	cfg := huma.DefaultConfig("billing-test", "0.1.0")
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	api := humago.New(mux, cfg)
	h := NewConsole(plans, tariffs, nil, nil)
	h.RegisterContracts(app.Contracts{
		Global: api,
		Unit:   api,
		Allow:  func(huma.Context, string) bool { return true },
	})
	return mux
}

func doConsoleReq(t *testing.T, h nethttp.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := tenancy.WithSubject(t.Context(), "console-staff-1")
	req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestConsolePlansHTTP(t *testing.T) {
	t.Parallel()
	clock := value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}
	planRepo := newStubPlanRepo()
	usage := staticPlanUsage{used: map[string]bool{"in_use_plan": true}}
	plans := application.NewPlans(planRepo, usage, clock)
	tariffs := application.NewTariffs(newStubTariffRepo(), clock)
	h := newConsoleTestMux(t, plans, tariffs)

	createBody := `{"code":"in_use_plan","name":"Paket Tahunan","term":"one_year","ratePerStudentMonth":5000,"termMultiplierBp":9000,"unitFloorMonth":250000,"onboardingFee":0}`
	w := doConsoleReq(t, h, nethttp.MethodPost, "/console/plans", createBody, map[string]string{"Idempotency-Key": "k1"})
	if w.Code != nethttp.StatusCreated {
		t.Fatalf("createPlan: got %d %s", w.Code, w.Body.String())
	}
	var created Plan
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !created.Active || created.Version != 1 {
		t.Fatalf("created = %+v", created)
	}

	// Duplicate code -> 409 plan-exists
	w = doConsoleReq(t, h, nethttp.MethodPost, "/console/plans", createBody, map[string]string{"Idempotency-Key": "k2"})
	var prob app.ProblemDetails
	if w.Code != nethttp.StatusConflict || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
		prob.Type != "https://cendekia.app/problems/plan-exists" || prob.Title != "Kode paket sudah dipakai" {
		t.Fatalf("plan-exists: got %d %s", w.Code, w.Body.String())
	}

	// Price change on in-use plan -> 409 plan-in-use
	w = doConsoleReq(t, h, nethttp.MethodPatch, "/console/plans/"+created.ID.String(), `{"ratePerStudentMonth":6000}`, map[string]string{"If-Match": `"1"`})
	if w.Code != nethttp.StatusConflict || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
		prob.Type != "https://cendekia.app/problems/plan-in-use" || prob.Title != "Paket sudah dipakai langganan; buat paket baru" {
		t.Fatalf("plan-in-use: got %d %s", w.Code, w.Body.String())
	}

	// Name change on in-use plan -> 200 and version 2
	w = doConsoleReq(t, h, nethttp.MethodPatch, "/console/plans/"+created.ID.String(), `{"name":"Paket Tahunan 2027"}`, map[string]string{"If-Match": `"1"`})
	if w.Code != nethttp.StatusOK {
		t.Fatalf("update name: got %d %s", w.Code, w.Body.String())
	}
	var updated Plan
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil || updated.Version != 2 || updated.Name != "Paket Tahunan 2027" {
		t.Fatalf("updated = %+v err=%v", updated, err)
	}

	// Stale If-Match -> 412 with currentVersion=2
	w = doConsoleReq(t, h, nethttp.MethodPatch, "/console/plans/"+created.ID.String(), `{"active":false}`, map[string]string{"If-Match": `"1"`})
	var vc app.VersionConflict
	if w.Code != nethttp.StatusPreconditionFailed || json.Unmarshal(w.Body.Bytes(), &vc) != nil || vc.CurrentVersion != 2 {
		t.Fatalf("version-conflict: got %d %s", w.Code, w.Body.String())
	}

	// Missing plan -> 404 plan-not-found
	w = doConsoleReq(t, h, nethttp.MethodPatch, "/console/plans/"+value.NewID().String(), `{"active":false}`, map[string]string{"If-Match": `"1"`})
	if w.Code != nethttp.StatusNotFound || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
		prob.Type != "https://cendekia.app/problems/plan-not-found" || prob.Title != "Paket tidak ditemukan" {
		t.Fatalf("plan-not-found: got %d %s", w.Code, w.Body.String())
	}

	// List plans -> 200, invalid cursor -> 400
	w = doConsoleReq(t, h, nethttp.MethodGet, "/console/plans", "", nil)
	if w.Code != nethttp.StatusOK {
		t.Fatalf("listPlans: got %d %s", w.Code, w.Body.String())
	}
	w = doConsoleReq(t, h, nethttp.MethodGet, "/console/plans?cursor=bad", "", nil)
	if w.Code != nethttp.StatusBadRequest {
		t.Fatalf("invalid cursor: got %d %s", w.Code, w.Body.String())
	}
}

func TestConsoleTariffsHTTP(t *testing.T) {
	t.Parallel()
	// 2027-01-02 00:00:00 in Asia/Jakarta
	clock := value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}
	plans := application.NewPlans(newStubPlanRepo(), nil, clock)
	tariffs := application.NewTariffs(newStubTariffRepo(), clock)
	h := newConsoleTestMux(t, plans, tariffs)

	// Today in Jakarta -> 422 effective-date-passed
	w := doConsoleReq(t, h, nethttp.MethodPost, "/console/tariffs",
		`{"feature":"sms","unitLabel":"segment","unitPrice":350,"effectiveFrom":"2027-01-02"}`,
		map[string]string{"Idempotency-Key": "t1"})
	var prob app.ProblemDetails
	if w.Code != nethttp.StatusUnprocessableEntity || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
		prob.Type != "https://cendekia.app/problems/effective-date-passed" || prob.Title != "Tanggal berlaku harus setelah hari ini" {
		t.Fatalf("effective-date-passed: got %d %s", w.Code, w.Body.String())
	}

	// Tomorrow in Jakarta -> 201
	body := `{"feature":"sms","unitLabel":"segment","unitPrice":350,"effectiveFrom":"2027-01-03"}`
	w = doConsoleReq(t, h, nethttp.MethodPost, "/console/tariffs", body, map[string]string{"Idempotency-Key": "t2"})
	if w.Code != nethttp.StatusCreated {
		t.Fatalf("createCreditTariff: got %d %s", w.Code, w.Body.String())
	}

	// Duplicate -> 409 tariff-exists
	w = doConsoleReq(t, h, nethttp.MethodPost, "/console/tariffs", body, map[string]string{"Idempotency-Key": "t3"})
	if w.Code != nethttp.StatusConflict || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
		prob.Type != "https://cendekia.app/problems/tariff-exists" || prob.Title != "Tarif layanan ini untuk tanggal tersebut sudah ada" {
		t.Fatalf("tariff-exists: got %d %s", w.Code, w.Body.String())
	}

	// List tariffs -> 200
	w = doConsoleReq(t, h, nethttp.MethodGet, "/console/tariffs?feature=sms", "", nil)
	if w.Code != nethttp.StatusOK {
		t.Fatalf("listCreditTariffHistory: got %d %s", w.Code, w.Body.String())
	}
}
