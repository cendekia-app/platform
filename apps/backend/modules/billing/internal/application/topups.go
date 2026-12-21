package application

import (
	"context"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const (
	permTopUpCreate  = "billing.topup.create"
	permTopUpVerify  = "billing.topup.verify"
	permCreditAdjust = "billing.credit.adjust"
)

// FoundationLookup checks whether a foundation exists (FR-018).
// Narrow port so billing stays decoupled from org's internals.
type FoundationLookup interface {
	Exists(ctx context.Context, foundationID value.ID) (bool, error)
}

// NoopFoundationLookup treats every foundation as existing when org.Service is not wired.
type NoopFoundationLookup struct{}

func (NoopFoundationLookup) Exists(context.Context, value.ID) (bool, error) { return true, nil }

// TopUpRepository persists top-up requests, direct top-ups, adjustments,
// console balance/entry reads, outbox events, and audit records atomically.
type TopUpRepository interface {
	ListTenantTopUpRequests(ctx context.Context, status, cursor string, limit int) (domain.TopUpRequestPage, error)
	CreateTopUpRequest(ctx context.Context, req domain.TopUpRequest, rec domain.AuditRecord) (domain.TopUpRequest, error)
	CancelTopUpRequest(ctx context.Context, id value.ID, decidedBy string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error)

	ListConsoleTopUpRequests(ctx context.Context, status string, foundationID *value.ID, cursor string, limit int) (domain.TopUpRequestPage, error)
	VerifyTopUpRequest(ctx context.Context, id, fundingID, entryID value.ID, amount value.Rupiah, bankRef string, receivedOn value.Date, actor string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error)
	RejectTopUpRequest(ctx context.Context, id value.ID, reason, actor string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error)
	CreateDirectTopUp(ctx context.Context, foundationID, fundingID, entryID value.ID, amount value.Rupiah, bankRef string, receivedOn value.Date, actor string, now time.Time, rec domain.AuditRecord) (domain.CreditEntry, error)
	CreateAdjustment(ctx context.Context, foundationID, entryID value.ID, adj domain.AdjustmentInput, actor string, now time.Time, rec domain.AuditRecord) (domain.CreditEntry, error)
	GetConsoleBalance(ctx context.Context, foundationID value.ID) (domain.CreditBalance, error)
	ListConsoleEntries(ctx context.Context, foundationID value.ID, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error)
	UpdateCreditAlert(ctx context.Context, foundationID value.ID, expectedVersion int32, alert value.Rupiah, auditAction string) (domain.CreditBalance, error)
}

// TopUps coordinates tenant top-up requests and console funding/adjustment operations (spec 0032 ST-75.4).
type TopUps struct {
	repo        TopUpRepository
	foundations FoundationLookup
	clock       value.Clock
}

func NewTopUps(repo TopUpRepository, foundations FoundationLookup, clock value.Clock) *TopUps {
	if foundations == nil {
		foundations = NoopFoundationLookup{}
	}
	return &TopUps{repo: repo, foundations: foundations, clock: clock}
}

func (s *TopUps) ListTenantRequests(ctx context.Context, status, cursor string, limit int) (domain.TopUpRequestPage, error) {
	if status != "" && !domain.ValidTopUpStatus(status) {
		return domain.TopUpRequestPage{}, fmt.Errorf("%w: status", domain.ErrInvalidFilter)
	}
	return s.repo.ListTenantTopUpRequests(ctx, status, cursor, clampLimit(limit))
}

func (s *TopUps) CreateRequest(ctx context.Context, amount value.Rupiah, key string) (domain.TopUpRequest, error) {
	if err := domain.ValidateTopUpRequestAmount(amount); err != nil {
		return domain.TopUpRequest{}, err
	}
	ref, err := domain.GenerateTopUpReference()
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	req := domain.TopUpRequest{
		ID:          value.NewID(),
		Reference:   ref,
		Amount:      amount,
		Status:      domain.TopUpStatusPending,
		RequestedBy: actorSubject(ctx),
		RequestKey:  key,
		RequestedAt: s.clock.Now(),
		Version:     1,
	}
	rec := domain.AuditRecord{
		Action:     permTopUpCreate,
		TargetType: "billing.topup_request",
		TargetID:   req.ID,
		Changes: []domain.AuditChange{
			{Field: "reference", New: req.Reference},
			{Field: "amount", New: int64(req.Amount)},
			{Field: "status", New: req.Status},
		},
	}
	return s.repo.CreateTopUpRequest(ctx, req, rec)
}

func (s *TopUps) CancelRequest(ctx context.Context, id value.ID) (domain.TopUpRequest, error) {
	rec := domain.AuditRecord{
		Action:     permTopUpCreate,
		TargetType: "billing.topup_request",
		TargetID:   id,
		Changes: []domain.AuditChange{
			{Field: "status", Old: domain.TopUpStatusPending, New: domain.TopUpStatusCancelled},
		},
	}
	return s.repo.CancelTopUpRequest(ctx, id, actorSubject(ctx), s.clock.Now(), rec)
}

func (s *TopUps) ListConsoleRequests(ctx context.Context, status string, foundationID *value.ID, cursor string, limit int) (domain.TopUpRequestPage, error) {
	if status == "" {
		status = domain.TopUpStatusPending
	}
	if !domain.ValidTopUpStatus(status) {
		return domain.TopUpRequestPage{}, fmt.Errorf("%w: status", domain.ErrInvalidFilter)
	}
	return s.repo.ListConsoleTopUpRequests(ctx, status, foundationID, cursor, clampLimit(limit))
}

func (s *TopUps) VerifyRequest(ctx context.Context, id value.ID, transfer domain.TransferInput) (domain.TopUpRequest, error) {
	bankRef, err := transfer.Validate(value.Today(s.clock))
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	fundingID := value.NewID()
	entryID := value.NewID()
	rec := domain.AuditRecord{
		Action:     permTopUpVerify,
		TargetType: "billing.topup_request",
		TargetID:   id,
		Changes: []domain.AuditChange{
			{Field: "status", Old: domain.TopUpStatusPending, New: domain.TopUpStatusVerified},
			{Field: "fundingId", New: fundingID.String()},
			{Field: "receivedAmount", New: int64(transfer.ReceivedAmount)},
			{Field: "bankReference", New: bankRef},
			{Field: "receivedOn", New: transfer.ReceivedOn.String()},
		},
	}
	return s.repo.VerifyTopUpRequest(ctx, id, fundingID, entryID, transfer.ReceivedAmount, bankRef, transfer.ReceivedOn, actorSubject(ctx), s.clock.Now(), rec)
}

func (s *TopUps) RejectRequest(ctx context.Context, id value.ID, reason string) (domain.TopUpRequest, error) {
	if err := domain.ValidateRejectReason(reason); err != nil {
		return domain.TopUpRequest{}, err
	}
	rec := domain.AuditRecord{
		Action:     permTopUpVerify,
		TargetType: "billing.topup_request",
		TargetID:   id,
		Changes: []domain.AuditChange{
			{Field: "status", Old: domain.TopUpStatusPending, New: domain.TopUpStatusRejected},
			{Field: "rejectReason", New: reason},
		},
	}
	return s.repo.RejectTopUpRequest(ctx, id, reason, actorSubject(ctx), s.clock.Now(), rec)
}

func (s *TopUps) CreateDirectTopUp(ctx context.Context, foundationID value.ID, transfer domain.TransferInput) (domain.CreditEntry, error) {
	bankRef, err := transfer.Validate(value.Today(s.clock))
	if err != nil {
		return domain.CreditEntry{}, err
	}
	exists, err := s.foundations.Exists(ctx, foundationID)
	if err != nil {
		return domain.CreditEntry{}, fmt.Errorf("check foundation: %w", err)
	}
	if !exists {
		return domain.CreditEntry{}, domain.ErrFoundationNotFound
	}
	fundingID := value.NewID()
	entryID := value.NewID()
	rec := domain.AuditRecord{
		Action:     permTopUpVerify,
		TargetType: "billing.credit_entry",
		TargetID:   entryID,
		Changes: []domain.AuditChange{
			{Field: "foundationId", New: foundationID.String()},
			{Field: "fundingId", New: fundingID.String()},
			{Field: "receivedAmount", New: int64(transfer.ReceivedAmount)},
			{Field: "bankReference", New: bankRef},
			{Field: "receivedOn", New: transfer.ReceivedOn.String()},
		},
	}
	return s.repo.CreateDirectTopUp(ctx, foundationID, fundingID, entryID, transfer.ReceivedAmount, bankRef, transfer.ReceivedOn, actorSubject(ctx), s.clock.Now(), rec)
}

func (s *TopUps) CreateAdjustment(ctx context.Context, foundationID value.ID, adj domain.AdjustmentInput) (domain.CreditEntry, error) {
	if err := adj.Validate(); err != nil {
		return domain.CreditEntry{}, err
	}
	exists, err := s.foundations.Exists(ctx, foundationID)
	if err != nil {
		return domain.CreditEntry{}, fmt.Errorf("check foundation: %w", err)
	}
	if !exists {
		return domain.CreditEntry{}, domain.ErrFoundationNotFound
	}
	entryID := value.NewID()
	rec := domain.AuditRecord{
		Action:     permCreditAdjust,
		TargetType: "billing.credit_entry",
		TargetID:   entryID,
		Changes: []domain.AuditChange{
			{Field: "foundationId", New: foundationID.String()},
			{Field: "amount", New: int64(adj.Amount)},
			{Field: "reason", New: adj.Reason},
		},
	}
	return s.repo.CreateAdjustment(ctx, foundationID, entryID, adj, actorSubject(ctx), s.clock.Now(), rec)
}

func (s *TopUps) GetConsoleBalance(ctx context.Context, foundationID value.ID) (domain.CreditBalance, error) {
	return s.repo.GetConsoleBalance(ctx, foundationID)
}

func (s *TopUps) ListConsoleEntries(ctx context.Context, foundationID value.ID, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error) {
	if err := filter.Validate(); err != nil {
		return domain.CreditEntryPage{}, err
	}
	return s.repo.ListConsoleEntries(ctx, foundationID, filter, cursor, clampLimit(limit))
}

func (s *TopUps) UpdateCreditAlert(ctx context.Context, foundationID value.ID, expectedVersion int32, alert value.Rupiah) (domain.CreditBalance, error) {
	if err := domain.ValidateLowBalanceAlert(alert); err != nil {
		return domain.CreditBalance{}, err
	}
	return s.repo.UpdateCreditAlert(ctx, foundationID, expectedVersion, alert, permCreditAdjust)
}
