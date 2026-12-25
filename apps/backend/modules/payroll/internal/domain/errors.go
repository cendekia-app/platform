// Package domain calculates pay: earnings, BPJS contributions, PPh 21 and the steps of a monthly run (spec 0046).
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoStaff      = errors.New("payroll: account has no staff record")
	ErrNotFound     = errors.New("payroll: not found")
	ErrNameTaken    = errors.New("payroll: another component has this name")
	ErrMonthExists  = errors.New("payroll: month has a run")
	ErrMonthOrder   = errors.New("payroll: months of a year go in order")
	ErrMonthRange   = errors.New("payroll: month is outside the range")
	ErrNationalRate = errors.New("payroll: no national rate for this month")
	ErrSchoolRate   = errors.New("payroll: no school rate for this month")
	ErrNobody       = errors.New("payroll: nobody to pay")
	ErrClosed       = errors.New("payroll: run is not in this state any more")
	ErrOwnRun       = errors.New("payroll: nobody approves what they prepared")
	ErrNegativeNet  = errors.New("payroll: somebody's net pay is below zero")
	ErrKeyReused    = errors.New("payroll: key was used for something else")
	ErrUnavailable  = errors.New("payroll: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("payroll: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
