package domain

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Deposit errors are mapped to stable problem types by the HTTP adapter.
var (
	ErrUnavailable   = errors.New("deposit prerequisite unavailable")
	ErrForbidden     = errors.New("not authorised for this class")
	ErrClassRequired = errors.New("choose one class")
	ErrClosed        = errors.New("account closed")
	ErrCursor        = errors.New("invalid suggestion cursor")
)

// ClassMismatch identifies the first offending line without disclosing student details.
type ClassMismatch struct{ Index int }

func (e ClassMismatch) Error() string {
	return fmt.Sprintf("student outside class at line %d", e.Index+1)
}

// Selection describes the scope of a form or submission.
type Selection struct {
	Class, Account value.ID
	Cursor         string
	Limit          int32
}

// Submission keeps the requested class distinct from the class inferred on the open day.
type Submission struct {
	CollectiveDeposit
	Class  value.ID
	Teller bool
	Card   *value.ID
}

// Candidate is the authorised account snapshot for the open day.
type Candidate struct {
	Account, Student, Class value.ID
	Name, Status            string
	Balance, Pending        value.Rupiah
}

// Suggestion is computed again at submission time.
type Suggestion struct {
	Candidate
	Amount, Today value.Rupiah
	Basis         string
}

// Form contains a page of authorised suggestions in roster order.
type Form struct {
	On    value.Date
	Items []Suggestion
	Next  string
}

// RecordedLine links the issued slip to its immutable journal.
type RecordedLine struct {
	DepositLine
	ID, Journal, Receipt value.ID
	Number               string
}

// RecordedDeposit contains only the data needed to replay the first response.
type RecordedDeposit struct {
	ID, Class, Staff value.ID
	On               value.Date
	Channel, Note    string
	Lines            []RecordedLine
	Replayed         bool
}
