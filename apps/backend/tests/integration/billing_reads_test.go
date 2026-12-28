//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

// AC-004 & AC-016: cross-foundation RLS isolation and sibling-unit RLS isolation
// on balance, entries (with filters & cursor pagination), usage, and requests.
func TestBillingTenantReadsAndIsolationIntegration(t *testing.T) {
	t.Parallel()
	f := newTopUpFixture(t)
	// Start at 2027-03-10 05:00 UTC (2027-03-10 12:00 Asia/Jakarta).
	f.clock.T = time.Date(2027, 3, 10, 5, 0, 0, 0, time.UTC)

	foundA, foundB := value.NewID(), value.NewID()
	unitA1 := f.registerUnit(foundA)
	unitA2 := f.registerUnit(foundA)
	unitB1 := f.registerUnit(foundB)

	// Read-only board scope on foundation A / unitA1.
	boardA := value.NewID()
	f.scopes[boardA] = tenancy.Scope{Foundation: foundA, Unit: unitA1, Write: false}

	// FR-021: zero balance before any wallet exists.
	w := f.doTenant(t, unitA1, http.MethodGet, "/credits/balance", "", nil)
	var bal struct {
		Balance         int64 `json:"balance"`
		Reserved        int64 `json:"reserved"`
		Available       int64 `json:"available"`
		LowBalanceAlert int64 `json:"lowBalanceAlert"`
		Low             bool  `json:"low"`
		Version         int32 `json:"version"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &bal) != nil || bal.Balance != 0 || bal.Version != 1 || bal.Low {
		t.Fatalf("initial zero balance = %d %s", w.Code, w.Body.String())
	}

	// Create tariffs: current (2027-03-01) and next (2027-03-20) for whatsapp; current for sms; none for ai.
	for _, q := range []struct {
		feat, unit string
		price      int64
		date       string
	}{
		{"whatsapp", "message", 500, "2027-03-01"},
		{"whatsapp", "message", 650, "2027-03-20"},
		{"sms", "segment", 350, "2027-03-01"},
	} {
		if _, err := f.owner.Exec(t.Context(), `
INSERT INTO billing.credit_tariff (id, feature, unit_label, unit_price, effective_from, created_by)
VALUES ($1, $2, $3, $4, $5, 'seed')`, value.NewID(), q.feat, q.unit, q.price, q.date); err != nil {
			t.Fatal(err)
		}
	}

	// FR-024 & AC-009: listCreditTariffs returns current and next per service.
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/tariffs", "", nil)
	var tariffResp struct {
		Items []struct {
			Feature string `json:"feature"`
			Current *struct {
				UnitPrice     int64  `json:"unitPrice"`
				EffectiveFrom string `json:"effectiveFrom"`
			} `json:"current"`
			Next *struct {
				UnitPrice     int64  `json:"unitPrice"`
				EffectiveFrom string `json:"effectiveFrom"`
			} `json:"next"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &tariffResp) != nil || len(tariffResp.Items) != 3 {
		t.Fatalf("tariffs = %d %s", w.Code, w.Body.String())
	}
	if tariffResp.Items[0].Feature != "ai" || tariffResp.Items[0].Current != nil || tariffResp.Items[0].Next != nil {
		t.Fatalf("ai tariff = %+v", tariffResp.Items[0])
	}
	if tariffResp.Items[1].Feature != "whatsapp" || tariffResp.Items[1].Current == nil || tariffResp.Items[1].Current.UnitPrice != 500 ||
		tariffResp.Items[1].Next == nil || tariffResp.Items[1].Next.UnitPrice != 650 {
		t.Fatalf("whatsapp tariff = %+v", tariffResp.Items[1])
	}
	if tariffResp.Items[2].Feature != "sms" || tariffResp.Items[2].Current == nil || tariffResp.Items[2].Current.UnitPrice != 350 || tariffResp.Items[2].Next != nil {
		t.Fatalf("sms tariff = %+v", tariffResp.Items[2])
	}

	// Fund foundation A (Rp500.000) and foundation B (Rp900.000), and create a pending request in B.
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+foundA.String()+"/top-ups",
		`{"receivedAmount":500000,"bankReference":"TRF-READ-A","receivedOn":"2027-03-10"}`,
		map[string]string{"Idempotency-Key": "read-topup-a"})
	if w.Code != http.StatusCreated {
		t.Fatalf("topup A: %d %s", w.Code, w.Body.String())
	}
	w = f.doConsole(t, http.MethodPost, "/console/foundations/"+foundB.String()+"/top-ups",
		`{"receivedAmount":900000,"bankReference":"TRF-READ-B","receivedOn":"2027-03-10"}`,
		map[string]string{"Idempotency-Key": "read-topup-b"})
	if w.Code != http.StatusCreated {
		t.Fatalf("topup B: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitB1, http.MethodPost, "/credits/top-up-requests", `{"amount":50000}`,
		map[string]string{"Idempotency-Key": "read-req-b"})
	if w.Code != http.StatusCreated {
		t.Fatalf("request B: %d %s", w.Code, w.Body.String())
	}

	// Spend in unitA1 (March: 4 whatsapp = Rp2.000, 2 sms = Rp700), unitA2 (March: 6 whatsapp = Rp3.000),
	// and unitB1 (March: 10 whatsapp = Rp5.000).
	spend := func(u, foundationID value.ID, feat billing.Feature, ref string, qty int32) {
		t.Helper()
		ctx := tenancy.With(t.Context(), tenancy.Scope{Foundation: foundationID, Unit: u, Write: true, Subject: "worker"})
		res, err := f.credits.Reserve(ctx, feat, "notify.test", ref, qty)
		if err != nil {
			t.Fatalf("reserve %s: %v", ref, err)
		}
		if _, err := f.credits.Consume(ctx, res.ID, qty, "ev-"+ref); err != nil {
			t.Fatalf("consume %s: %v", ref, err)
		}
	}
	f.clock.T = time.Date(2027, 3, 12, 5, 0, 0, 0, time.UTC)
	spend(unitA1, foundA, billing.FeatureWhatsApp, "mar-a1-wa", 4)
	f.clock.T = time.Date(2027, 3, 13, 5, 0, 0, 0, time.UTC)
	spend(unitA1, foundA, billing.FeatureSMS, "mar-a1-sms", 2)
	f.clock.T = time.Date(2027, 3, 14, 5, 0, 0, 0, time.UTC)
	spend(unitA2, foundA, billing.FeatureWhatsApp, "mar-a2-wa", 6)
	spend(unitB1, foundB, billing.FeatureWhatsApp, "mar-b1-wa", 10)

	// April consumption in unitA1 (should NOT appear in 2027-03 usage).
	f.clock.T = time.Date(2027, 4, 2, 5, 0, 0, 0, time.UTC)
	spend(unitA1, foundA, billing.FeatureWhatsApp, "apr-a1-wa", 8)

	// AC-004: unitA1 sees ONLY foundation A's balance (500000 - 2000 - 700 - 3000 - 5200 = 489100, with April priced at the 2027-03-20 tariff of 650), never B's.
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/balance", "", nil)
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &bal) != nil || bal.Balance != 489100 || bal.Reserved != 0 || bal.Available != 489100 {
		t.Fatalf("balance A = %d %s", w.Code, w.Body.String())
	}

	// AC-004: unitA1 sees 0 top-up requests (B's request is invisible).
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/top-up-requests", "", nil)
	var reqs struct {
		Items []struct{ ID value.ID } `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &reqs) != nil || len(reqs.Items) != 0 {
		t.Fatalf("requests A = %d %s (want 0)", w.Code, w.Body.String())
	}

	// AC-004 & AC-016: unitA1 entries include foundation A's topup (unitId nil) + unitA1's spending entries only;
	// NO entry of unitA2 (sibling) and NO entry of foundation B!
	var allA1 []struct {
		ID        value.ID  `json:"id"`
		Kind      string    `json:"kind"`
		UnitID    *value.ID `json:"unitId"`
		SourceRef string    `json:"sourceRef"`
	}
	cursor := ""
	for {
		path := "/credits/entries?limit=3"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		w = f.doTenant(t, unitA1, http.MethodGet, path, "", nil)
		var page struct {
			Items []struct {
				ID        value.ID  `json:"id"`
				Kind      string    `json:"kind"`
				UnitID    *value.ID `json:"unitId"`
				SourceRef string    `json:"sourceRef"`
			} `json:"items"`
			NextCursor string `json:"nextCursor"`
		}
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &page) != nil {
			t.Fatalf("entries page = %d %s", w.Code, w.Body.String())
		}
		allA1 = append(allA1, page.Items...)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	// unitA1 should see: 1 topup + 3*(reserve+consume) = 7 entries.
	if len(allA1) != 7 {
		t.Fatalf("unitA1 entries count = %d, want 7", len(allA1))
	}
	for _, e := range allA1 {
		if e.UnitID != nil && *e.UnitID != unitA1 {
			t.Fatalf("unitA1 leaked entry for unit %s (ref %s)", e.UnitID, e.SourceRef)
		}
	}

	// Filter by feature=sms & kind=consume -> 1 entry.
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/entries?feature=sms&kind=consume&from=2027-03-01&to=2027-03-31", "", nil)
	var smsPage struct {
		Items []struct {
			Kind    string `json:"kind"`
			Feature string `json:"feature"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &smsPage) != nil || len(smsPage.Items) != 1 || smsPage.Items[0].Feature != "sms" {
		t.Fatalf("filtered entries = %d %s", w.Code, w.Body.String())
	}

	// AC-012 & AC-016: unitA1 reads 2027-03 usage -> sees ONLY unitA1 (4 wa = 2000, 2 sms = 700), NOT unitA2 or unitB1 or April.
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/usage?month=2027-03", "", nil)
	var usageResp struct {
		Month    string `json:"month"`
		Services []struct {
			Feature  string `json:"feature"`
			Quantity int64  `json:"quantity"`
			Amount   int64  `json:"amount"`
			Units    []struct {
				UnitID   value.ID `json:"unitId"`
				Quantity int64    `json:"quantity"`
				Amount   int64    `json:"amount"`
			} `json:"units"`
		} `json:"services"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &usageResp) != nil || len(usageResp.Services) != 3 {
		t.Fatalf("usage A1 = %d %s", w.Code, w.Body.String())
	}
	if usageResp.Services[1].Feature != "whatsapp" || usageResp.Services[1].Quantity != 4 || usageResp.Services[1].Amount != 2000 || len(usageResp.Services[1].Units) != 1 || usageResp.Services[1].Units[0].UnitID != unitA1 {
		t.Fatalf("usage A1 whatsapp = %+v", usageResp.Services[1])
	}
	if usageResp.Services[2].Feature != "sms" || usageResp.Services[2].Quantity != 2 || usageResp.Services[2].Amount != 700 {
		t.Fatalf("usage A1 sms = %+v", usageResp.Services[2])
	}

	// AC-012 & AC-016: unitA2 reads 2027-03 usage -> sees ONLY unitA2 (6 wa = 3000, 0 sms), NOT unitA1 or unitB1 or April.
	w = f.doTenant(t, unitA2, http.MethodGet, "/credits/usage?month=2027-03", "", nil)
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &usageResp) != nil {
		t.Fatalf("usage A2 = %d %s", w.Code, w.Body.String())
	}
	if usageResp.Services[1].Quantity != 6 || usageResp.Services[1].Amount != 3000 || len(usageResp.Services[1].Units) != 1 || usageResp.Services[1].Units[0].UnitID != unitA2 {
		t.Fatalf("usage A2 whatsapp = %+v, want qty=6 amount=3000 for unitA2", usageResp.Services[1])
	}
	if usageResp.Services[2].Quantity != 0 || usageResp.Services[2].Amount != 0 || len(usageResp.Services[2].Units) != 0 {
		t.Fatalf("usage A2 sms = %+v, want 0", usageResp.Services[2])
	}

	// Read-only board scope can read foundation balance and usage.
	w = f.doTenant(t, boardA, http.MethodGet, "/credits/balance", "", nil)
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &bal) != nil || bal.Balance != 489100 {
		t.Fatalf("boardA balance = %d %s", w.Code, w.Body.String())
	}

	// AC-012: invalid-month returns 422.
	w = f.doTenant(t, unitA1, http.MethodGet, "/credits/usage?month=2027-13", "", nil)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("usage 2027-13 = %d, want 422", w.Code)
	}

	// FR-025: tenant reads plan by code (lookupPlan) and by id (getPlan), 404 when missing.
	w = f.doConsole(t, http.MethodPost, "/console/plans",
		`{"code":"pilot_2027","name":"Paket Pilot 2027","term":"pilot","ratePerStudentMonth":2500,"termMultiplierBp":10000,"unitFloorMonth":0,"onboardingFee":0}`,
		map[string]string{"Idempotency-Key": "read-plan-1"})
	var createdPlan struct {
		ID   value.ID `json:"id"`
		Code string   `json:"code"`
	}
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &createdPlan) != nil {
		t.Fatalf("create plan: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitA1, http.MethodGet, "/plans/lookup?code=pilot_2027", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("lookupPlan: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitA1, http.MethodGet, "/plans/"+createdPlan.ID.String(), "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("getPlan: %d %s", w.Code, w.Body.String())
	}
	w = f.doTenant(t, unitA1, http.MethodGet, "/plans/"+value.NewID().String(), "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing getPlan: %d %s", w.Code, w.Body.String())
	}
}
