package domain

import (
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrOff           = errors.New("course: not switched on for this unit")
	ErrNoStaff       = errors.New("course: account has no staff record")
	ErrNotFound      = errors.New("course: not found")
	ErrNameTaken     = errors.New("course: name already used")
	ErrFull          = errors.New("course: no place left in the group")
	ErrClosed        = errors.New("course: group takes nobody on that day")
	ErrLearning      = errors.New("course: learner is in a group of this programme")
	ErrLeft          = errors.New("course: learner has left")
	ErrNotBegun      = errors.New("course: session has not begun")
	ErrCancelled     = errors.New("course: session is cancelled")
	ErrOthers        = errors.New("course: attendance does not name the learners of that day")
	ErrNotReady      = errors.New("course: learner has not attended or passed enough")
	ErrNoCertificate = errors.New("course: the ministry issues the result of this programme")
	ErrIssued        = errors.New("course: learner has a certificate")
	ErrWithdrawn     = errors.New("course: certificate is cancelled")
	ErrUnavailable   = errors.New("course: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("course: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// BusyError names the first day on which the tutor already teaches.
type BusyError struct{ On value.Date }

func (e *BusyError) Error() string { return "course: tutor is busy on " + e.On.String() }
