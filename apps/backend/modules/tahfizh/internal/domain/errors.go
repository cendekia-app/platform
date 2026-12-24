package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff         = errors.New("tahfizh: not switched on for this unit")
	ErrNoStaff     = errors.New("tahfizh: account has no staff record")
	ErrNotFound    = errors.New("tahfizh: not found")
	ErrNoHalaqah   = errors.New("tahfizh: pupil is in no circle")
	ErrClosedDay   = errors.New("tahfizh: day can no longer be written")
	ErrVoided      = errors.New("tahfizh: record is voided")
	ErrNameTaken   = errors.New("tahfizh: circle name already used")
	ErrKeyReused   = errors.New("tahfizh: key was used for something else")
	ErrUnavailable = errors.New("tahfizh: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("tahfizh: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
