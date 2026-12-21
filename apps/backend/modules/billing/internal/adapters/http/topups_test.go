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

type stubTopUpRepo struct {
	err     error
	req     domain.TopUpRequest
	entry   domain.CreditEntry
	balance domain.CreditBalance
}

func (s *stubTopUpRepo) ListTenantTopUpRequests(_ context.Context, _, cursor string, _ int) (domain.TopUpRequestPage, error) {
	if cursor == "bad" {
		return domain.TopUpRequestPage{}, domain.ErrInvalidCursor
	}
	return domain.TopUpRequestPage{Items: []domain.TopUpRequest{s.req}}, s.err
}

func (s *stubTopUpRepo) CreateTopUpRequest(_ context.Context, req domain.TopUpRequest, _ domain.AuditRecord) (domain.TopUpRequest, error) {
	if s.err != nil {
		return domain.TopUpRequest{}, s.err
	}
	return req, nil
}

func (s *stubTopUpRepo) CancelTopUpRequest(_ context.Context, _ value.ID, _ string, _ time.Time, _ domain.AuditRecord) (domain.TopUpRequest, error) {
	return s.req, s.err
}

func (s *stubTopUpRepo) ListConsoleTopUpRequests(_ context.Context, _ string, _ *value.ID, _ string, _ int) (domain.TopUpRequestPage, error) {
	return domain.TopUpRequestPage{Items: []domain.TopUpRequest{s.req}}, s.err
}

func (s *stubTopUpRepo) VerifyTopUpRequest(_ context.Context, _, _, _ value.ID, _ value.Rupiah, _ string, _ value.Date, _ string, _ time.Time, _ domain.AuditRecord) (domain.TopUpRequest, error) {
	return s.req, s.err
}

func (s *stubTopUpRepo) RejectTopUpRequest(_ context.Context, _ value.ID, _, _ string, _ time.Time, _ domain.AuditRecord) (domain.TopUpRequest, error) {
	return s.req, s.err
}

func (s *stubTopUpRepo) CreateDirectTopUp(_ context.Context, _, _, _ value.ID, _ value.Rupiah, _ string, _ value.Date, _ string, _ time.Time, _ domain.AuditRecord) (domain.CreditEntry, error) {
	return s.entry, s.err
}

func (s *stubTopUpRepo) CreateAdjustment(_ context.Context, _, _ value.ID, _ domain.AdjustmentInput, _ string, _ time.Time, _ domain.AuditRecord) (domain.CreditEntry, error) {
	return s.entry, s.err
}

func (s *stubTopUpRepo) GetConsoleBalance(_ context.Context, _ value.ID) (domain.CreditBalance, error) {
	return s.balance, s.err
}

func (s *stubTopUpRepo) ListConsoleEntries(_ context.Context, _ value.ID, _ domain.CreditEntryFilter, _ string, _ int) (domain.CreditEntryPage, error) {
	return domain.CreditEntryPage{Items: []domain.CreditEntry{s.entry}}, s.err
}

func (s *stubTopUpRepo) UpdateCreditAlert(_ context.Context, _ value.ID, _ int32, _ value.Rupiah, _ string) (domain.CreditBalance, error) {
	return s.balance, s.err
}

func newTopUpTestMux(t *testing.T, repo application.TopUpRepository, allow func(huma.Context, string) bool) nethttp.Handler {
	t.Helper()
	clock := value.FixedClock{T: time.Date(2027, 1, 14, 17, 0, 0, 0, time.UTC)} // 2027-01-15 Asia/Jakarta
	mux := nethttp.NewServeMux()
	cfg := huma.DefaultConfig("billing-test", "0.1.0")
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	api := humago.New(mux, cfg)
	h := NewConsole(
		application.NewPlans(newStubPlanRepo(), nil, clock),
		application.NewTariffs(newStubTariffRepo(), clock),
		application.NewTopUps(repo, nil, clock),
		nil,
	)
	h.RegisterContracts(app.Contracts{Global: api, Unit: api, Allow: allow})
	return mux
}

func TestTopUpProblemMappingAndPermissions(t *testing.T) {
	t.Parallel()
	id := value.NewID()

	// AC-003: permission denied returns 403 for tenant top-up create & console endpoints.
	deniedMux := newTopUpTestMux(t, &stubTopUpRepo{}, func(huma.Context, string) bool { return false })
	for _, tc := range []struct{ method, path, body string }{
		{nethttp.MethodPost, "/credits/top-up-requests", `{"amount":100000}`},
		{nethttp.MethodPost, "/console/top-up-requests/" + id.String() + "/verify", `{"receivedAmount":100000,"bankReference":"TRF-1","receivedOn":"2027-01-15"}`},
		{nethttp.MethodPost, "/console/foundations/" + id.String() + "/adjustments", `{"amount":1000,"reason":"Koreksi saldo manual"}`},
	} {
		w := doConsoleReq(t, deniedMux, tc.method, tc.path, tc.body, map[string]string{"Idempotency-Key": "k1"})
		if w.Code != nethttp.StatusForbidden {
			t.Errorf("%s %s: got %d, want 403", tc.method, tc.path, w.Code)
		}
	}

	// Exact problem codes and Indonesian titles from spec 0032.
	for _, tc := range []struct {
		name      string
		repoErr   error
		method    string
		path      string
		body      string
		headers   map[string]string
		wantCode  int
		wantType  string
		wantTitle string
	}{
		{
			name:      "too-many-pending-topups",
			repoErr:   domain.ErrTooManyPendingTopUps,
			method:    nethttp.MethodPost,
			path:      "/credits/top-up-requests",
			body:      `{"amount":100000}`,
			headers:   map[string]string{"Idempotency-Key": "k1"},
			wantCode:  nethttp.StatusConflict,
			wantType:  "https://cendekia.app/problems/too-many-pending-topups",
			wantTitle: "Masih ada 3 pengajuan isi ulang yang menunggu verifikasi",
		},
		{
			name:      "topup-already-decided",
			repoErr:   domain.ErrTopUpAlreadyDecided,
			method:    nethttp.MethodPost,
			path:      "/credits/top-up-requests/" + id.String() + "/cancel",
			wantCode:  nethttp.StatusConflict,
			wantType:  "https://cendekia.app/problems/topup-already-decided",
			wantTitle: "Pengajuan ini sudah diproses",
		},
		{
			name:      "bank-reference-used",
			repoErr:   domain.ErrBankReferenceUsed,
			method:    nethttp.MethodPost,
			path:      "/console/foundations/" + id.String() + "/top-ups",
			body:      `{"receivedAmount":100000,"bankReference":"TRF-1","receivedOn":"2027-01-15"}`,
			headers:   map[string]string{"Idempotency-Key": "k1"},
			wantCode:  nethttp.StatusConflict,
			wantType:  "https://cendekia.app/problems/bank-reference-used",
			wantTitle: "Referensi transfer ini sudah dicatat",
		},
		{
			name:      "adjustment-exceeds-available",
			repoErr:   domain.ErrAdjustmentExceedsAvailable,
			method:    nethttp.MethodPost,
			path:      "/console/foundations/" + id.String() + "/adjustments",
			body:      `{"amount":-1000,"reason":"Koreksi melebihi saldo"}`,
			headers:   map[string]string{"Idempotency-Key": "k1"},
			wantCode:  nethttp.StatusUnprocessableEntity,
			wantType:  "https://cendekia.app/problems/adjustment-exceeds-available",
			wantTitle: "Koreksi melebihi saldo yang tersedia",
		},
		{
			name:      "foundation-not-found",
			repoErr:   domain.ErrFoundationNotFound,
			method:    nethttp.MethodPost,
			path:      "/console/foundations/" + id.String() + "/top-ups",
			body:      `{"receivedAmount":100000,"bankReference":"TRF-2","receivedOn":"2027-01-15"}`,
			headers:   map[string]string{"Idempotency-Key": "k1"},
			wantCode:  nethttp.StatusNotFound,
			wantType:  "https://cendekia.app/problems/foundation-not-found",
			wantTitle: "Yayasan tidak ditemukan",
		},
		{
			name:      "future receivedOn",
			method:    nethttp.MethodPost,
			path:      "/console/top-up-requests/" + id.String() + "/verify",
			body:      `{"receivedAmount":100000,"bankReference":"TRF-3","receivedOn":"2027-01-16"}`,
			headers:   map[string]string{"Idempotency-Key": "k1"},
			wantCode:  nethttp.StatusUnprocessableEntity,
			wantType:  "https://cendekia.app/problems/validation-failed",
			wantTitle: "Data belum sesuai",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newTopUpTestMux(t, &stubTopUpRepo{err: tc.repoErr}, func(huma.Context, string) bool { return true })
			ctx := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Foundation: id, Unit: id, Subject: "u1", Write: true}), "u1")
			req := httptest.NewRequestWithContext(ctx, tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			var prob app.ProblemDetails
			if w.Code != tc.wantCode || json.Unmarshal(w.Body.Bytes(), &prob) != nil ||
				prob.Type != tc.wantType || prob.Title != tc.wantTitle {
				t.Fatalf("got %d %s, want %d %s %q", w.Code, w.Body.String(), tc.wantCode, tc.wantType, tc.wantTitle)
			}
		})
	}
}
