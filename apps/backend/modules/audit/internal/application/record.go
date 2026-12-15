package application

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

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

// Chain appends entries to the hash chain in the caller's transaction.
type Chain interface {
	Append(ctx context.Context, tx pgx.Tx, a Append) error
}

// ErrInvalid wraps an entry a module built wrongly; the module's write must fail.
var ErrInvalid = errors.New("audit: invalid entry")

var kinds = map[string]bool{"staff": true, "console": true, "system": true, "guardian_pin": true}

// Recorder validates, redacts and chains one write.
type Recorder struct {
	policy *Policy
	chain  Chain
}

// NewRecorder returns a Recorder over the allowlist and the chain.
func NewRecorder(p *Policy, c Chain) *Recorder { return &Recorder{policy: p, chain: c} }

// Record appends one entry for a write in tx.
func (r *Recorder) Record(ctx context.Context, tx pgx.Tx, actor Actor, unit *value.ID, action, targetType string,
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
	actor.Subject = clip(actor.Subject, 100)
	actor.Role = clip(actor.Role, 80)
	actor.UserAgent = clip(actor.UserAgent, 300)
	return r.chain.Append(ctx, tx, Append{
		Actor: actor, Unit: unit, Action: action, TargetType: targetType, TargetID: target,
		Changes: r.policy.Redact(action, changes), Note: note,
	})
}

// clip cuts s to n characters on a rune boundary.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
