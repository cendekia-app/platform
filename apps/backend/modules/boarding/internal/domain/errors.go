package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff         = errors.New("boarding: not switched on for this unit")
	ErrNoStaff     = errors.New("boarding: account has no staff record")
	ErrNotFound    = errors.New("boarding: not found")
	ErrNameTaken   = errors.New("boarding: dormitory name already used")
	ErrFull        = errors.New("boarding: no bed left in the room")
	ErrOtherGender = errors.New("boarding: dormitory is for the other gender")
	ErrOccupied    = errors.New("boarding: room has residents")
	ErrNotResident = errors.New("boarding: pupil has no room")
	ErrLeaveOpen   = errors.New("boarding: pupil already has an open leave")
	ErrMayNotGo    = errors.New("boarding: leave does not let the pupil go now")
	ErrMovedOn     = errors.New("boarding: leave is in another state")
	ErrUnverified  = errors.New("boarding: guardian has no verified authority")
	ErrUnchecked   = errors.New("boarding: identity card was not compared")
	ErrKeepersOnly = errors.New("boarding: caller does not keep the health post")
	ErrVoided      = errors.New("boarding: health record is voided")
	ErrKeyReused   = errors.New("boarding: key was used for something else")
	ErrSameHoliday = errors.New("boarding: this holiday exists")
	ErrHolidayUsed = errors.New("boarding: pupils are away on this holiday")
	ErrUnavailable = errors.New("boarding: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("boarding: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
