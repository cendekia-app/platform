// Package application lets a school judge itself and plan and record its operational grant.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

// Person is the signed-in caller and the school they work in.
type Person struct {
	Account, Unit value.ID
	Today         value.Date
	Kind          d.Kind
}

// School tells who calls, or roster.ErrOff when the unit does not use this.
type School interface {
	Caller(ctx context.Context) (Person, error)
}

// Change is one audited write. It never carries an amount or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Trail audits a write in its transaction.
type Trail interface {
	Record(ctx context.Context, c Change) error
}

// EvaluationSummary is one year in the list.
type EvaluationSummary struct {
	Year       int32
	FinishedOn *value.Date
	Judged     int32
	// Open and Done count improvements.
	Open, Done int32
}

// Evaluations keeps what a school thinks of itself.
type Evaluations interface {
	Trail
	Years(ctx context.Context) ([]EvaluationSummary, error)
	// Evaluation returns an empty one for a year nobody judged. A held evaluation stays as it is until the transaction ends.
	Evaluation(ctx context.Context, year int32, hold bool) (d.Evaluation, error)
	SaveEvaluation(ctx context.Context, e d.Evaluation) error
	SaveJudgement(ctx context.Context, year int32, j d.Judgement) error
	Improvements(ctx context.Context, year int32) ([]d.Improvement, error)
	// Improvement returns ErrNotFound for an unknown one.
	Improvement(ctx context.Context, id value.ID) (d.Improvement, error)
	// AddImprovement returns the ID the key was used for first, and whether this request added it.
	AddImprovement(ctx context.Context, i d.Improvement, key string) (value.ID, bool, error)
	SaveImprovement(ctx context.Context, i d.Improvement) error
}

// GrantSummary is one grant in the list, without its items.
type GrantSummary struct {
	d.Grant
	Planned value.Rupiah
	d.Sums
}

// Grants keeps plans and cash books.
type Grants interface {
	Trail
	Grants(ctx context.Context) ([]GrantSummary, error)
	// Grant returns ErrNotFound for an unknown one. A held grant and its book stay as they are until the transaction ends.
	Grant(ctx context.Context, id value.ID, hold bool) (d.Grant, error)
	Book(ctx context.Context, grant value.ID) (d.Book, error)
	// AddGrant returns the ID the key was used for first, and whether this request added it.
	AddGrant(ctx context.Context, g d.Grant, key string) (value.ID, bool, error)
	SaveGrant(ctx context.Context, g d.Grant) error
	SaveItems(ctx context.Context, g d.Grant) error
	// Earlier finds what the key recorded in the held grant before, or ErrNotFound.
	Earlier(ctx context.Context, grant, by value.ID, key string) (d.Record, error)
	AddRecord(ctx context.Context, grant value.ID, r d.Record, key string) error
}

// Store opens one transaction per use case.
type Store interface {
	Evaluations(ctx context.Context, write bool, fn func(Evaluations) error) error
	Grants(ctx context.Context, write bool, fn func(Grants) error) error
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
