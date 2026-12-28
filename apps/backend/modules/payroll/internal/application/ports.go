// Package application keeps how staff are paid, runs a month from draft to payment and shows payslips.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Permissions the service checks for reach.
const (
	readSetup  = "payroll.setup.read"
	writeSetup = "payroll.setup.update"
	readRun    = "payroll.run.read"
	writeRun   = "payroll.run.update"
	approveRun = "payroll.run.approve"
	readOwn    = "payroll.payslip.read"
)

// Person is the signed-in caller.
type Person struct {
	roster.Caller
	Account value.ID
	Today   value.Date
}

// Colleague is a member of staff who works in the unit.
type Colleague struct {
	ID        value.ID
	Name      string
	Positions []string
}

// School is what payroll asks of the modules that own people and lessons.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use payroll here.
	Caller(ctx context.Context, permission string) (Person, error)
	// Colleagues lists who worked in the unit on the first or the last day, by name.
	Colleagues(ctx context.Context, first, last value.Date) ([]Colleague, error)
	// StaffNames leaves out who has no record in the unit.
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Lessons counts the lesson hours each teacher recorded as taught.
	Lessons(ctx context.Context, first, last value.Date) (map[value.ID]int32, error)
	// Seen records that the caller read these people's records.
	Seen(ctx context.Context, operation, target string, staff []value.ID) error
}

// Change is one audited write. It never carries a name or an amount of a person.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Trail interface {
	Record(ctx context.Context, c Change) error
}

// Terms is how the school pays: its components, its people and the rates.
type Terms interface {
	Trail
	Components(ctx context.Context) ([]d.Component, error)
	// AddComponent returns the component the key was used for first, and whether this request added it.
	AddComponent(ctx context.Context, c d.Component, by value.ID, key string) (d.Component, bool, error)
	SaveComponent(ctx context.Context, c d.Component) error
	// Setups reads one person, or the whole unit for a zero ID.
	Setups(ctx context.Context, staff value.ID) ([]d.Setup, error)
	SaveSetup(ctx context.Context, s d.Setup, by value.ID) error
	// Rates are those in force on the first day of a month.
	Rates(ctx context.Context, month value.Date) (d.Rates, error)
	NationalRates(ctx context.Context) ([]d.NationalRate, error)
	// SchoolRates lists what the school entered, the latest month first.
	SchoolRates(ctx context.Context) ([]d.SchoolRates, error)
	SaveSchoolRates(ctx context.Context, r d.SchoolRates, by value.ID) error
}

// Runs is everything that changes or reads the pay of a month.
type Runs interface {
	Terms
	// Hold makes other writes about runs of the unit wait until the transaction ends.
	Hold(ctx context.Context) error
	// Runs lists all runs, the latest month first.
	Runs(ctx context.Context) ([]d.Run, error)
	// Totals adds up the slips of every run, the latest month first.
	Totals(ctx context.Context) ([]RunSummary, error)
	Run(ctx context.Context, id value.ID) (d.Run, error)
	// RunOf finds what a key added before, or ErrNotFound.
	RunOf(ctx context.Context, by value.ID, key string) (d.Run, error)
	AddRun(ctx context.Context, r d.Run, key string) error
	SaveRun(ctx context.Context, r d.Run) error
	Slips(ctx context.Context, runs ...value.ID) (map[value.ID][]d.Slip, error)
	// PutSlips replaces the slips of the people in the list. With all, slips of others leave the run.
	PutSlips(ctx context.Context, run value.ID, slips []d.Slip, all bool) error
	// SoFar adds up the finished months of a year before a month for everybody who was a permanent employee.
	SoFar(ctx context.Context, month value.Date) (map[value.ID]d.SoFar, error)
	// PaidSlips are what one person was paid, the latest month first.
	PaidSlips(ctx context.Context, staff value.ID) ([]Payslip, error)
}

// Payslip is a slip with the month it belongs to.
type Payslip struct {
	d.Slip
	Run    value.ID
	Month  value.Date
	PaidOn value.Date
}

// Store opens one transaction in the caller's unit. A write needs the audit trail.
type Store interface {
	Terms(ctx context.Context, write bool, fn func(Terms) error) error
	Runs(ctx context.Context, write bool, fn func(Runs) error) error
}

type Service struct {
	School School
	Store  Store
}

// atVersion refuses a write from an old version.
func atVersion(current, read int32) error {
	if current != read {
		return &d.VersionError{Current: current}
	}
	return nil
}
