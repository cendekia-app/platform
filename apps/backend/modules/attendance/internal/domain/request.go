package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Statuses of a correction request.
const (
	Pending  = "pending"
	Approved = "approved"
	Rejected = "rejected"
	Stale    = "stale" // the register or the class changed before the decision; nothing was applied
)

// Request proposes a revision that a principal other than its maker decides.
type Request struct {
	ID, Register, Class, Semester value.ID
	Day                           value.Date
	Base, Version                 int32 // the proposed register revision, and the version of the request
	Kind, Reason, Basis, Status   string
	Marks                         []Mark // of the whole class; none for a void
	Maker, MakerStaff, DecidedBy  value.ID
	Key, Fingerprint              string
	DecideKey, DecideFingerprint  string
	DecisionReason                string
	At, DecidedAt                 time.Time
}

// StaleError is a write against a version that is no longer the newest.
type StaleError struct{ Current int32 }

func (e StaleError) Error() string { return ErrVersion.Error() }

// Unwrap makes errors.Is(err, ErrVersion) hold.
func (e StaleError) Unwrap() error { return ErrVersion }
