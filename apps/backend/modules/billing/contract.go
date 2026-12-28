package billing

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Permissions of the billing operations (spec 0032, Contract). access grants
// them to roles; console permissions are held only by console_staff.
const (
	PermPlanRead     = "billing.plan.read"
	PermPlanCreate   = "billing.plan.create"
	PermPlanUpdate   = "billing.plan.update"
	PermTariffRead   = "billing.tariff.read"
	PermTariffCreate = "billing.tariff.create"
	PermCreditRead   = "billing.credit.read"
	PermCreditAdjust = "billing.credit.adjust"
	PermTopUpCreate  = "billing.topup.create"
	PermTopUpVerify  = "billing.topup.verify"
)

// InvoicesFlag lets Cendekia bill the foundation of a unit (spec 0051). It is read per unit.
const InvoicesFlag = "billing.subscription_invoices"

// SignupFlag opens the public price page and sign-up (spec 0052). It is global.
const SignupFlag = "billing.self_serve_signup"

// QuestionsFlag lets staff of a unit send questions to Cendekia from the app (spec 0030).
const QuestionsFlag = "billing.support_questions"

// Errors returned through Plans and Credits.
var (
	ErrPlanNotFound        = domain.ErrPlanNotFound
	ErrInsufficientCredit  = domain.ErrInsufficientCredit
	ErrServiceUnavailable  = domain.ErrServiceUnavailable
	ErrOverConsume         = domain.ErrOverConsume
	ErrReservationSettled  = domain.ErrReservationSettled
	ErrInvalidQuantity     = domain.ErrInvalidQuantity
	ErrReservationNotFound = domain.ErrReservationNotFound
)

// Feature is a paid service sold as prepaid credit.
type Feature = domain.Feature

const (
	FeatureAI       = domain.FeatureAI
	FeatureWhatsApp = domain.FeatureWhatsApp
	FeatureSMS      = domain.FeatureSMS
)

// Plan is a subscription plan's public fields.
type Plan struct {
	ID                  value.ID
	Code                string
	Name                string
	Term                string // "pilot", "semester", "one_year", "two_years"
	RatePerStudentMonth value.Rupiah
	TermMultiplierBP    int32 // basis points; 9000 is x0.9
	UnitFloorMonth      value.Rupiah
	OnboardingFee       value.Rupiah
	Active              bool
}

// Plans is consumed by entitlement to validate an agreement's plan code (0006).
type Plans interface {
	// Plan returns the plan with code, or ErrPlanNotFound.
	Plan(ctx context.Context, code string) (Plan, error)
}

// Reservation is credit held for a service before delivery.
type Reservation = domain.Reservation
type SettlementKind = domain.SettlementKind
type Settlement = domain.Settlement

const (
	SettlementConsume = domain.SettlementConsume
	SettlementRelease = domain.SettlementRelease
)

// Credits is consumed by modules that deliver a paid service. The unit and
// foundation come from ctx's tenancy scope. source is "<module>.<what>" (e.g.
// "notify.whatsapp"); sourceRef is the caller's stable reference, so a retry
// from the same unit returns the first reservation. evidenceRef (1 to 100
// characters) is the provider's id for a consume and the failure reference for
// a release; replaying the recorded disposition returns its Settlement
// (FR-011a).
//
// This pilot contract settles by quantity at the reserved tariff, which is
// exact while credits are sold at cost; spec 0018's SettleExtra replaces it.
type Credits interface {
	// Reserve holds quantity (1 to 1.000.000) at the current tariff, or returns
	// ErrInvalidQuantity, ErrServiceUnavailable or ErrInsufficientCredit.
	Reserve(ctx context.Context, f Feature, source, sourceRef string, quantity int32) (Reservation, error)
	// Consume settles a reservation with the quantity used (0 to reserved), or
	// returns ErrInvalidQuantity, ErrOverConsume or ErrReservationSettled.
	Consume(ctx context.Context, reservation value.ID, quantityUsed int32, evidenceRef string) (Settlement, error)
	// Release returns a reservation in full, or ErrReservationSettled.
	Release(ctx context.Context, reservation value.ID, evidenceRef string) (Settlement, error)
}

// DeploymentApprovals returns the current eligible decision under the foundation
// lock shared by activation and deployment readiness changes (spec 0002).
type DeploymentApprovals interface {
	DeploymentClearance(ctx context.Context, foundation, unit value.ID) (value.ID, error)
}
