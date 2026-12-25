package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff             = errors.New("vocational: not switched on for this unit")
	ErrNoStaff         = errors.New("vocational: account has no staff record")
	ErrNotFound        = errors.New("vocational: not found")
	ErrNameTaken       = errors.New("vocational: name already used")
	ErrNoAgreement     = errors.New("vocational: agreement does not cover the first day")
	ErrPlacementClosed = errors.New("vocational: placement is cancelled or assessed")
	ErrRunning         = errors.New("vocational: placement has not ended")
	ErrJournalClosed   = errors.New("vocational: journal of that day is closed")
	ErrJournalChanged  = errors.New("vocational: journal changed since it was opened")
	ErrTestExists      = errors.New("vocational: test already planned")
	ErrTestNotBegun    = errors.New("vocational: test has not begun")
	ErrTestClosed      = errors.New("vocational: test is cancelled or has results")
	ErrUnavailable     = errors.New("vocational: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("vocational: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
