package event

import (
	"errors"
	"fmt"
)

// poisonError marks an error no retry can cure.
type poisonError struct{ err error }

func (p *poisonError) Error() string { return p.err.Error() }
func (p *poisonError) Unwrap() error { return p.err }

// Poison marks err as permanent: the event can never be handled by this handler however often it is retried, for
// example a payload that does not decode, an unknown enum value or a unit that does not match. The relay
// dead-letters the event for that handler at once instead of retrying it. Every other error is transient and is
// retried, up to Relay.MaxAttempts. Poison(nil) is nil.
func Poison(err error) error {
	if err == nil {
		return nil
	}
	return &poisonError{err: err}
}

// IsPoison reports whether err, or an error it wraps, was marked with Poison.
func IsPoison(err error) bool {
	var p *poisonError
	return errors.As(err, &p)
}

// ErrorClass names the kind of err, for example "*json.SyntaxError". It is the only part of an error a dead letter
// or a log line keeps: the error's text can hold payload values and personal data.
func ErrorClass(err error) string {
	var p *poisonError
	if errors.As(err, &p) {
		err = p.err
	}
	for next := errors.Unwrap(err); next != nil; next = errors.Unwrap(err) {
		err = next
	}
	return fmt.Sprintf("%T", err)
}

// HandlerFailure is one handler's failure on an event.
type HandlerFailure struct {
	// Handler names the handler that failed, stable across passes.
	Handler string
	Err     error
}

// DispatchError is what Bus.Dispatch returns when handlers fail. Every handler of the event ran; Failures lists the
// ones that returned an error. Its text holds no handler error, so it is safe to log.
type DispatchError struct {
	Event    string
	Failures []HandlerFailure
}

func (e *DispatchError) Error() string {
	return fmt.Sprintf("handle %s: %d handler(s) failed", e.Event, len(e.Failures))
}

// Unwrap returns the handlers' errors, so errors.Is and errors.As see through the dispatch.
func (e *DispatchError) Unwrap() []error {
	errs := make([]error, len(e.Failures))
	for i, f := range e.Failures {
		errs[i] = f.Err
	}
	return errs
}
