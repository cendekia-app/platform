//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

type staticResolver struct {
	scopes map[value.ID]tenancy.Scope
}

func (r staticResolver) Resolve(_ context.Context, subject string, unit value.ID) (tenancy.Scope, error) {
	s, ok := r.scopes[unit]
	if !ok {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	s.Subject = subject
	return s, nil
}

type topUpFixture struct {
	clock          *value.FixedClock
	tenantHandler  http.Handler
	consoleHandler http.Handler
	credits        billing.Credits
	audits         *recordingAudit
	owner          *pgxpool.Pool
	scopes         map[value.ID]tenancy.Scope
}

func newTopUpFixture(t *testing.T) *topUpFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, billing.Module)

	// 2027-01-15 00:00:00 Asia/Jakarta (2027-01-14 17:00:00 UTC)
	clock := &value.FixedClock{T: time.Date(2027, 1, 14, 17, 0, 0, 0, time.UTC)}
	aud := &recordingAudit{}
	scopes := map[value.ID]tenancy.Scope{}
	resolver := staticResolver{scopes: scopes}

	// As deployed: one api, with the app login for schools and the console login for Cendekia staff.
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	handler, creds := startTopUpHandler(t, cfg, clock, aud, resolver)

	return &topUpFixture{
		clock:          clock,
		tenantHandler:  handler,
		consoleHandler: handler,
		credits:        creds,
		audits:         aud,
		owner:          d.Owner,
		scopes:         scopes,
	}
}

func startTopUpHandler(t *testing.T, cfg config.Config, clock *value.FixedClock, aud audit.Service, resolver staticResolver) (http.Handler, billing.Credits) {
	t.Helper()
	ctx := t.Context()
	var routes app.RoutesIn
	var creds billing.Credits
	a := fx.New(
		fx.NopLogger,
		app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)),
		billing.Module,
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
		fx.Provide(fx.Annotate(func() audit.Service { return aud }, fx.As(new(audit.Service)))),
		fx.Populate(&routes, &creds),
	)
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	for i, r := range routes.All {
		if r.Contracts != nil {
			orig := r.Contracts
			routes.All[i].Contracts = func(c app.Contracts) {
				c.Allow = func(huma.Context, string) bool { return true }
				orig(c)
			}
		}
	}
	h, err := app.NewHandler(app.HandlerIn{
		Log:      slog.New(slog.DiscardHandler),
		Routes:   routes.All,
		Resolver: resolver,
		Config:   config.Config{Env: config.Local, ReqTimeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h, creds
}

func (f *topUpFixture) registerUnit(foundationID value.ID) value.ID {
	unitID := value.NewID()
	f.scopes[unitID] = tenancy.Scope{Foundation: foundationID, Unit: unitID, Write: true}
	return unitID
}

func (f *topUpFixture) doTenant(t *testing.T, unitID value.ID, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := tenancy.WithSubject(t.Context(), "operator-1")
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/billing"+path, strings.NewReader(body))
	req.Header.Set("X-Unit-ID", unitID.String())
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.tenantHandler.ServeHTTP(w, req)
	return w
}

func (f *topUpFixture) doConsole(t *testing.T, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := tenancy.WithSubject(t.Context(), "console-staff-1")
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/billing"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.consoleHandler.ServeHTTP(w, req)
	return w
}

type outboxRow struct {
	Name    string
	Payload json.RawMessage
}

func (f *topUpFixture) outboxEvents(t *testing.T, name string) []outboxRow {
	t.Helper()
	rows, err := f.owner.Query(t.Context(), `SELECT name, payload FROM billing.outbox WHERE name = $1 ORDER BY occurred_at, id`, name)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (outboxRow, error) {
		var o outboxRow
		return o, r.Scan(&o.Name, &o.Payload)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// AC-001, AC-002, AC-004, AC-011: tenant top-up request lifecycle, pending limit,
// RLS isolation across foundations & sibling units, console verification, outbox, and audit.
func TestBillingTopUpLifecycleAndIsolation(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	fA := value.NewID()
	fB := value.NewID()
	unitA1 := f.registerUnit(fA)
	unitA2 := f.registerUnit(fA)
	unitB := f.registerUnit(fB)

	// AC-001: request Rp500.000
	w := f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests", `{"amount":500000}`, map[string]string{"Idempotency-Key": "r1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create request 1: %d %s", w.Code, w.Body.String())
	}
	var req1 struct {
		ID        value.ID `json:"id"`
		Reference string   `json:"reference"`
		Status    string   `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &req1); err != nil || req1.Status != "pending" || !strings.HasPrefix(req1.Reference, "KRD-") {
		t.Fatalf("req1 = %+v err=%v", req1, err)
	}

	// AC-002: 2 more pending requests succeed, 4th returns 409 too-many-pending-topups
	f.clock.T = f.clock.T.Add(time.Minute)
	w = f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests", `{"amount":100000}`, map[string]string{"Idempotency-Key": "r2"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create request 2: %d %s", w.Code, w.Body.String())
	}
	var req2 struct {
		ID value.ID `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &req2)

	f.clock.T = f.clock.T.Add(time.Minute)
	w = f.doTenant(t, unitA2, http.MethodPost, "/credits/top-up-requests", `{"amount":200000}`, map[string]string{"Idempotency-Key": "r3"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create request 3 (sibling): %d %s", w.Code, w.Body.String())
	}
	var req3 struct {
		ID value.ID `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &req3)

	w = f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests", `{"amount":300000}`, map[string]string{"Idempotency-Key": "r4"})
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "too-many-pending-topups") {
		t.Fatalf("4th pending: got %d %s", w.Code, w.Body.String())
	}

	// Tenant RLS isolation: unitB sees 0 requests and cannot cancel unitA1's request (404)
	w = f.doTenant(t, unitB, http.MethodGet, "/credits/top-up-requests", "", nil)
	var listB struct {
		Items []json.RawMessage `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &listB) != nil || len(listB.Items) != 0 {
		t.Fatalf("unitB list: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitB, http.MethodPost, "/credits/top-up-requests/"+req1.ID.String()+"/cancel", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unitB cancel unitA1: got %d want 404: %s", w.Code, w.Body.String())
	}
	// Sibling unitA1 cannot cancel unitA2's request (404)
	w = f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests/"+req3.ID.String()+"/cancel", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unitA1 cancel sibling unitA2: got %d want 404: %s", w.Code, w.Body.String())
	}

	// unitA1 cancels req2 -> 200 cancelled; repeating cancel -> 409 topup-already-decided
	w = f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests/"+req2.ID.String()+"/cancel", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"cancelled"`) {
		t.Fatalf("cancel req2: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitA1, http.MethodPost, "/credits/top-up-requests/"+req2.ID.String()+"/cancel", "", nil)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "topup-already-decided") {
		t.Fatalf("double cancel req2: %d %s", w.Code, w.Body.String())
	}

	// Console lists pending requests oldest first (req1 before req3)
	w = f.doConsole(t, http.MethodGet, "/console/top-up-requests?foundationId="+fA.String(), "", nil)
	var consoleList struct {
		Items []struct {
			ID           value.ID `json:"id"`
			FoundationID value.ID `json:"foundationId"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &consoleList) != nil ||
		len(consoleList.Items) != 2 || consoleList.Items[0].ID != req1.ID || consoleList.Items[1].ID != req3.ID {
		t.Fatalf("console list oldest-first: %d %s", w.Code, w.Body.String())
	}

	// AC-001: console verifies req1 -> status verified, balance 500000, outbox billing.credit_topped_up
	w = f.doConsole(t, http.MethodPost, "/console/top-up-requests/"+req1.ID.String()+"/verify",
		`{"receivedAmount":500000,"bankReference":"trf 2027/01/15-001","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "v1"})
	if w.Code != http.StatusOK {
		t.Fatalf("verify req1: %d %s", w.Code, w.Body.String())
	}

	w = f.doConsole(t, http.MethodGet, "/console/foundations/"+fA.String()+"/credits", "", nil)
	var bal struct {
		Balance   int64 `json:"balance"`
		Reserved  int64 `json:"reserved"`
		Available int64 `json:"available"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &bal) != nil ||
		bal.Balance != 500000 || bal.Reserved != 0 || bal.Available != 500000 {
		t.Fatalf("console balance = %d %+v", w.Code, bal)
	}

	toppedUp := f.outboxEvents(t, billing.CreditToppedUp)
	if len(toppedUp) != 1 {
		t.Fatalf("got %d credit_topped_up events, want 1", len(toppedUp))
	}
	var payload billing.CreditToppedUpV1
	if err := json.Unmarshal(toppedUp[0].Payload, &payload); err != nil ||
		payload.FoundationID != fA || payload.Amount != 500000 || payload.BalanceAfter != 500000 {
		t.Fatalf("credit_topped_up payload = %+v err=%v", payload, err)
	}

	// Console rejects req3 -> status rejected, balance unchanged
	w = f.doConsole(t, http.MethodPost, "/console/top-up-requests/"+req3.ID.String()+"/reject",
		`{"reason":"Transfer tidak ditemukan di rekening bank"}`, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"rejected"`) {
		t.Fatalf("reject req3: %d %s", w.Code, w.Body.String())
	}

	// AC-011: audit failure rolls back the transaction (direct top-up must not commit)
	f.audits.failErr = errors.New("audit down")
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+fA.String()+"/top-ups",
		`{"receivedAmount":50000,"bankReference":"TRF-ROLLBACK","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "rb1"})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("audit failure: got %d want 500", w.Code)
	}
	f.audits.failErr = nil

	// Balance is still 500000 and TRF-ROLLBACK was rolled back (can now be used)
	w = f.doConsole(t, http.MethodGet, "/console/foundations/"+fA.String()+"/credits", "", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &bal)
	if bal.Balance != 500000 {
		t.Fatalf("balance after rollback = %d, want 500000", bal.Balance)
	}
}

// AC-008: concurrent verification race + reused bank reference across paths & foundations.
func TestBillingConcurrentVerifyAndReusedBankRef(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	fA := value.NewID()
	fB := value.NewID()
	unitA := f.registerUnit(fA)

	w := f.doTenant(t, unitA, http.MethodPost, "/credits/top-up-requests", `{"amount":250000}`, map[string]string{"Idempotency-Key": "c1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var req struct {
		ID value.ID `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &req)

	// Two console staff verify the exact same request concurrently with different bank refs.
	start := make(chan struct{})
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for i, ref := range []string{"TRF-RACE-1", "TRF-RACE-2"} {
		wg.Add(1)
		go func(idx int, bankRef string) {
			defer wg.Done()
			<-start
			resp := f.doConsole(t, http.MethodPost, "/console/top-up-requests/"+req.ID.String()+"/verify",
				`{"receivedAmount":250000,"bankReference":"`+bankRef+`","receivedOn":"2027-01-15"}`,
				map[string]string{"Idempotency-Key": "race-" + string(rune('a'+idx))})
			codes <- resp.Code
		}(i, ref)
	}
	close(start)
	wg.Wait()
	close(codes)

	var okCount, conflictCount int
	for c := range codes {
		switch c {
		case http.StatusOK:
			okCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Fatalf("unexpected concurrent verify status: %d", c)
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrent verify: ok=%d conflict=%d, want 1 and 1", okCount, conflictCount)
	}

	// Direct top-up for foundation B with a fresh reference succeeds; reusing it (case-insensitive)
	// for foundation A returns 409 bank-reference-used.
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+fB.String()+"/top-ups",
		`{"receivedAmount":100000,"bankReference":"bca-2027-999","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "d1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("direct top-up fB: %d %s", w.Code, w.Body.String())
	}
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+fA.String()+"/top-ups",
		`{"receivedAmount":100000,"bankReference":"BCA-2027-999","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "d2"})
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "bank-reference-used") {
		t.Fatalf("reused bank ref across foundations: got %d %s", w.Code, w.Body.String())
	}
}

// AC-010: billing.credit_low fires once per crossing and resets after top-up lifts available >= threshold.
func TestBillingCreditLowOncePerCrossing(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	foundationID := value.NewID()
	unitID := f.registerUnit(foundationID)

	// Seed an active SMS tariff of Rp1.000 / segment effective 2027-01-01
	if _, err := f.owner.Exec(t.Context(), `
INSERT INTO billing.credit_tariff (id, feature, unit_label, unit_price, effective_from, created_by)
VALUES ($1, 'sms', 'segment', 1000, '2027-01-01', 'console')`, value.NewID()); err != nil {
		t.Fatal(err)
	}

	// 1. Direct top-up Rp60.000 (wallet created at version 1, trigger bumps to version 2)
	w := f.doConsole(t, http.MethodPost, "/console/foundations/"+foundationID.String()+"/top-ups",
		`{"receivedAmount":60000,"bankReference":"LOW-TEST-1","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "l1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("initial top-up: %d %s", w.Code, w.Body.String())
	}

	// 2. Set alert threshold to Rp50.000 using current version
	w = f.doConsole(t, http.MethodGet, "/console/foundations/"+foundationID.String()+"/credits", "", nil)
	var bal struct {
		Version int32 `json:"version"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &bal)
	w = f.doConsole(t, http.MethodPatch, "/console/foundations/"+foundationID.String()+"/credits",
		`{"lowBalanceAlert":50000}`,
		map[string]string{"If-Match": `"` + strconv.Itoa(int(bal.Version)) + `"`})
	if w.Code != http.StatusOK {
		t.Fatalf("update alert: %d %s", w.Code, w.Body.String())
	}

	// 3. Consume Rp20.000 -> available Rp40.000 (< Rp50.000) -> 1 billing.credit_low event
	scopeCtx := tenancy.With(t.Context(), f.scopes[unitID])
	r1, err := f.credits.Reserve(scopeCtx, billing.FeatureSMS, "notify.sms", "m1", 20)
	if err != nil {
		t.Fatalf("reserve 1: %v", err)
	}
	if _, err := f.credits.Consume(scopeCtx, r1.ID, 20, "ev1"); err != nil {
		t.Fatalf("consume 1: %v", err)
	}
	if evs := f.outboxEvents(t, billing.CreditLow); len(evs) != 1 {
		t.Fatalf("after drop to 40000: got %d credit_low events, want 1", len(evs))
	}

	// 4. Consume another Rp10.000 -> available Rp30.000 -> still only 1 event
	r2, err := f.credits.Reserve(scopeCtx, billing.FeatureSMS, "notify.sms", "m2", 10)
	if err != nil {
		t.Fatalf("reserve 2: %v", err)
	}
	if _, err := f.credits.Consume(scopeCtx, r2.ID, 10, "ev2"); err != nil {
		t.Fatalf("consume 2: %v", err)
	}
	if evs := f.outboxEvents(t, billing.CreditLow); len(evs) != 1 {
		t.Fatalf("after drop to 30000: got %d credit_low events, want 1", len(evs))
	}

	// 5. Top-up Rp70.000 -> available Rp100.000 (>= Rp50.000) -> resets low_alerted
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+foundationID.String()+"/top-ups",
		`{"receivedAmount":70000,"bankReference":"LOW-TEST-2","receivedOn":"2027-01-15"}`,
		map[string]string{"Idempotency-Key": "l2"})
	if w.Code != http.StatusCreated {
		t.Fatalf("second top-up: %d %s", w.Code, w.Body.String())
	}

	// 6. Negative adjustment of Rp55.000 -> available Rp45.000 (< Rp50.000) -> 2nd billing.credit_low event!
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+foundationID.String()+"/adjustments",
		`{"amount":-55000,"reason":"Koreksi pemakaian layanan manual"}`,
		map[string]string{"Idempotency-Key": "a1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("adjustment -55000: %d %s", w.Code, w.Body.String())
	}
	evs := f.outboxEvents(t, billing.CreditLow)
	if len(evs) != 2 {
		t.Fatalf("after second crossing to 45000: got %d credit_low events, want 2", len(evs))
	}
	var second billing.CreditLowV1
	if err := json.Unmarshal(evs[1].Payload, &second); err != nil ||
		second.FoundationID != foundationID || second.Available != 45000 || second.Threshold != 50000 {
		t.Fatalf("second credit_low payload = %+v err=%v", second, err)
	}

	// 7. Adjustment exceeding available Rp45.000 -> 422 adjustment-exceeds-available
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+foundationID.String()+"/adjustments",
		`{"amount":-45001,"reason":"Koreksi melebihi saldo tersedia"}`,
		map[string]string{"Idempotency-Key": "a2"})
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "adjustment-exceeds-available") {
		t.Fatalf("over-adjustment: got %d %s", w.Code, w.Body.String())
	}

	// 8. List console credit entries filtered by kind=adjustment -> 1 row
	w = f.doConsole(t, http.MethodGet, "/console/foundations/"+foundationID.String()+"/credits/entries?kind=adjustment", "", nil)
	var entries struct {
		Items []struct {
			Kind   string `json:"kind"`
			Amount int64  `json:"amount"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &entries) != nil || len(entries.Items) != 1 || entries.Items[0].Amount != -55000 {
		t.Fatalf("console entries = %d %s", w.Code, w.Body.String())
	}
}

func (staticResolver) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}

func TestBillingVerifyAgainstCancellation(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	foundation := value.NewID()
	unit := f.registerUnit(foundation)
	w := f.doTenant(t, unit, http.MethodPost, "/credits/top-up-requests", `{"amount":250000}`, map[string]string{"Idempotency-Key": "create-race"})
	var req struct {
		ID value.ID `json:"id"`
	}
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &req) != nil {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	start := make(chan struct{})
	verified := make(chan int, 1)
	go func() {
		<-start
		verified <- f.doConsole(t, http.MethodPost, "/console/top-up-requests/"+req.ID.String()+"/verify",
			`{"receivedAmount":250000,"bankReference":"TRF-CANCEL-1","receivedOn":"2027-01-15"}`, map[string]string{"Idempotency-Key": "verify-race"}).Code
	}()
	close(start)
	cancel := f.doTenant(t, unit, http.MethodPost, "/credits/top-up-requests/"+req.ID.String()+"/cancel", "", nil).Code
	verify := <-verified
	want := 0
	if verify == http.StatusOK && cancel == http.StatusConflict {
		want = 1
	} else if cancel != http.StatusOK || verify != http.StatusConflict {
		t.Fatalf("verify=%d cancel=%d", verify, cancel)
	}
	if n := len(f.outboxEvents(t, billing.CreditToppedUp)); n != want {
		t.Fatalf("credited %d times, want %d", n, want)
	}
}

// TestBillingCreditWritesReplay covers a lost response: the same key returns the first result and never writes again,
// even when both attempts arrive together.
func TestBillingCreditWritesReplay(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	foundation := value.NewID()
	unit := f.registerUnit(foundation)
	adjustments := "/console/foundations/" + foundation.String() + "/adjustments"
	key := map[string]string{"Idempotency-Key": "lost-response"}
	for _, tc := range []struct {
		name, body, changed, count string
		send                       func(body string) *httptest.ResponseRecorder
	}{
		{"adjustment", `{"amount":5000000,"reason":"Koreksi transfer yang tertinggal"}`, `{"amount":5000001,"reason":"Koreksi transfer yang tertinggal"}`,
			`SELECT count(*) FROM billing.credit_entry`,
			func(body string) *httptest.ResponseRecorder {
				return f.doConsole(t, http.MethodPost, adjustments, body, key)
			}},
		{"request", `{"amount":200000}`, `{"amount":300000}`, `SELECT count(*) FROM billing.topup_request`,
			func(body string) *httptest.ResponseRecorder {
				return f.doTenant(t, unit, http.MethodPost, "/credits/top-up-requests", body, key)
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			answers := make([]*httptest.ResponseRecorder, 4)
			var wg sync.WaitGroup
			for i := range answers {
				wg.Go(func() { answers[i] = tc.send(tc.body) })
			}
			wg.Wait()
			for _, w := range answers {
				if w.Code != http.StatusCreated || w.Body.String() != answers[0].Body.String() {
					t.Fatalf("replay: %d %s, first %s", w.Code, w.Body, answers[0].Body)
				}
			}
			if w := tc.send(tc.changed); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "idempotency-key-reused") {
				t.Fatalf("changed body: %d %s", w.Code, w.Body)
			}
			var n int
			if err := f.owner.QueryRow(t.Context(), tc.count).Scan(&n); err != nil || n != 1 {
				t.Fatalf("%d rows written, %v", n, err)
			}
		})
	}
	var balance int64
	if err := f.owner.QueryRow(t.Context(), `SELECT balance FROM billing.credit_wallet WHERE foundation_id=$1`, foundation).Scan(&balance); err != nil || balance != 5000000 {
		t.Fatalf("balance %d, %v", balance, err)
	}
}
