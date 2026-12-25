// Package domain holds the rules of employment and leave (spec 0045).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoStaff      = errors.New("hr: account has no staff record")
	ErrNotFound     = errors.New("hr: not found")
	ErrTooLong      = errors.New("hr: contract is longer than the law allows")
	ErrPaperOverlap = errors.New("hr: another contract covers these days")
	ErrPaperEnded   = errors.New("hr: contract has ended")
	ErrLeaveOverlap = errors.New("hr: other leave covers these days")
	ErrAllowance    = errors.New("hr: not enough annual leave left")
	ErrNoOpenDay    = errors.New("hr: school is closed on all of these days")
	ErrOwnLeave     = errors.New("hr: nobody decides on their own leave")
	ErrNotYours     = errors.New("hr: caller may not decide on this leave")
	ErrDecided      = errors.New("hr: leave is not in this state any more")
	ErrKeyReused    = errors.New("hr: key was used for something else")
	ErrUnavailable  = errors.New("hr: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string { return fmt.Sprintf("hr: record is at version %d", e.Current) }

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
