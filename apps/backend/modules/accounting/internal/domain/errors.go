// Package domain holds the rules of the books: accounts, entries, months, statements and budgets (spec 0053).
package domain

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrNotFound       = errors.New("accounting: not found")
	ErrBooksMissing   = errors.New("accounting: books are not open")
	ErrBooksOpen      = errors.New("accounting: books are open already")
	ErrCodeTaken      = errors.New("accounting: account code is taken")
	ErrNameTaken      = errors.New("accounting: fund name is taken")
	ErrAccountInUse   = errors.New("accounting: account is in use")
	ErrUnbalanced     = errors.New("accounting: entry does not balance")
	ErrMonthClosed    = errors.New("accounting: month is closed")
	ErrMonthOpen      = errors.New("accounting: no month is closed")
	ErrMonthNotEnded  = errors.New("accounting: month has not ended")
	ErrOpeningExists  = errors.New("accounting: opening balance is recorded")
	ErrReversed       = errors.New("accounting: entry is cancelled")
	ErrPeriod         = errors.New("accounting: period is outside one year of the books")
	ErrBudgetApproved = errors.New("accounting: budget is approved")
	ErrBudgetDraft    = errors.New("accounting: budget is a draft")
	ErrKeyReused      = errors.New("accounting: key was used for something else")
	ErrTransferMoved  = errors.New("accounting: transfer changed its state")
	ErrTransferEntry  = errors.New("accounting: entry belongs to a transfer")
	ErrNoUnitAccount  = errors.New("accounting: no account for other units")
	ErrNotOffice      = errors.New("accounting: unit is not an office")
	ErrUnavailable    = errors.New("accounting: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("accounting: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// DayOpenError names the first day finance has to lock before a month can close.
type DayOpenError struct{ Day value.Date }

func (e *DayOpenError) Error() string { return "accounting: finance has not locked " + e.Day.String() }
