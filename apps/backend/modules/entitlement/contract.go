package entitlement

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

var (
	// ErrModuleNotActive maps to 403 module-not-active.
	ErrModuleNotActive = app.ErrModuleNotActive
	// ErrModuleReadOnly maps to 403 module-read-only.
	ErrModuleReadOnly = app.ErrModuleReadOnly
	// ErrQuotaExceeded maps to 422 student-quota-exceeded.
	ErrQuotaExceeded = errors.New("entitlement: student quota exceeded")
	// ErrPlanNotFound indicates a planCode unknown to billing.
	ErrPlanNotFound = errors.New("entitlement: unknown plan")
	// ErrAgreementNotFound means that no agreement has the ID.
	ErrAgreementNotFound = domain.ErrNotFound
	// ErrConsoleUnconfigured is returned by RunNotices when CONSOLE_DATABASE_URL is empty.
	ErrConsoleUnconfigured = errors.New("entitlement: notices require CONSOLE_DATABASE_URL")
)

// PlanLookup verifies agreement plan codes through billing without creating a
// module import cycle.
type PlanLookup interface {
	PlanExists(ctx context.Context, code string) (bool, error)
}

// PlanBinder attaches billing's PlanLookup after module construction.
type PlanBinder interface {
	BindPlans(PlanLookup)
}

// ActiveUnit is the scope a scheduled worker needs for an active module.
type ActiveUnit = postgres.ActiveUnit

// ActiveUnits reads the same agreement bounds as State, including units with no transactions.
func ActiveUnits(ctx context.Context, consoleURL, module string, on value.Date) ([]ActiveUnit, error) {
	pool, err := db.OpenConsolePool(ctx, consoleURL, 1)
	if err != nil {
		return nil, err
	}
	if pool.Pool == nil {
		return nil, ErrConsoleUnconfigured
	}
	defer pool.Pool.Close()
	return postgres.ActiveUnits(ctx, pool, module, on)
}

// State is a module's entitlement state for one unit on one day.
type State string

const (
	Active    State = "active"
	ReadOnly  State = "read_only"
	NotActive State = "not_active"
)

// QuotaError wraps ErrQuotaExceeded with the numbers the problem shows.
type QuotaError struct{ Limit, Active, Adding int32 }

func (e *QuotaError) Error() string {
	return fmt.Sprintf("%v: limit %d, active %d, adding %d", ErrQuotaExceeded, e.Limit, e.Active, e.Adding)
}

func (e *QuotaError) Unwrap() error { return ErrQuotaExceeded }

// Service is entitlement's contract for other modules.
type Service interface {
	// Check is the guard: the unit comes from ctx's tenancy scope, today from value.Clock in Asia/Jakarta.
	// module is an entitlement key (a manifest name or "core"); write is false for GET and HEAD.
	Check(ctx context.Context, module string, write bool) error
	// StudentCap returns the active agreement quota for the authorised foundation on the given day.
	StudentCap(ctx context.Context, foundation org.FoundationID, on value.Date) (int32, error)
	// State answers for any unit and day, for foundation-wide reads (FR-011) and reports.
	State(ctx context.Context, unit org.UnitID, module string, on value.Date) (State, error)
	// CheckStudentQuota is called by people inside its admitting transaction, under its per-foundation lock, with
	// the foundation-wide active count before the change. It records the check (FR-013) and returns a *QuotaError
	// (errors.Is ErrQuotaExceeded), ErrModuleNotActive, ErrModuleReadOnly or nil.
	CheckStudentQuota(ctx context.Context, active, adding int32, on value.Date) error
}

// Coverage is what an agreement lets its units use: for every unit the days with at least one module besides core.
type Coverage = domain.Coverage

// Period is a run of days, both ends included.
type Period = domain.DateRange

// Agreements reads agreements for the console's billing work.
type Agreements interface {
	Coverage(ctx context.Context, agreement value.ID) (Coverage, error) // ErrAgreementNotFound when it does not exist
}

// ActivationGuard lets a module refuse its own activation (FR-005). Modules register guards with the
// application container; entitlement never imports them.
type ActivationGuard interface {
	Module() string
	Allow(ctx context.Context, unit org.UnitID, startsOn value.Date) error // *GuardRefusal to refuse
}

// GuardRefusal is an ActivationGuard's refusal. Code is kebab-case, e.g. "savings-not-cleared".
type GuardRefusal struct{ Code string }

func (r *GuardRefusal) Error() string { return "entitlement: activation refused: " + r.Code }

// Seeder installs the job's synthetic agreement in console scope.
type Seeder interface {
	Seed(ctx context.Context, foundation, unit value.ID) error
}

type activationKey struct{}

// ActivationTx lets a guard hold its decision lock until the activation commits.
func ActivationTx(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value(activationKey{}).(pgx.Tx)
	return tx
}

// Unwrap preserves the specific refusal for consumers that return an RFC 9457 problem.
func (r *GuardRefusal) Unwrap() error {
	if r.Code == "savings-not-cleared" {
		return &app.ProblemDetails{Status: 409, Type: "https://cendekia.app/problems/savings-not-cleared", Title: "Tabungan belum dapat digunakan di sekolah ini"}
	}
	return &app.ProblemDetails{Status: 409, Type: "https://cendekia.app/problems/activation-precondition-failed", Title: "Syarat aktivasi modul belum terpenuhi", Errors: []app.ProblemDetail{{Message: r.Code}}}
}
