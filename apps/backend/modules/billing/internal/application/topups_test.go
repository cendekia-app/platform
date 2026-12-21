package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type fakeTopUpRepo struct {
	requests map[value.ID]domain.TopUpRequest
	bankRefs map[string]bool
	wallets  map[value.ID]domain.CreditBalance
	entries  []domain.CreditEntry
	audits   []domain.AuditRecord
	lastBank string
}

func newFakeTopUpRepo() *fakeTopUpRepo {
	return &fakeTopUpRepo{
		requests: map[value.ID]domain.TopUpRequest{},
		bankRefs: map[string]bool{},
		wallets:  map[value.ID]domain.CreditBalance{},
	}
}

func (f *fakeTopUpRepo) ListTenantTopUpRequests(_ context.Context, status, _ string, _ int) (domain.TopUpRequestPage, error) {
	var out []domain.TopUpRequest
	for _, r := range f.requests {
		if status == "" || r.Status == status {
			out = append(out, r)
		}
	}
	return domain.TopUpRequestPage{Items: out}, nil
}

func (f *fakeTopUpRepo) CreateTopUpRequest(_ context.Context, req domain.TopUpRequest, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	pending := 0
	for _, r := range f.requests {
		if r.Status == domain.TopUpStatusPending {
			pending++
		}
	}
	if pending >= domain.MaxPendingTopUpRequests {
		return domain.TopUpRequest{}, domain.ErrTooManyPendingTopUps
	}
	f.requests[req.ID] = req
	f.audits = append(f.audits, rec)
	return req, nil
}

func (f *fakeTopUpRepo) CancelTopUpRequest(_ context.Context, id value.ID, decidedBy string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	r, ok := f.requests[id]
	if !ok {
		return domain.TopUpRequest{}, domain.ErrTopUpRequestNotFound
	}
	if r.Status != domain.TopUpStatusPending {
		return domain.TopUpRequest{}, domain.ErrTopUpAlreadyDecided
	}
	r.Status = domain.TopUpStatusCancelled
	r.DecidedBy = decidedBy
	r.DecidedAt = &now
	r.Version++
	f.requests[id] = r
	f.audits = append(f.audits, rec)
	return r, nil
}

func (f *fakeTopUpRepo) ListConsoleTopUpRequests(_ context.Context, status string, foundationID *value.ID, _ string, _ int) (domain.TopUpRequestPage, error) {
	var out []domain.TopUpRequest
	for _, r := range f.requests {
		if r.Status != status {
			continue
		}
		if foundationID != nil && r.FoundationID != *foundationID {
			continue
		}
		out = append(out, r)
	}
	return domain.TopUpRequestPage{Items: out}, nil
}

func (f *fakeTopUpRepo) VerifyTopUpRequest(_ context.Context, id, fundingID, entryID value.ID, amount value.Rupiah, bankRef string, receivedOn value.Date, actor string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	r, ok := f.requests[id]
	if !ok {
		return domain.TopUpRequest{}, domain.ErrTopUpRequestNotFound
	}
	if r.Status != domain.TopUpStatusPending {
		return domain.TopUpRequest{}, domain.ErrTopUpAlreadyDecided
	}
	if f.bankRefs[bankRef] {
		return domain.TopUpRequest{}, domain.ErrBankReferenceUsed
	}
	f.bankRefs[bankRef] = true
	f.lastBank = bankRef
	r.Status = domain.TopUpStatusVerified
	r.DecidedBy = actor
	r.DecidedAt = &now
	r.FundingID = &fundingID
	r.ReceivedAmount = &amount
	r.ReceivedOn = &receivedOn
	r.Version++
	f.requests[id] = r
	w := f.wallets[r.FoundationID]
	if w.Version == 0 {
		w.Version = 1
	}
	w.Balance += amount
	w.Available = w.Balance - w.Reserved
	w.Version++
	f.wallets[r.FoundationID] = w
	f.entries = append(f.entries, domain.CreditEntry{
		ID: entryID, FoundationID: r.FoundationID, Kind: domain.EntryKindTopUp,
		Amount: amount, Source: "console.topup", SourceRef: fundingID.String(), CreatedAt: now,
	})
	f.audits = append(f.audits, rec)
	return r, nil
}

func (f *fakeTopUpRepo) RejectTopUpRequest(_ context.Context, id value.ID, reason, actor string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	r, ok := f.requests[id]
	if !ok {
		return domain.TopUpRequest{}, domain.ErrTopUpRequestNotFound
	}
	if r.Status != domain.TopUpStatusPending {
		return domain.TopUpRequest{}, domain.ErrTopUpAlreadyDecided
	}
	r.Status = domain.TopUpStatusRejected
	r.DecidedBy = actor
	r.DecidedAt = &now
	r.RejectReason = reason
	r.Version++
	f.requests[id] = r
	f.audits = append(f.audits, rec)
	return r, nil
}

func (f *fakeTopUpRepo) CreateDirectTopUp(_ context.Context, foundationID, fundingID, entryID value.ID, amount value.Rupiah, bankRef string, _ value.Date, _ string, now time.Time, rec domain.AuditRecord) (domain.CreditEntry, error) {
	if f.bankRefs[bankRef] {
		return domain.CreditEntry{}, domain.ErrBankReferenceUsed
	}
	f.bankRefs[bankRef] = true
	f.lastBank = bankRef
	w := f.wallets[foundationID]
	if w.Version == 0 {
		w.Version = 1
	}
	w.Balance += amount
	w.Available = w.Balance - w.Reserved
	w.Version++
	f.wallets[foundationID] = w
	e := domain.CreditEntry{
		ID: entryID, FoundationID: foundationID, Kind: domain.EntryKindTopUp,
		Amount: amount, Source: "console.topup", SourceRef: fundingID.String(), CreatedAt: now,
	}
	f.entries = append(f.entries, e)
	f.audits = append(f.audits, rec)
	return e, nil
}

func (f *fakeTopUpRepo) CreateAdjustment(_ context.Context, foundationID, entryID value.ID, adj domain.AdjustmentInput, _ string, now time.Time, rec domain.AuditRecord) (domain.CreditEntry, error) {
	amount, reason := adj.Amount, adj.Reason
	w := f.wallets[foundationID]
	if w.Version == 0 {
		w.Version = 1
	}
	if w.Available+amount < 0 {
		return domain.CreditEntry{}, domain.ErrAdjustmentExceedsAvailable
	}
	w.Balance += amount
	w.Available = w.Balance - w.Reserved
	w.Version++
	f.wallets[foundationID] = w
	e := domain.CreditEntry{
		ID: entryID, FoundationID: foundationID, Kind: domain.EntryKindAdjustment,
		Amount: amount, Source: "console.adjustment", SourceRef: entryID.String(), Reason: reason, CreatedAt: now,
	}
	f.entries = append(f.entries, e)
	f.audits = append(f.audits, rec)
	return e, nil
}

func (f *fakeTopUpRepo) GetConsoleBalance(_ context.Context, foundationID value.ID) (domain.CreditBalance, error) {
	w, ok := f.wallets[foundationID]
	if !ok {
		return domain.ZeroBalance(), nil
	}
	return w, nil
}

func (f *fakeTopUpRepo) ListConsoleEntries(_ context.Context, foundationID value.ID, _ domain.CreditEntryFilter, _ string, _ int) (domain.CreditEntryPage, error) {
	var out []domain.CreditEntry
	for _, e := range f.entries {
		if e.FoundationID == foundationID {
			out = append(out, e)
		}
	}
	return domain.CreditEntryPage{Items: out}, nil
}

func (f *fakeTopUpRepo) UpdateCreditAlert(_ context.Context, foundationID value.ID, expectedVersion int32, alert value.Rupiah, auditAction string) (domain.CreditBalance, error) {
	w, ok := f.wallets[foundationID]
	if !ok {
		w = domain.ZeroBalance()
	}
	if w.Version != expectedVersion {
		return domain.CreditBalance{}, domain.VersionConflictError{CurrentVersion: w.Version}
	}
	old := w.LowBalanceAlert
	w.LowBalanceAlert = alert
	w.Low = alert > 0 && w.Available < alert
	w.Version++
	f.wallets[foundationID] = w
	f.audits = append(f.audits, domain.AuditRecord{
		Action:     auditAction,
		TargetType: "billing.credit_wallet",
		TargetID:   foundationID,
		Changes:    []domain.AuditChange{{Field: "lowBalanceAlert", Old: int64(old), New: int64(alert)}},
	})
	return w, nil
}

type fakeFoundationLookup struct {
	known map[value.ID]bool
}

func (l fakeFoundationLookup) Exists(_ context.Context, id value.ID) (bool, error) {
	return l.known[id], nil
}

func TestTopUpRequestValidationAndLimit(t *testing.T) {
	t.Parallel()
	// 2027-01-15 00:00:00 Asia/Jakarta
	clock := value.FixedClock{T: time.Date(2027, 1, 14, 17, 0, 0, 0, time.UTC)}
	ctx := tenancy.WithSubject(t.Context(), "operator-1")

	for _, tc := range []struct {
		name    string
		amount  value.Rupiah
		wantErr error
	}{
		{"below min", 9_999, domain.ErrInvalidTopUp},
		{"exact min", 10_000, nil},
		{"exact max", 50_000_000, nil},
		{"above max", 50_000_001, domain.ErrInvalidTopUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewTopUps(newFakeTopUpRepo(), nil, clock)
			got, err := svc.CreateRequest(ctx, tc.amount, "key")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("CreateRequest(%d) err = %v, want %v", tc.amount, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				if !strings.HasPrefix(got.Reference, "KRD-") || len(got.Reference) != 12 {
					t.Fatalf("unexpected reference %q", got.Reference)
				}
				if got.Status != domain.TopUpStatusPending || got.Version != 1 {
					t.Fatalf("got = %+v", got)
				}
			}
		})
	}

	// AC-002: 3 pending max, 4th refused; cancelling one frees a slot.
	repo := newFakeTopUpRepo()
	svc := NewTopUps(repo, nil, clock)
	var first value.ID
	for i := range 3 {
		req, err := svc.CreateRequest(ctx, 100_000, "key")
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		if i == 0 {
			first = req.ID
		}
	}
	if _, err := svc.CreateRequest(ctx, 100_000, "key"); !errors.Is(err, domain.ErrTooManyPendingTopUps) {
		t.Fatalf("4th pending: got %v, want ErrTooManyPendingTopUps", err)
	}
	if _, err := svc.CancelRequest(ctx, first); err != nil {
		t.Fatalf("cancel first: %v", err)
	}
	if _, err := svc.CancelRequest(ctx, first); !errors.Is(err, domain.ErrTopUpAlreadyDecided) {
		t.Fatalf("double cancel: got %v, want ErrTopUpAlreadyDecided", err)
	}
	if _, err := svc.CreateRequest(ctx, 100_000, "key"); err != nil {
		t.Fatalf("create after cancel: %v", err)
	}
}

func TestTopUpVerificationDirectTopUpAndAdjustment(t *testing.T) {
	t.Parallel()
	// 2027-01-15 00:00:00 Asia/Jakarta
	clock := value.FixedClock{T: time.Date(2027, 1, 14, 17, 0, 0, 0, time.UTC)}
	today, _ := value.ParseDate("2027-01-15")
	tomorrow, _ := value.ParseDate("2027-01-16")
	ctx := tenancy.WithSubject(t.Context(), "console-1")

	knownFoundation := value.NewID()
	unknownFoundation := value.NewID()
	repo := newFakeTopUpRepo()
	svc := NewTopUps(repo, fakeFoundationLookup{known: map[value.ID]bool{knownFoundation: true}}, clock)

	// AC-001: request -> verify -> balance rises
	req, err := svc.CreateRequest(ctx, 500_000, "key")
	if err != nil {
		t.Fatal(err)
	}
	// Transfer validation: future date and bad bank refs rejected
	for _, tc := range []struct {
		name string
		in   domain.TransferInput
	}{
		{"zero amount", domain.TransferInput{ReceivedAmount: 0, BankReference: "TRF-001", ReceivedOn: today}},
		{"leading space", domain.TransferInput{ReceivedAmount: 100, BankReference: " TRF-001", ReceivedOn: today}},
		{"trailing space", domain.TransferInput{ReceivedAmount: 100, BankReference: "TRF-001 ", ReceivedOn: today}},
		{"double space", domain.TransferInput{ReceivedAmount: 100, BankReference: "TRF  001", ReceivedOn: today}},
		{"bad char", domain.TransferInput{ReceivedAmount: 100, BankReference: "TRF;001", ReceivedOn: today}},
		{"future date", domain.TransferInput{ReceivedAmount: 100, BankReference: "TRF-001", ReceivedOn: tomorrow}},
	} {
		t.Run("invalid verify/"+tc.name, func(t *testing.T) {
			if _, err := svc.VerifyRequest(ctx, req.ID, tc.in); !errors.Is(err, domain.ErrInvalidTopUp) {
				t.Fatalf("got %v, want ErrInvalidTopUp", err)
			}
		})
	}

	verified, err := svc.VerifyRequest(ctx, req.ID, domain.TransferInput{
		ReceivedAmount: 500_000,
		BankReference:  "trf 2027/01/15-001",
		ReceivedOn:     today,
	})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verified.Status != domain.TopUpStatusVerified || repo.lastBank != "TRF 2027/01/15-001" {
		t.Fatalf("verified = %+v lastBank = %q", verified, repo.lastBank)
	}
	// AC-008: double verify -> ErrTopUpAlreadyDecided
	if _, err := svc.VerifyRequest(ctx, req.ID, domain.TransferInput{
		ReceivedAmount: 500_000, BankReference: "TRF-NEW", ReceivedOn: today,
	}); !errors.Is(err, domain.ErrTopUpAlreadyDecided) {
		t.Fatalf("double verify: got %v, want ErrTopUpAlreadyDecided", err)
	}
	// AC-008: direct top-up with same bank reference (case-insensitive) -> ErrBankReferenceUsed
	if _, err := svc.CreateDirectTopUp(ctx, knownFoundation, domain.TransferInput{
		ReceivedAmount: 500_000, BankReference: "TRF 2027/01/15-001", ReceivedOn: today,
	}); !errors.Is(err, domain.ErrBankReferenceUsed) {
		t.Fatalf("reused bank ref: got %v, want ErrBankReferenceUsed", err)
	}
	// Unknown foundation -> ErrFoundationNotFound
	if _, err := svc.CreateDirectTopUp(ctx, unknownFoundation, domain.TransferInput{
		ReceivedAmount: 100_000, BankReference: "TRF-OTHER", ReceivedOn: today,
	}); !errors.Is(err, domain.ErrFoundationNotFound) {
		t.Fatalf("unknown foundation top-up: got %v, want ErrFoundationNotFound", err)
	}
	if _, err := svc.CreateAdjustment(ctx, unknownFoundation, domain.AdjustmentInput{
		Amount: 10_000, Reason: "Koreksi saldo untuk yayasan",
	}); !errors.Is(err, domain.ErrFoundationNotFound) {
		t.Fatalf("unknown foundation adjustment: got %v, want ErrFoundationNotFound", err)
	}

	// Adjustment validation
	if _, err := svc.CreateAdjustment(ctx, knownFoundation, domain.AdjustmentInput{Amount: 0, Reason: "Koreksi nol tidak boleh"}); !errors.Is(err, domain.ErrInvalidAdjustment) {
		t.Fatalf("zero adjustment: got %v, want ErrInvalidAdjustment", err)
	}
	if _, err := svc.CreateAdjustment(ctx, knownFoundation, domain.AdjustmentInput{Amount: 1000, Reason: "pendek"}); !errors.Is(err, domain.ErrInvalidAdjustment) {
		t.Fatalf("short reason: got %v, want ErrInvalidAdjustment", err)
	}
	if _, err := svc.CreateAdjustment(ctx, knownFoundation, domain.AdjustmentInput{Amount: -1000, Reason: "Koreksi melebihi saldo"}); !errors.Is(err, domain.ErrAdjustmentExceedsAvailable) {
		t.Fatalf("over adjustment: got %v, want ErrAdjustmentExceedsAvailable", err)
	}

	// Reject validation
	req2, _ := svc.CreateRequest(ctx, 200_000, "key")
	if _, err := svc.RejectRequest(ctx, req2.ID, "singkat"); !errors.Is(err, domain.ErrInvalidTopUp) {
		t.Fatalf("short reject reason: got %v, want ErrInvalidTopUp", err)
	}
	if _, err := svc.RejectRequest(ctx, req2.ID, "Transfer tidak ditemukan di rekening"); err != nil {
		t.Fatalf("reject: %v", err)
	}

	// AC-010: UpdateCreditAlert optimistic lock
	bal, err := svc.UpdateCreditAlert(ctx, knownFoundation, 1, 50_000)
	if err != nil || bal.LowBalanceAlert != 50_000 || bal.Version != 2 {
		t.Fatalf("update alert: %+v err=%v", bal, err)
	}
	if _, err := svc.UpdateCreditAlert(ctx, knownFoundation, 1, 25_000); !errors.Is(err, domain.ErrPlanVersionConflict) {
		t.Fatalf("stale alert version: got %v, want version conflict", err)
	}

	// AC-011: Verify audit actions recorded
	wantActions := []string{
		permTopUpCreate,  // req 1
		permTopUpVerify,  // verify req 1
		permTopUpCreate,  // req 2
		permTopUpVerify,  // reject req 2
		permCreditAdjust, // alert update
	}
	if len(repo.audits) != len(wantActions) {
		t.Fatalf("got %d audits, want %d", len(repo.audits), len(wantActions))
	}
	for i, want := range wantActions {
		if repo.audits[i].Action != want {
			t.Errorf("audit[%d].Action = %q, want %q", i, repo.audits[i].Action, want)
		}
	}
}
