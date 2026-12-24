// Package domain holds the rules of lesson plans and assignments (spec 0041).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff         = errors.New("learning: not switched on for this unit")
	ErrNoStaff     = errors.New("learning: account has no staff record")
	ErrNotFound    = errors.New("learning: not found")
	ErrSubject     = errors.New("learning: caller does not teach this subject")
	ErrClass       = errors.New("learning: caller does not teach this class")
	ErrHasWork     = errors.New("learning: pupils' work is recorded")
	ErrUnscored    = errors.New("learning: assignment takes no score")
	ErrKeyReused   = errors.New("learning: key was used for something else")
	ErrBookLocked  = errors.New("learning: grade book is handed in")
	ErrReportDone  = errors.New("learning: report cards are with the principal or published")
	ErrBookNoScore = errors.New("learning: grade book takes no score")
	ErrBookFull    = errors.New("learning: grade book holds no more assessments")
	ErrUnavailable = errors.New("learning: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("learning: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// IncompleteError counts the pupils who still need a score or a reason for having none.
type IncompleteError struct{ Pupils int }

func (e *IncompleteError) Error() string { return fmt.Sprintf("learning: %d pupils open", e.Pupils) }
