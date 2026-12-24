// Package domain holds the rules of a kindergarten's day: who may take a child home, what guardians read and what
// teachers observe (spec 0060).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff         = errors.New("preschool: not switched on for this unit")
	ErrNoStaff     = errors.New("preschool: account has no staff record")
	ErrNotFound    = errors.New("preschool: not found")
	ErrNotAllowed  = errors.New("preschool: this person may not collect the child")
	ErrUnchecked   = errors.New("preschool: identity was not compared")
	ErrRecorded    = errors.New("preschool: already recorded today")
	ErrRecordDone  = errors.New("preschool: record can no longer be voided")
	ErrPermitLimit = errors.New("preschool: too many permits")
	ErrDayClosed   = errors.New("preschool: day can no longer be written")
	ErrKeyReused   = errors.New("preschool: key was used for something else")
	ErrUnavailable = errors.New("preschool: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("preschool: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
