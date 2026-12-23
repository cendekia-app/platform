// Package domain holds entitlement's pure validation rules and errors.
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNoAgreement                = errors.New("entitlement: no current agreement")
	ErrNotFound                   = errors.New("entitlement: record not found")
	ErrUnknownPlan                = errors.New("entitlement: unknown plan")
	ErrInvalidDateRange           = errors.New("entitlement: end date precedes start date")
	ErrEndDateInPast              = errors.New("entitlement: end date before yesterday")
	ErrStartDatePassed            = errors.New("entitlement: start date already reached")
	ErrAgreementOverlap           = errors.New("entitlement: agreement overlaps existing agreement")
	ErrActivationOutsideAgreement = errors.New("entitlement: activation lies outside agreement dates")
	ErrFoundationNotFound         = errors.New("entitlement: foundation not found")
	ErrUnitNotInFoundation        = errors.New("entitlement: unit not in foundation")
	ErrUnitNotFound               = errors.New("entitlement: unit not found")
	ErrUnknownModule              = errors.New("entitlement: unknown module")
	ErrDatesOutsideAgreement      = errors.New("entitlement: activation dates outside agreement")
	ErrActivationOverlap          = errors.New("entitlement: activation overlaps existing activation")
	ErrCoreRequired               = errors.New("entitlement: core activation required on all days")
	ErrUnknownFlag                = errors.New("entitlement: unknown flag")
	ErrFlagValueExists            = errors.New("entitlement: flag value exists")
	ErrAlreadyRemoved             = errors.New("entitlement: flag value already removed")
	ErrIdempotencyKeyReused       = errors.New("entitlement: idempotency key reused with different payload")
	ErrInvalidCursor              = errors.New("entitlement: invalid cursor")
	ErrInvalidInput               = errors.New("entitlement: invalid input")
	ErrUnavailable                = errors.New("entitlement: console store unavailable")
)

// VersionConflictError reports a stale If-Match precondition.
type VersionConflictError struct {
	CurrentVersion int32
}

func (e VersionConflictError) Error() string {
	return fmt.Sprintf("entitlement: version conflict, current version %d", e.CurrentVersion)
}

// PreconditionError wraps a module activation guard refusal code (FR-005).
type PreconditionError struct {
	Code string
}

func (e PreconditionError) Error() string {
	return "entitlement: activation precondition failed: " + e.Code
}
