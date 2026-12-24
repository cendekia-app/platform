package application

import (
	"context"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const (
	defaultPageLimit = 50
	maxPageLimit     = 200

	permPlanCreate = "billing.plan.create"
	permPlanUpdate = "billing.plan.update"
)

// PlanRepository persists subscription plans and records their audit entry atomically.
type PlanRepository interface {
	ListPlans(ctx context.Context, cursor string, limit int) (domain.PlanPage, error)
	GetPlanByID(ctx context.Context, id value.ID) (domain.Plan, error)
	GetPlanByCode(ctx context.Context, code string) (domain.Plan, error)
	CreatePlan(ctx context.Context, plan domain.Plan, createdBy string, now time.Time, rec domain.AuditRecord) (domain.Plan, error)
	UpdatePlan(ctx context.Context, id value.ID, expectedVersion int32, next domain.Plan, now time.Time, rec domain.AuditRecord) (domain.Plan, error)
}

// PlanUsage reports whether an agreement currently names a plan code (FR-002).
// Narrow port so billing never imports entitlement.
type PlanUsage interface {
	InUse(ctx context.Context, planCode string) (bool, error)
}

// NoopPlanUsage treats every plan as unused until entitlement wires its lookup.
type NoopPlanUsage struct{}

func (NoopPlanUsage) InUse(context.Context, string) (bool, error) { return false, nil }

// CreatePlanInput carries the fields to create a plan at version 1 (FR-001).
type CreatePlanInput struct {
	Code                string
	Name                string
	Term                string
	RatePerStudentMonth value.Rupiah
	TermMultiplierBP    int32
	UnitFloorMonth      value.Rupiah
	OnboardingFee       value.Rupiah
	Active              bool
	Published           bool
}

// Plans coordinates subscription plan reads and console writes (spec 0032 ST-75.3).
type Plans struct {
	repo  PlanRepository
	usage PlanUsage
	clock value.Clock
}

func NewPlans(repo PlanRepository, usage PlanUsage, clock value.Clock) *Plans {
	if usage == nil {
		usage = NoopPlanUsage{}
	}
	return &Plans{repo: repo, usage: usage, clock: clock}
}

func (p *Plans) List(ctx context.Context, cursor string, limit int) (domain.PlanPage, error) {
	return p.repo.ListPlans(ctx, cursor, clampLimit(limit))
}

// ByID returns the plan matching id, or domain.ErrPlanNotFound (FR-025).
func (p *Plans) ByID(ctx context.Context, id value.ID) (domain.Plan, error) {
	return p.repo.GetPlanByID(ctx, id)
}

// ByCode returns the plan matching code, or domain.ErrPlanNotFound (FR-005, FR-025).
func (p *Plans) ByCode(ctx context.Context, code string) (domain.Plan, error) {
	if code == "" {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	return p.repo.GetPlanByCode(ctx, code)
}

// Create stores a new plan at version 1 and records a platform-chain audit entry (FR-001, FR-026).
func (p *Plans) Create(ctx context.Context, in CreatePlanInput) (domain.Plan, error) {
	plan := domain.Plan{
		ID:                  value.NewID(),
		Code:                in.Code,
		Name:                in.Name,
		Term:                in.Term,
		RatePerStudentMonth: in.RatePerStudentMonth,
		TermMultiplierBP:    in.TermMultiplierBP,
		UnitFloorMonth:      in.UnitFloorMonth,
		OnboardingFee:       in.OnboardingFee,
		Active:              in.Active,
		Published:           in.Published,
		Version:             1,
	}
	if err := plan.Validate(); err != nil {
		return domain.Plan{}, err
	}
	rec := domain.AuditRecord{
		Action:     permPlanCreate,
		TargetType: "billing.plan",
		TargetID:   plan.ID,
		Changes: []domain.AuditChange{
			{Field: "code", New: plan.Code},
			{Field: "name", New: plan.Name},
			{Field: "term", New: plan.Term},
			{Field: "ratePerStudentMonth", New: int64(plan.RatePerStudentMonth)},
			{Field: "termMultiplierBp", New: plan.TermMultiplierBP},
			{Field: "unitFloorMonth", New: int64(plan.UnitFloorMonth)},
			{Field: "onboardingFee", New: int64(plan.OnboardingFee)},
			{Field: "active", New: plan.Active},
			{Field: "published", New: plan.Published},
		},
	}
	return p.repo.CreatePlan(ctx, plan, actorSubject(ctx), p.clock.Now(), rec)
}

// Update applies a partial update with optimistic locking (If-Match), refuses
// price/term changes on plans named by an agreement, and records an audit entry (FR-002, FR-026).
func (p *Plans) Update(ctx context.Context, id value.ID, expectedVersion int32, patch domain.PlanPatch) (domain.Plan, error) {
	if patch.Empty() {
		return domain.Plan{}, fmt.Errorf("%w: empty patch", domain.ErrInvalidPlan)
	}
	cur, err := p.repo.GetPlanByID(ctx, id)
	if err != nil {
		return domain.Plan{}, err
	}
	if cur.Version != expectedVersion {
		return domain.Plan{}, domain.VersionConflictError{CurrentVersion: cur.Version}
	}
	var inUse bool
	if patch.ChangesProtectedFields(cur) {
		inUse, err = p.usage.InUse(ctx, cur.Code)
		if err != nil {
			return domain.Plan{}, fmt.Errorf("check plan usage: %w", err)
		}
	}
	next, changes, err := patch.Apply(cur, inUse)
	if err != nil {
		return domain.Plan{}, err
	}
	rec := domain.AuditRecord{
		Action:     permPlanUpdate,
		TargetType: "billing.plan",
		TargetID:   cur.ID,
		Changes:    changes,
	}
	return p.repo.UpdatePlan(ctx, id, expectedVersion, next, p.clock.Now(), rec)
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return defaultPageLimit
	}
	if limit > maxPageLimit {
		return maxPageLimit
	}
	return limit
}

func actorSubject(ctx context.Context) string {
	if a, ok := tenancy.ActorFrom(ctx); ok {
		return a.Subject
	}
	if s, ok := tenancy.SubjectFrom(ctx); ok {
		return s
	}
	return "system"
}
