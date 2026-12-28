package application

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Actor is who made an audited write, as the request or job context names them.
type Actor struct {
	Kind      string // staff, console, system or guardian_pin
	Subject   string
	Role      string
	IP        netip.Addr // zero when unknown
	UserAgent string
}

// Append is one entry ready for the chain: actor known, changes redacted.
type Append struct {
	Actor      Actor
	Unit       *value.ID // honoured only outside a tenant scope
	Action     string
	TargetType string
	TargetID   value.ID
	Changes    []Kept
	Note       string
}

// Chain appends entries to the hash chain. The adapter binds it to the caller's
// transaction, so a rollback removes the entry with the write it records.
type Chain interface {
	Append(ctx context.Context, a Append) error
}

// ErrInvalid wraps an entry a module built wrongly; the module's write must fail.
var ErrInvalid = errors.New("audit: invalid entry")

var kinds = map[string]bool{"staff": true, "console": true, "system": true, "guardian_pin": true, "guardian": true, "student": true}

// Recorder validates, redacts and chains one write.
type Recorder struct {
	policy *Policy
}

// NewRecorder returns a Recorder over the allowlist.
func NewRecorder(p *Policy) *Recorder { return &Recorder{policy: p} }

// Record appends one entry to chain, which is bound to the write's transaction.
func (r *Recorder) Record(ctx context.Context, chain Chain, actor Actor, unit *value.ID, action, targetType string,
	target value.ID, changes []Change, note string,
) error {
	switch {
	case !kinds[actor.Kind]:
		return fmt.Errorf("%w: actor kind %q", ErrInvalid, actor.Kind)
	case action == "" || utf8.RuneCountInString(action) > 120:
		return fmt.Errorf("%w: action", ErrInvalid)
	case targetType == "" || utf8.RuneCountInString(targetType) > 80:
		return fmt.Errorf("%w: target type", ErrInvalid)
	case target == value.ID{}:
		return fmt.Errorf("%w: target", ErrInvalid)
	case utf8.RuneCountInString(note) > 500:
		return fmt.Errorf("%w: note longer than 500 characters", ErrInvalid)
	}
	return chain.Append(ctx, Append{
		Actor: actor.Clipped(), Unit: unit, Action: action, TargetType: targetType, TargetID: target,
		Changes: r.policy.Redact(action, changes), Note: note,
	})
}

// Clipped cuts each text to what the trail's columns hold, so a long browser name never refuses an entry.
func (a Actor) Clipped() Actor {
	a.Subject, a.Role, a.UserAgent = clip(a.Subject, 100), clip(a.Role, 80), clip(a.UserAgent, 300)
	return a
}

// clip cuts s to n characters on a rune boundary.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
