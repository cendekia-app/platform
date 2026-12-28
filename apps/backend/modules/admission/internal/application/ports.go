// Package application runs an intake from the first wave to the last student.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// School is what admission asks of the modules that own people, years and accounts.
type School interface {
	// Caller is the signed-in staff member, or ErrOff when the unit does not use admission yet.
	Caller(ctx context.Context) (d.Person, error)
	// Staff is the signed-in staff member of any unit; what the unit may do is checked apart (0057/BR-005).
	Staff(ctx context.Context) (d.Person, error)
	// Year describes a school year and one of its grade levels in the unit.
	Year(ctx context.Context, year, grade value.ID) (d.Year, error)
	// StaffNames maps staff to names; one that is gone is left out.
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen records that the caller read these records of a kind, such as admission.application.
	Seen(ctx context.Context, operation, kind string, records []value.ID) error
	// Online returns ErrOff when a unit does not take families online.
	Online(ctx context.Context, unit value.ID) error
	// Central returns ErrCentralOff when a unit takes no part in the admissions of its foundation (0057).
	Central(ctx context.Context, unit value.ID) error
	// Biodata is the catalogue of personal questions that people owns (0059/FR-001).
	Biodata() []form.Part
	// Level is the level of the caller's school, such as smp.
	Level(ctx context.Context) (string, error)
	// Sensitive returns ErrSensitive when the caller may not read, or write, answers about health, income or document numbers.
	Sensitive(ctx context.Context, write bool) error
	// ReadsAll reports whether the caller reads every application, not only those in a session they hold.
	ReadsAll(ctx context.Context) (bool, error)
	// Examines refuses a staff member who cannot hold a session now.
	Examines(ctx context.Context, staff value.ID) error
	// UnitName is the name of the caller's school.
	UnitName(ctx context.Context) (string, error)
}

// Filter selects applications of one wave, by number.
type Filter struct {
	Intake value.ID
	Status []d.Status
	Query  string
	After  int32
	Limit  int32
	Today  value.Date
}

// Refusal is why people did not make a student of an application.
type Refusal struct{ Code, Message string }

// Change is one audited write. It never carries a name.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Submissions are what families sent online, as the office works on them (0039).
type Submissions interface {
	Portal(ctx context.Context) (d.Portal, error)
	SavePortal(ctx context.Context, p d.Portal) error
	// Submissions lists those of a wave without phone or photos, oldest first.
	Submissions(ctx context.Context, intake value.ID) ([]d.Submission, error)
	Submission(ctx context.Context, id value.ID) (d.Submission, error)
	// HoldSubmission locks the family's row after the wave. The family can change it without locking the wave.
	HoldSubmission(ctx context.Context, id value.ID) (d.Submission, error)
	// Twin reports whether another undecided submission of the unit names the same child.
	Twin(ctx context.Context, s d.Submission) (bool, error)
	SaveSubmission(ctx context.Context, s d.Submission) error
	RenewCode(ctx context.Context, id value.ID, code d.Digest) error
}

// AnswerBook keeps what families wrote, sealed one part at a time (0059/BR-003).
type AnswerBook interface {
	Answers(ctx context.Context, of d.Owner) ([]d.Answers, error)
	// AnswersOf reads those of several owners, by the ID of their record.
	AnswersOf(ctx context.Context, of []d.Owner) (map[value.ID][]d.Answers, error)
	// HoldAnswers makes everybody who writes the answers of one child take turns until the transaction ends.
	HoldAnswers(ctx context.Context, of d.Owner) error
	// Agreements reads what guardians agreed to, by application.
	Agreements(ctx context.Context, applications []value.ID) (map[value.ID][]d.Agreement, error)
	Agree(ctx context.Context, application value.ID, rows []d.Agreement) error
	// SaveAnswers replaces one part. A part without answers is removed.
	SaveAnswers(ctx context.Context, of d.Owner, a d.Answers, now time.Time) error
}

type Session interface {
	Submissions
	AnswerBook
	StepBook
	// Intakes lists waves with their counts, newest first. A zero ID lists them all; one wave comes with its seat moves.
	Intakes(ctx context.Context, id value.ID, today value.Date) ([]d.Intake, error)
	// Hold locks a wave until the transaction ends and returns it as it stands.
	Hold(ctx context.Context, id value.ID, today value.Date) (d.Intake, error)
	// Replay returns what an earlier request with this key created, or ErrReused when the request differs.
	Replay(ctx context.Context, table string, account value.ID, key, hash string) (*value.ID, error)
	AddIntake(ctx context.Context, i d.Intake, key, hash string) error
	SaveIntake(ctx context.Context, i d.Intake) error
	AddSeatMove(ctx context.Context, m d.SeatMove) error

	// Applications lists the applications of a wave without phone or history.
	Applications(ctx context.Context, f Filter) ([]d.Application, error)
	// Application reads one with phone and history.
	Application(ctx context.Context, id value.ID) (d.Application, error)
	// Known reports whether another live application of the unit names the same child for the same year.
	Known(ctx context.Context, i d.Intake, a d.Application, today value.Date) (bool, error)
	// AddApplication gives the next number of the wave, which the caller holds.
	AddApplication(ctx context.Context, i d.Intake, a *d.Application, key, hash string) error
	SaveApplication(ctx context.Context, a d.Application) error
	// Touch gives an application its next version after its answers changed.
	Touch(ctx context.Context, id value.ID) error
	// Move saves where an application stands and appends the change.
	Move(ctx context.Context, a d.Application, e d.Event) error

	// Selection is the latest proposal of a wave with its rows, nil when there is none.
	Selection(ctx context.Context, intake value.ID) (*d.Selection, error)
	AddSelection(ctx context.Context, s d.Selection) error
	DecideSelection(ctx context.Context, s d.Selection) error

	// Enrol makes a student and guardian of an application, all or nothing. A refusal changes nothing.
	Enrol(ctx context.Context, i d.Intake, a d.Application, confirmed bool) (value.ID, *Refusal, error)
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

// Photos keeps the photos families send, each under a name fixed by the unit, the document and the submission.
type Photos interface {
	Link(ctx context.Context, unit, submission value.ID, document string) (string, error)
}

type Service struct {
	School School
	Store  Store
	Photos Photos // nil without storage
	Clock  value.Clock
}

func (s *Service) today() value.Date { return value.Today(s.Clock) }

// catalogue is every question a wave may ask.
func (s *Service) catalogue() []form.Part { return d.Catalogue(s.School.Biodata()) }

// Sections is the form of a wave with its questions written out.
func (s *Service) Sections(i d.Intake) []d.Section { return i.Form.Sections(s.catalogue()) }
