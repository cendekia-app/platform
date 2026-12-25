// Package domain holds the rules between the office of a foundation and its schools: profile, policies and audits (spec 0055).
package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound     = errors.New("consolidation: not found")
	ErrNotOffice    = errors.New("consolidation: unit is not an office")
	ErrPolicyIssued = errors.New("consolidation: policy is not a draft")
	ErrPolicyClosed = errors.New("consolidation: policy is not in force")
	ErrAuditClosed  = errors.New("consolidation: audit is closed")
	ErrFindingsOpen = errors.New("consolidation: a finding is open")
	ErrFindingMoved = errors.New("consolidation: finding changed its state")
	ErrKeyReused    = errors.New("consolidation: key was used for something else")
	ErrOff          = errors.New("consolidation: governance is off")
	ErrUnavailable  = errors.New("consolidation: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("consolidation: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// required trims a text and refuses an empty one.
func required(text *string, field, message string) error {
	if *text = trimmed(*text); *text == "" {
		return &FieldError{"body." + field, message}
	}
	return nil
}

func trimmed(text string) string { return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")) }
