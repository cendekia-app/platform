// Package domain holds the rules of quality: the items a school judges itself on, and the plan and cash book of its
// operational grant with the limits of the regulation (spec 0056).
package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound    = errors.New("quality: not found")
	ErrFinished    = errors.New("quality: evaluation is finished")
	ErrOpen        = errors.New("quality: evaluation is open")
	ErrIncomplete  = errors.New("quality: evaluation has items without a level")
	ErrGrantExists = errors.New("quality: year has a plan for this programme")
	ErrApproved    = errors.New("quality: plan is approved")
	ErrDraft       = errors.New("quality: plan is a draft")
	ErrOverMoney   = errors.New("quality: plan is above the money")
	ErrBreaksLimit = errors.New("quality: plan breaks a limit")
	ErrShort       = errors.New("quality: grant has less money")
	ErrOverPlan    = errors.New("quality: spending is above the plan of its item")
	ErrItemSpent   = errors.New("quality: money of an item is spent")
	ErrReversed    = errors.New("quality: record is cancelled")
	ErrKeyReused   = errors.New("quality: key was used for something else")
	ErrUnavailable = errors.New("quality: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("quality: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// words trims a text and refuses an empty one.
func words(field, text, ask string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", &FieldError{field, ask}
	}
	return text, nil
}
