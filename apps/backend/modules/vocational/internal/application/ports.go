// Package application runs internships and competency tests over the facts of other modules and the module's own store.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

const (
	ReadPartner      = "vocational.partner.read"
	ManagePartner    = "vocational.partner.update"
	ReadPlacement    = "vocational.placement.read"
	ManagePlacement  = "vocational.placement.update"
	Supervise        = "vocational.supervision.update"
	ReadCompetency   = "vocational.competency.read"
	ManageCompetency = "vocational.competency.update"
	ReadProgress     = "vocational.progress.read"
	WriteJournal     = "vocational.journal.update"

	// shownDays is how long a placement stays in the list after it ended.
	shownDays = 730
)

// Caller is the signed-in person. All means the permission covers the whole unit. Staff is zero without a staff record.
type Caller struct {
	Account, Staff value.ID
	At             time.Time
	Today          value.Date
	All            bool
}

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// Active answers which of these are active students of the unit.
	Active(ctx context.Context, students []value.ID) (map[value.ID]bool, error)
	// Names leaves out a student the unit does not know.
	Names(ctx context.Context, students []value.ID) (map[value.ID]string, error)
	// Card is how a school document names a student on a day. Class is empty outside a class.
	Card(ctx context.Context, student value.ID, on value.Date) (Card, error)
	// CanSupervise answers ErrNotFound for staff who do not work here on the day.
	CanSupervise(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, students []value.ID) error
}

type Card struct{ NISN, Class string }

// Change is what a write leaves in the audit log. Fields never hold a name or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Recorder interface {
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
}

// Session is one transaction in the caller's scope.
type Session interface {
	PartnerSession
	PlacementSession
	CompetencySession
	Recorder
}

// Saves store version x.Version over the one before it, or answer a VersionError.
type PartnerSession interface {
	Partners(ctx context.Context) ([]d.Partner, error)
	Partner(ctx context.Context, id value.ID) (d.Partner, error)
	SavePartner(ctx context.Context, p d.Partner) error
	Vacancies(ctx context.Context) ([]d.Vacancy, error)
	Vacancy(ctx context.Context, id value.ID) (d.Vacancy, error)
	SaveVacancy(ctx context.Context, v d.Vacancy) error
}

// PlacementRow is a placement with what the school did for it.
type PlacementRow struct {
	d.Placement
	d.Follow
	PartnerName string
}

type PlacementSession interface {
	// Placements lists those that ended on or after a day, of one supervisor or of everybody.
	Placements(ctx context.Context, supervisor *value.ID, since value.Date) ([]PlacementRow, error)
	Placement(ctx context.Context, id value.ID) (d.Placement, error)
	// HoldPlacements lets one write at a time decide who is where, until the transaction ends.
	HoldPlacements(ctx context.Context) error
	PlacementsOf(ctx context.Context, students []value.ID) ([]d.Placement, error)
	AddPlacements(ctx context.Context, rows []d.Placement, by value.ID, at time.Time) error
	SavePlacement(ctx context.Context, p d.Placement) error
	CancelPlacement(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error

	// Journal answers the entries of a placement, newest first.
	Journal(ctx context.Context, placement value.ID) ([]d.Entry, error)
	// MarkRead locks an entry, and answers ErrJournalChanged when it is no longer at that version.
	MarkRead(ctx context.Context, placement value.ID, day value.Date, version int32, by value.ID, at time.Time) error
	Visits(ctx context.Context, placement value.ID) ([]d.Visit, error)
	SaveVisit(ctx context.Context, placement value.ID, v d.Visit, by value.ID, at time.Time) error
	// Assessment has version 0 before somebody recorded one.
	Assessment(ctx context.Context, placement value.ID) (d.Assessment, error)
	// GoalsAt answers the goals of the newest assessment at a partner, none before the first.
	GoalsAt(ctx context.Context, partner value.ID) ([]string, error)
	SaveAssessment(ctx context.Context, placement value.ID, a d.Assessment, by value.ID, at time.Time) error
}

// TestRow is a line of the list of tests.
type TestRow struct {
	d.Test
	Students, Competent int32
	Judged              bool
}

type CompetencySession interface {
	Tests(ctx context.Context) ([]TestRow, error)
	Test(ctx context.Context, id value.ID) (d.Test, error)
	// SaveTest answers ErrTestExists for the same scheme, day and examiner.
	SaveTest(ctx context.Context, t d.Test) error
	CancelTest(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error
	Results(ctx context.Context, test value.ID) ([]d.Result, error)
	// Sit replaces who sits the test.
	Sit(ctx context.Context, test value.ID, students []value.ID) error
	SaveResults(ctx context.Context, test value.ID, results []d.Result, by value.ID, at time.Time) error
}
