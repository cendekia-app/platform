package domain

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrPlanNotFound        = errors.New("billing: plan not found")
	ErrPlanExists          = errors.New("billing: plan code already exists")
	ErrPlanInUse           = errors.New("billing: plan is in use by an agreement")
	ErrPlanVersionConflict = errors.New("billing: plan version conflict")
	ErrInvalidPlan         = errors.New("billing: invalid plan")
	ErrInvalidCursor       = errors.New("billing: invalid cursor")
)

// VersionConflictError carries the resource's current version when If-Match is stale.
type VersionConflictError struct {
	CurrentVersion int32
}

func (e VersionConflictError) Error() string {
	return fmt.Sprintf("billing: plan version conflict (current version %d)", e.CurrentVersion)
}

func (e VersionConflictError) Is(target error) bool {
	return target == ErrPlanVersionConflict
}

// Plan terms matching spec 0032 and billing.plan CHECK constraint.
const (
	TermPilot    = "pilot"
	TermSemester = "semester"
	TermOneYear  = "one_year"
	TermTwoYears = "two_years"
)

const (
	MaxPlanRate          value.Rupiah = 100_000_000
	MinPlanMultiplierBP  int32        = 1
	MaxPlanMultiplierBP  int32        = 100_000
	MaxPlanFloor         value.Rupiah = 1_000_000_000
	MaxPlanOnboardingFee value.Rupiah = 1_000_000_000
)

var planCodePattern = regexp.MustCompile(`^[a-z0-9_]{2,40}$`)

// ValidPlanTerm reports whether term is one of the allowed plan terms.
func ValidPlanTerm(term string) bool {
	switch term {
	case TermPilot, TermSemester, TermOneYear, TermTwoYears:
		return true
	default:
		return false
	}
}

// Plan is a subscription plan (spec 0032 FR-001, FR-002, FR-005).
type Plan struct {
	ID                  value.ID
	Code                string
	Name                string
	Term                string
	RatePerStudentMonth value.Rupiah
	TermMultiplierBP    int32
	UnitFloorMonth      value.Rupiah
	OnboardingFee       value.Rupiah
	Active              bool
	Published           bool // shown to schools that are not customers yet (0052)
	Version             int32
}

// Validate checks all invariants of a Plan.
func (p Plan) Validate() error {
	if !planCodePattern.MatchString(p.Code) {
		return fmt.Errorf("%w: code", ErrInvalidPlan)
	}
	if len(p.Name) < 1 || len(p.Name) > 100 {
		return fmt.Errorf("%w: name", ErrInvalidPlan)
	}
	if !ValidPlanTerm(p.Term) {
		return fmt.Errorf("%w: term", ErrInvalidPlan)
	}
	if p.RatePerStudentMonth < 0 || p.RatePerStudentMonth > MaxPlanRate {
		return fmt.Errorf("%w: ratePerStudentMonth", ErrInvalidPlan)
	}
	if p.TermMultiplierBP < MinPlanMultiplierBP || p.TermMultiplierBP > MaxPlanMultiplierBP {
		return fmt.Errorf("%w: termMultiplierBp", ErrInvalidPlan)
	}
	if p.UnitFloorMonth < 0 || p.UnitFloorMonth > MaxPlanFloor {
		return fmt.Errorf("%w: unitFloorMonth", ErrInvalidPlan)
	}
	if p.OnboardingFee < 0 || p.OnboardingFee > MaxPlanOnboardingFee {
		return fmt.Errorf("%w: onboardingFee", ErrInvalidPlan)
	}
	return nil
}

// PlanPatch holds optional fields to update on a Plan (FR-002).
type PlanPatch struct {
	Name                *string
	Active              *bool
	Published           *bool
	Term                *string
	RatePerStudentMonth *value.Rupiah
	TermMultiplierBP    *int32
	UnitFloorMonth      *value.Rupiah
	OnboardingFee       *value.Rupiah
}

// Empty reports whether no field is set in the patch.
func (p PlanPatch) Empty() bool {
	return p.Name == nil && p.Active == nil && p.Published == nil && p.Term == nil &&
		p.RatePerStudentMonth == nil && p.TermMultiplierBP == nil &&
		p.UnitFloorMonth == nil && p.OnboardingFee == nil
}

// ChangesProtectedFields reports whether the patch alters any field other than
// name, active and published relative to cur (FR-002).
func (p PlanPatch) ChangesProtectedFields(cur Plan) bool {
	return (p.Term != nil && *p.Term != cur.Term) ||
		(p.RatePerStudentMonth != nil && *p.RatePerStudentMonth != cur.RatePerStudentMonth) ||
		(p.TermMultiplierBP != nil && *p.TermMultiplierBP != cur.TermMultiplierBP) ||
		(p.UnitFloorMonth != nil && *p.UnitFloorMonth != cur.UnitFloorMonth) ||
		(p.OnboardingFee != nil && *p.OnboardingFee != cur.OnboardingFee)
}

// Apply returns the updated Plan with version incremented by 1 and the list of
// field changes for audit logging. Returns ErrPlanInUse when inUse is true and
// any field other than name or active changes.
func (p PlanPatch) Apply(cur Plan, inUse bool) (Plan, []AuditChange, error) {
	if p.Empty() {
		return Plan{}, nil, fmt.Errorf("%w: empty patch", ErrInvalidPlan)
	}
	if inUse && p.ChangesProtectedFields(cur) {
		return Plan{}, nil, ErrPlanInUse
	}
	next := cur
	var changes []AuditChange
	applyField(&changes, "name", &next.Name, p.Name)
	applyField(&changes, "active", &next.Active, p.Active)
	applyField(&changes, "published", &next.Published, p.Published)
	applyField(&changes, "term", &next.Term, p.Term)
	applyRupiah(&changes, "ratePerStudentMonth", &next.RatePerStudentMonth, p.RatePerStudentMonth)
	applyField(&changes, "termMultiplierBp", &next.TermMultiplierBP, p.TermMultiplierBP)
	applyRupiah(&changes, "unitFloorMonth", &next.UnitFloorMonth, p.UnitFloorMonth)
	applyRupiah(&changes, "onboardingFee", &next.OnboardingFee, p.OnboardingFee)
	if err := next.Validate(); err != nil {
		return Plan{}, nil, err
	}
	next.Version = cur.Version + 1
	return next, changes, nil
}

func applyField[T comparable](changes *[]AuditChange, field string, dst, src *T) {
	if src != nil && *src != *dst {
		*changes = append(*changes, AuditChange{Field: field, Old: *dst, New: *src})
		*dst = *src
	}
}

func applyRupiah(changes *[]AuditChange, field string, dst, src *value.Rupiah) {
	if src != nil && *src != *dst {
		*changes = append(*changes, AuditChange{Field: field, Old: int64(*dst), New: int64(*src)})
		*dst = *src
	}
}

// PlanPage is a cursor-paginated slice of plans ordered by code.
type PlanPage struct {
	Items      []Plan
	NextCursor string
}

// AuditChange records one old -> new field transition for an audited write.
type AuditChange struct {
	Field string
	Old   any
	New   any
}

// AuditRecord describes the audit entry written atomically with a mutation (FR-026).
type AuditRecord struct {
	Action     string
	TargetType string
	TargetID   value.ID
	Changes    []AuditChange
}
