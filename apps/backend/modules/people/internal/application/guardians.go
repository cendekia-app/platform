package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrGuardianExists    = errors.New("guardian exists")
	ErrGuardianDuplicate = errors.New("possible duplicate guardian")
	ErrGuardianLinked    = errors.New("guardian already linked")
	ErrLinkEnded         = errors.New("guardian link ended")
	ErrGuardianMatch     = errors.New("no guardian match")
	ErrPINExists         = errors.New("PIN already set")
	ErrNoPIN             = errors.New("PIN not set")
	ErrWeakPIN           = errors.New("PIN too simple")
	ErrPINMismatch       = errors.New("PIN mismatch")
	ErrEvidence          = errors.New("invalid authority evidence")
)

// ChildGuardian names one child and one guardian.
type ChildGuardian struct{ Student, Guardian value.ID }

// GuardedChild is a child with the authority version that lets a guardian act for them.
type GuardedChild struct {
	Student   value.ID
	FullName  string
	Authority value.ID
}

type Guardian struct {
	Replayed                                 bool `json:"-"`
	ID                                       value.ID
	Name, MaskedNIK, Phone, Email, PINStatus string
	LockedUntil                              *time.Time
	Version, Count                           int32
	Links                                    []Link
}

type Link struct {
	Replayed                                      bool `json:"-" db:"-"`
	ID, Student, Guardian                         value.ID
	ChildName, GuardianName, Relationship, Status string
	AuthorityID                                   *value.ID
	Document                                      *string // nil when unverified, revoked or registered elsewhere
	Checked                                       *time.Time
	Until                                         *value.Date
	Primary                                       bool
	Started                                       time.Time
	Ended                                         *time.Time
	Version                                       int32
}

// GuardianEdit creates a guardian when Version is 0. Key is the creation's Idempotency-Key.
type GuardianEdit struct {
	Key                     string
	ID                      value.ID
	Name, NIK, Phone, Email *string
	Version                 int32
	Acknowledge             bool
	First                   LinkEdit
}

// Authority sets or revokes a guardian's legal authority. It rests on Evidence already registered by the unit, or on
// the original Document the operator saw on SeenOn.
type Authority struct {
	Basis, Document    string
	Evidence, Verifier value.ID
	SeenOn, From       value.Date
	Until              *value.Date
	Revoke             bool
}

// Check refuses an authority that ends before it starts, a document seen in the future, and a guardianship without the
// court's order.
func (a Authority) Check(today value.Date) error {
	switch {
	case a.Revoke:
		return nil
	case a.Until != nil && !a.Until.After(a.From),
		a.Document != "" && (a.SeenOn.IsZero() || a.SeenOn.After(today)),
		a.Document != "" && a.Basis == "legal_guardianship" && a.Document != "court_order":
		return ErrEvidence
	}
	return nil
}

// LinkEdit creates a link when Version is 0. Key is the creation's Idempotency-Key.
type LinkEdit struct {
	Key                         string
	ID, Guardian, Student       value.ID
	Token, Relationship, Reason string
	Primary                     *bool
	Version                     int32
	Authority                   *Authority
}

type Match struct {
	Target      value.ID
	ID          *value.ID
	Name, Token string
}

type PINReceipt struct {
	Guardian value.ID
	SetAt    time.Time
	Replayed bool `json:"-"`
}

type MatchLimit struct{ Seconds int }

func (e *MatchLimit) Error() string { return ErrRateLimited.Error() }
func (e *MatchLimit) Unwrap() error { return ErrRateLimited }

// GuardianFilter pages the unit's guardians by name.
type GuardianFilter struct {
	Name, Cursor string
	Limit        int32
	Unverified   bool // only guardians whose authority over an active student still has to be checked
}

type Guardians interface {
	FindGuardian(context.Context, value.ID, time.Time) (Guardian, error)
	ListGuardians(context.Context, GuardianFilter, time.Time) ([]Guardian, string, error)
	EditGuardian(context.Context, GuardianEdit, time.Time) (Guardian, error)
	MatchGuardians(context.Context, string, string, time.Time) ([]Match, error)
	StudentLinks(context.Context, value.ID, bool, time.Time) ([]Link, error)
	EditLink(context.Context, LinkEdit, time.Time) (Link, error)
	SetPIN(context.Context, value.ID, string, string, string, string, time.Time) (PINReceipt, error)
}
