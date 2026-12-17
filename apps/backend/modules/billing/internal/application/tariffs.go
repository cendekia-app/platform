package application

import (
	"context"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const permTariffCreate = "billing.tariff.create"

// TariffRepository persists credit tariffs and records their audit entry atomically.
type TariffRepository interface {
	ListTariffs(ctx context.Context, feature domain.Feature, cursor string, limit int) (domain.CreditTariffPage, error)
	ListCurrentAndNext(ctx context.Context, today value.Date) ([]domain.ServiceTariff, error)
	CreateTariff(ctx context.Context, tariff domain.CreditTariff, createdBy string, now time.Time, rec domain.AuditRecord) (domain.CreditTariff, error)
}

// CreateTariffInput carries the fields for a new dated credit tariff (FR-003).
type CreateTariffInput struct {
	Feature       domain.Feature
	UnitLabel     string
	UnitPrice     value.Rupiah
	EffectiveFrom value.Date
}

// Tariffs coordinates credit tariff history reads and console writes (spec 0032 ST-75.3).
type Tariffs struct {
	repo  TariffRepository
	clock value.Clock
}

func NewTariffs(repo TariffRepository, clock value.Clock) *Tariffs {
	return &Tariffs{repo: repo, clock: clock}
}

func (t *Tariffs) List(ctx context.Context, feature domain.Feature, cursor string, limit int) (domain.CreditTariffPage, error) {
	if feature != "" && !domain.ValidFeature(feature) {
		return domain.CreditTariffPage{}, fmt.Errorf("%w: feature", domain.ErrInvalidTariff)
	}
	return t.repo.ListTariffs(ctx, feature, cursor, clampLimit(limit))
}

// CurrentAndNext returns each service's current tariff on today's Jakarta date
// and its next scheduled tariff when set (FR-004, FR-024).
func (t *Tariffs) CurrentAndNext(ctx context.Context) ([]domain.ServiceTariff, error) {
	return t.repo.ListCurrentAndNext(ctx, value.Today(t.clock))
}

// Create appends a future-dated tariff and records a platform-chain audit entry (FR-003, FR-026, BR-006).
func (t *Tariffs) Create(ctx context.Context, in CreateTariffInput) (domain.CreditTariff, error) {
	tariff := domain.CreditTariff{
		ID:            value.NewID(),
		Feature:       in.Feature,
		UnitLabel:     in.UnitLabel,
		UnitPrice:     in.UnitPrice,
		EffectiveFrom: in.EffectiveFrom,
	}
	if err := tariff.Validate(value.Today(t.clock)); err != nil {
		return domain.CreditTariff{}, err
	}
	rec := domain.AuditRecord{
		Action:     permTariffCreate,
		TargetType: "billing.credit_tariff",
		TargetID:   tariff.ID,
		Changes: []domain.AuditChange{
			{Field: "feature", New: string(tariff.Feature)},
			{Field: "unitLabel", New: tariff.UnitLabel},
			{Field: "unitPrice", New: int64(tariff.UnitPrice)},
			{Field: "effectiveFrom", New: tariff.EffectiveFrom.String()},
		},
	}
	return t.repo.CreateTariff(ctx, tariff, actorSubject(ctx), t.clock.Now(), rec)
}
