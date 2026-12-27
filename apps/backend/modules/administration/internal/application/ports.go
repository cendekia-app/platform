// Package application runs the school office: outgoing and incoming letters, and the graduation of a school year.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

// Person is the signed-in caller.
type Person struct {
	Account value.ID
	Today   value.Date
}

// Year is the school year of a day.
type Year struct {
	ID   value.ID
	Name string
}

// Scored is one subject of a pupil's issued report card.
type Scored struct {
	Subject string
	Score   int32
}

// School is what the office asks of the modules that own people, classes and report cards.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use the school office here.
	Caller(ctx context.Context) (Person, error)
	// Head is the letterhead with the principal of that day.
	Head(ctx context.Context, on value.Date) (d.Head, error)
	// YearOn returns a FieldError for a day outside every school year.
	YearOn(ctx context.Context, on value.Date) (Year, error)
	// Roster lists the pupils of the classes on a day, by class and name.
	Roster(ctx context.Context, year value.ID, classes []value.ID, on value.Date) ([]d.Pupil, error)
	// Pupils returns ErrNotFound unless the unit knows every one of them. Their class is that of the day.
	Pupils(ctx context.Context, ids []value.ID, on value.Date) (map[value.ID]d.Pupil, error)
	// Scores are those of issued report cards, newest first.
	Scores(ctx context.Context, pupils []value.ID) (map[value.ID][]Scored, error)
	// Seen records that the caller read documents about these pupils.
	Seen(ctx context.Context, operation string, pupils []value.ID) error
}

// Change is one audited write. It never carries a name, text or mark.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Series is a sequence of document numbers. A transaction takes them in this order, so that two never wait for each other.
type Series string

const (
	IncomingSeries   Series = "incoming"
	LetterSeries     Series = "letter"
	TranscriptSeries Series = "transcript"
)

// Creation is one form submission by the signed-in account.
type Creation struct {
	By          value.ID
	Target, Key string
}

// Office is what every part of the module needs from storage.
type Office interface {
	// CreateOnce fills response on a retry, or runs create and keeps its response for seven days.
	CreateOnce(ctx context.Context, req Creation, form, response any, create func() error) (bool, error)
	Record(ctx context.Context, c Change) error
	// Number gives the next number of a series. It is lost with the transaction.
	Number(ctx context.Context, series Series, on value.Date) (string, error)
}

// Page is where a list goes on.
type Page struct {
	Before value.ID
	Limit  int
}

// LetterFilter selects letters. Empty fields select everything.
type LetterFilter struct {
	State, Search string
	Page
}

type Letters interface {
	Office
	Letters(ctx context.Context, f LetterFilter) ([]d.Letter, error)
	Letter(ctx context.Context, id value.ID, lock bool) (d.Letter, error)
	AddLetter(ctx context.Context, l d.Letter, by value.ID) error
	SaveLetter(ctx context.Context, l d.Letter) error
	RemoveLetter(ctx context.Context, id value.ID) error
}

type IncomingLetters interface {
	Office
	IncomingLetters(ctx context.Context, search string, p Page) ([]d.Incoming, error)
	IncomingLetter(ctx context.Context, id value.ID) (d.Incoming, error)
	// EarlierIncoming finds what the key registered before, or ErrNotFound.
	EarlierIncoming(ctx context.Context, by value.ID, key string) (d.Incoming, error)
	AddIncoming(ctx context.Context, i d.Incoming, by value.ID, key string) error
	SaveIncoming(ctx context.Context, i d.Incoming) error
}

// GraduationLine is a graduation in a list.
type GraduationLine struct {
	d.Graduation
	Total, Passed int32
}

type Graduations interface {
	Office
	Graduations(ctx context.Context) ([]GraduationLine, error)
	Graduation(ctx context.Context, id value.ID, lock bool) (d.Graduation, error)
	// GraduationOf is the issued graduation with only this pupil in it, or ErrNotFound.
	GraduationOf(ctx context.Context, student value.ID) (d.Graduation, error)
	// AddGraduation returns the ID the key was used for first, or ErrYearTaken.
	AddGraduation(ctx context.Context, g d.Graduation, by value.ID, key string) (value.ID, bool, error)
	// SaveGraduation returns ErrYearTaken when another graduation has the school year.
	SaveGraduation(ctx context.Context, g d.Graduation) error
}

// Store opens one transaction per use case.
type Store interface {
	Letters(ctx context.Context, write bool, fn func(Letters) error) error
	Incoming(ctx context.Context, write bool, fn func(IncomingLetters) error) error
	Graduations(ctx context.Context, write bool, fn func(Graduations) error) error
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

// firstOf cuts the extra row a list reads to learn whether more follow.
func firstOf[T any](rows []T, limit int) ([]T, bool) {
	return rows[:min(limit, len(rows))], len(rows) > limit
}
