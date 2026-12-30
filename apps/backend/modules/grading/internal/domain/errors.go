// Package domain holds the rules of scores and report cards (spec 0033).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff          = errors.New("grading: not switched on for this unit")
	ErrNoStaff      = errors.New("grading: account has no staff record")
	ErrNotFound     = errors.New("grading: not found")
	ErrLocked       = errors.New("grading: subject is handed in")
	ErrNotHandedIn  = errors.New("grading: subject is not handed in")
	ErrReportLocked = errors.New("grading: class report is with the principal or published")
	ErrReportState  = errors.New("grading: class report is in another state")
	ErrNoScores     = errors.New("grading: subject is reported in words")
	ErrBookFull     = errors.New("grading: book holds no more assessments")
	ErrUnavailable  = errors.New("grading: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("grading: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// IncompleteError counts what is missing before a subject or a class can be handed in.
type IncompleteError struct {
	Subjects, Pupils int
	Book             bool // a subject, not a class
}

func (e *IncompleteError) Error() string {
	return fmt.Sprintf("grading: %d subjects and %d pupils incomplete", e.Subjects, e.Pupils)
}

// What a rubric refuses (spec 0096).
var (
	ErrRubricPoints  = errors.New("grading: the rubric's highest total differs from what the work is worth")
	ErrRubricScored  = errors.New("grading: a score was already given on this work")
	ErrRubricRetired = errors.New("grading: rubric is retired")
	ErrKeyReused     = errors.New("grading: key was used for something else")
	ErrRubricSourced = errors.New("grading: column is filled from an assignment or an exam")
)
