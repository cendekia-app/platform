// Package domain holds the rules of questions, papers and marking (spec 0040).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoStaff     = errors.New("exam: account has no staff record")
	ErrNotFound    = errors.New("exam: not found")
	ErrSubject     = errors.New("exam: caller does not teach this subject")
	ErrClass       = errors.New("exam: caller does not teach this subject in the class")
	ErrQuestion    = errors.New("exam: question is not in reach or of another subject")
	ErrState       = errors.New("exam: paper is in another state")
	ErrEmpty       = errors.New("exam: paper has no questions")
	ErrHasAnswers  = errors.New("exam: answers are recorded")
	ErrCode        = errors.New("exam: code does not start this exam")
	ErrClosed      = errors.New("exam: not open for this pupil")
	ErrHeld        = errors.New("exam: locked until a teacher lets the pupil go on")
	ErrMoved       = errors.New("exam: goes on at another device")
	ErrBrowser     = errors.New("exam: only starts in the locked browser")
	ErrDevice      = errors.New("exam: the device does not prove its key")
	ErrKeyReused   = errors.New("exam: key was used for something else")
	ErrUnavailable = errors.New("exam: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string { return fmt.Sprintf("exam: record is at version %d", e.Current) }

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// IncompleteError counts the pupils whose answers are not all recorded.
type IncompleteError struct{ Pupils int }

func (e *IncompleteError) Error() string { return fmt.Sprintf("exam: %d pupils incomplete", e.Pupils) }
