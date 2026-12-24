package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff          = errors.New("inclusive: not switched on for this unit")
	ErrNoStaff      = errors.New("inclusive: account has no staff record")
	ErrNotFound     = errors.New("inclusive: not found")
	ErrTeachersOnly = errors.New("inclusive: caller is not a special support teacher")
	ErrIncomplete   = errors.New("inclusive: plan lacks an assessment, a goal or an accommodation")
	ErrMovedOn      = errors.New("inclusive: plan is in another state")
	ErrUnverified   = errors.New("inclusive: guardian has no verified authority")
	ErrVoided       = errors.New("inclusive: progress is voided")
	ErrKeyReused    = errors.New("inclusive: key was used for something else")
	ErrUnavailable  = errors.New("inclusive: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("inclusive: plan is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
