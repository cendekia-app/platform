// Package domain holds the rules of student affairs (spec 0042).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoStaff         = errors.New("affairs: account has no staff record")
	ErrNotFound        = errors.New("affairs: not found")
	ErrForbidden       = errors.New("affairs: not for this role")
	ErrCounsellorsOnly = errors.New("affairs: caller is no counsellor")
	ErrRule            = errors.New("affairs: no such school rule")
	ErrConcluded       = errors.New("affairs: report is concluded")
	ErrMeetingTaken    = errors.New("affairs: the day already has a meeting")
	ErrKeyReused       = errors.New("affairs: key was used for something else")
	ErrAidIdentity     = errors.New("affairs: aid identity changed")
	ErrUnavailable     = errors.New("affairs: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("affairs: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
