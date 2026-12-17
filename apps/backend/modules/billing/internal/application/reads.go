package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// CreditReadRepository reads tenant-scoped credit balance, entries, and monthly
// usage inside db.InTenantBatch, relying on PostgreSQL RLS for isolation.
type CreditReadRepository interface {
	GetTenantBalance(ctx context.Context) (domain.CreditBalance, error)
	ListTenantEntries(ctx context.Context, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error)
	ListTenantUsage(ctx context.Context, from, to value.Date) ([]domain.UsageRow, error)
}

// CreditReads coordinates tenant prepaid credit read operations (spec 0032 ST-75.5).
type CreditReads struct {
	repo CreditReadRepository
}

func NewCreditReads(repo CreditReadRepository) *CreditReads {
	return &CreditReads{repo: repo}
}

// Balance returns the caller foundation's prepaid credit balance, or zero when
// no wallet exists yet (FR-021).
func (r *CreditReads) Balance(ctx context.Context) (domain.CreditBalance, error) {
	return r.repo.GetTenantBalance(ctx)
}

// Entries returns credit entries newest first, filtered by service, kind, and
// Asia/Jakarta day range; RLS restricts spending entries to readable units (FR-022).
func (r *CreditReads) Entries(ctx context.Context, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error) {
	if err := filter.Validate(); err != nil {
		return domain.CreditEntryPage{}, err
	}
	return r.repo.ListTenantEntries(ctx, filter, cursor, clampLimit(limit))
}

// Usage returns monthly credit consumption per service and per readable unit
// for a YYYY-MM calendar month in Asia/Jakarta (FR-023, AC-012).
func (r *CreditReads) Usage(ctx context.Context, month string) (domain.CreditUsage, error) {
	from, to, err := domain.ParseMonth(month)
	if err != nil {
		return domain.CreditUsage{}, err
	}
	rows, err := r.repo.ListTenantUsage(ctx, from, to)
	if err != nil {
		return domain.CreditUsage{}, err
	}
	return domain.AggregateUsage(month, rows), nil
}
