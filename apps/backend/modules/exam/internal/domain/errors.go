// Package domain holds the rules of questions, papers and marking (spec 0040).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff         = errors.New("exam: not switched on for this unit")
	ErrNoStaff     = errors.New("exam: account has no staff record")
	ErrNotFound    = errors.New("exam: not found")
	ErrSubject     = errors.New("exam: caller does not teach this subject")
	ErrClass       = errors.New("exam: caller does not teach this subject in the class")
	ErrQuestion    = errors.New("exam: question is not in reach or of another subject")
	ErrState       = errors.New("exam: paper is in another state")
	ErrEmpty       = errors.New("exam: paper has no questions")
	ErrHasAnswers  = errors.New("exam: answers are recorded")
	ErrKeyReused   = errors.New("exam: key was used for something else")
	ErrBookLocked  = errors.New("exam: grade book is handed in")
	ErrReportDone  = errors.New("exam: report cards are with the principal or published")
	ErrBookNoScore = errors.New("exam: grade book takes no score")
	ErrBookFull    = errors.New("exam: grade book holds no more assessments")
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
