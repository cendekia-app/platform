package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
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

type stubCreditReadRepo struct {
	balance    domain.CreditBalance
	entries    domain.CreditEntryPage
	entriesErr error
	usageRows  []domain.UsageRow
}

func (r *stubCreditReadRepo) GetTenantBalance(_ context.Context) (domain.CreditBalance, error) {
	return r.balance, nil
}

func (r *stubCreditReadRepo) ListTenantEntries(_ context.Context, _ domain.CreditEntryFilter, cursor string, _ int) (domain.CreditEntryPage, error) {
	if cursor == "bad" {
		return domain.CreditEntryPage{}, domain.ErrInvalidCursor
	}
	if r.entriesErr != nil {
		return domain.CreditEntryPage{}, r.entriesErr
	}
	return r.entries, nil
}

func (r *stubCreditReadRepo) ListTenantUsage(_ context.Context, _, _ value.Date) ([]domain.UsageRow, error) {
	return r.usageRows, nil
}

func newTenantReadsTestMux(
	t *testing.T,
	planRepo *stubPlanRepo,
	tariffRepo *stubTariffRepo,
	readRepo *stubCreditReadRepo,
	allow func(huma.Context, string) bool,
) nethttp.Handler {
	t.Helper()
	clock := value.FixedClock{T: time.Date(2027, 3, 14, 17, 0, 0, 0, time.UTC)}
	mux := nethttp.NewServeMux()
	cfg := huma.DefaultConfig("billing-test", "0.1.0")
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	api := humago.New(mux, cfg)
	h := NewConsole(
		application.NewPlans(planRepo, nil, clock),
		application.NewTariffs(tariffRepo, clock),
		application.NewTopUps(&stubTopUpRepo{}, nil, clock),
		application.NewCreditReads(readRepo),
	)
	h.RegisterContracts(app.Contracts{Global: api, Unit: api, Allow: allow})
	return mux
}

func TestTenantReadsHandlers(t *testing.T) {
	t.Parallel()
	planID := value.NewID()
	unitID := value.NewID()
	planRepo := newStubPlanRepo()
	planRepo.plans[planID] = domain.Plan{
		ID: planID, Code: "pilot_2027", Name: "Paket Pilot",
		Term: domain.TermPilot, RatePerStudentMonth: 2500, TermMultiplierBP: 10000,
		Active: true, Version: 1,
	}
	planRepo.byCode["pilot_2027"] = planID
	readRepo := &stubCreditReadRepo{
		balance: domain.ZeroBalance(),
		usageRows: []domain.UsageRow{
			{Feature: domain.FeatureSMS, UnitID: unitID, Quantity: 5, Amount: 1750},
		},
	}
	h := newTenantReadsTestMux(t, planRepo, newStubTariffRepo(), readRepo, func(huma.Context, string) bool { return true })

	get := func(handler nethttp.Handler, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		ctx := tenancy.WithSubject(t.Context(), "operator-1")
		handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, nethttp.MethodGet, path, nil))
		return w
	}

	// getCreditBalance -> zero balance
	w := get(h, "/credits/balance")
	if w.Code != nethttp.StatusOK {
		t.Fatalf("balance: %d %s", w.Code, w.Body.String())
	}
	var bal CreditBalance
	if err := json.Unmarshal(w.Body.Bytes(), &bal); err != nil || bal.Balance != 0 || bal.Version != 1 {
		t.Fatalf("balance body = %+v err=%v", bal, err)
	}

	// getPlan & lookupPlan -> 200 and 404 plan-not-found
	w = get(h, "/plans/"+planID.String())
	if w.Code != nethttp.StatusOK {
		t.Fatalf("getPlan: %d %s", w.Code, w.Body.String())
	}
	w = get(h, "/plans/lookup?code=pilot_2027")
	if w.Code != nethttp.StatusOK {
		t.Fatalf("lookupPlan: %d %s", w.Code, w.Body.String())
	}
	w = get(h, "/plans/"+value.NewID().String())
	var prob app.ProblemDetails
	if w.Code != nethttp.StatusNotFound || json.Unmarshal(w.Body.Bytes(), &prob) != nil || prob.Type != problemPrefix+"plan-not-found" {
		t.Fatalf("missing getPlan: %d %s", w.Code, w.Body.String())
	}

	// getCreditUsage -> 200 and 422 invalid-month
	w = get(h, "/credits/usage?month=2027-03")
	if w.Code != nethttp.StatusOK {
		t.Fatalf("usage: %d %s", w.Code, w.Body.String())
	}
	var usage CreditUsage
	if err := json.Unmarshal(w.Body.Bytes(), &usage); err != nil || usage.Month != "2027-03" || len(usage.Services) != 3 {
		t.Fatalf("usage body = %+v err=%v", usage, err)
	}
	w = get(h, "/credits/usage?month=0000-01")
	prob = app.ProblemDetails{}
	if w.Code != nethttp.StatusUnprocessableEntity || json.Unmarshal(w.Body.Bytes(), &prob) != nil || prob.Type != problemPrefix+"invalid-month" {
		t.Fatalf("invalid-month: %d %s", w.Code, w.Body.String())
	}

	// listCreditEntries -> bad cursor 400, from > to 422
	w = get(h, "/credits/entries?cursor=bad")
	if w.Code != nethttp.StatusBadRequest {
		t.Fatalf("bad cursor: %d %s", w.Code, w.Body.String())
	}
	w = get(h, "/credits/entries?from=2027-03-10&to=2027-03-01")
	if w.Code != nethttp.StatusUnprocessableEntity {
		t.Fatalf("from>to: %d %s", w.Code, w.Body.String())
	}

	// listCreditTariffs -> 3 canonical services
	w = get(h, "/credits/tariffs")
	var tariffs ServiceTariffList
	if w.Code != nethttp.StatusOK || json.Unmarshal(w.Body.Bytes(), &tariffs) != nil || len(tariffs.Items) != 3 {
		t.Fatalf("tariffs: %d %s", w.Code, w.Body.String())
	}

	// Permission denied -> 403 for all 6 tenant read endpoints
	denied := newTenantReadsTestMux(t, planRepo, newStubTariffRepo(), readRepo, func(huma.Context, string) bool { return false })
	for _, path := range []string{
		"/plans/lookup?code=pilot_2027",
		"/plans/" + planID.String(),
		"/credits/balance",
		"/credits/entries",
		"/credits/usage?month=2027-03",
		"/credits/tariffs",
	} {
		w = get(denied, path)
		if w.Code != nethttp.StatusForbidden {
			t.Fatalf("denied GET %s: got %d want 403", path, w.Code)
		}
	}
}
