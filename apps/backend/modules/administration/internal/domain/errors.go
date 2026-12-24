// Package domain holds the rules of the school office: letters and graduation (spec 0043).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound    = errors.New("administration: not found")
	ErrState       = errors.New("administration: not possible in this state")
	ErrIncomplete  = errors.New("administration: graduation is incomplete")
	ErrYearTaken   = errors.New("administration: school year has a graduation")
	ErrNoPrincipal = errors.New("administration: no principal recorded")
	ErrKeyReused   = errors.New("administration: key was used for something else")
	ErrUnavailable = errors.New("administration: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("administration: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
