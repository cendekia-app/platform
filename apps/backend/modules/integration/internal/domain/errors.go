// Package domain holds the rules of the open API and of webhooks: what a key opens, who decides on it, where messages may
// go and when a failed one is tried again (spec 0058).
package domain

import "errors"

var (
	ErrOff         = errors.New("integration: not switched on for this unit")
	ErrUnavailable = errors.New("integration: source unavailable")
	ErrNotFound    = errors.New("integration: not found")
	ErrInvalidKey  = errors.New("integration: key opens nothing")
	ErrLacksData   = errors.New("integration: key does not cover this data")
	ErrDecided     = errors.New("integration: key is decided")
	ErrSamePerson  = errors.New("integration: someone else has to approve")
	ErrFull        = errors.New("integration: no room for another")
	ErrKeyReused   = errors.New("integration: idempotency key was used for something else")
	ErrStopped     = errors.New("integration: webhook is stopped")
	ErrAddress     = errors.New("integration: address cannot be used")
)

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
