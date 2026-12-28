// Package domain holds the rules of the library (spec 0044).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoStaff        = errors.New("library: account has no staff record")
	ErrNotFound       = errors.New("library: not found")
	ErrLibrariansOnly = errors.New("library: caller is no librarian")
	ErrCodeTaken      = errors.New("library: code is on another copy")
	ErrCardUnknown    = errors.New("library: no such card")
	ErrCardBlocked    = errors.New("library: card is blocked")
	ErrBorrowerLeft   = errors.New("library: borrower is no longer at the school")
	ErrCopyUnknown    = errors.New("library: no copy with this code")
	ErrCopyOut        = errors.New("library: copy is on loan")
	ErrNotLendable    = errors.New("library: copy may not leave the library")
	ErrLimit          = errors.New("library: borrower has reached the limit")
	ErrHasLateBook    = errors.New("library: borrower has a late book")
	ErrNotOut         = errors.New("library: copy is not on loan")
	ErrNoRenewal      = errors.New("library: loan cannot be extended")
	ErrKeyReused      = errors.New("library: key was used for something else")
	ErrUnavailable    = errors.New("library: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("library: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
