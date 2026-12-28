package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Refusals of guardian access (spec 0036). None says which child or which other person is involved.
var (
	ErrGuardianPINMissing = errors.New("guardian-pin-missing")
	ErrNoVisibleChild     = errors.New("guardian-has-no-visible-child")
	ErrGuardianLinked     = errors.New("guardian-has-account")
	ErrAccountTaken       = errors.New("account-linked-to-other-guardian")
	ErrOtherFoundation    = errors.New("account-in-other-foundation")
	ErrAccountInactive    = errors.New("account-deactivated")
)

// Refusals of a student's own account (spec 0038).
var (
	ErrStudentNotReady     = errors.New("student-account-not-ready")
	ErrStudentLinked       = errors.New("student-has-account")
	ErrAccountNotStudent   = errors.New("account-not-a-student")
	ErrStudentAccount      = errors.New("account-is-a-student")
	ErrStudentAccountTaken = errors.New("account-linked-to-other-student")
)

// BirthDateAttempts is how many dates of birth an invitation takes before it ends (0038 FR-003).
const BirthDateAttempts = 5

// BirthDateWrongError is a date of birth that is not the student's.
type BirthDateWrongError struct{ AttemptsLeft int }

func (e BirthDateWrongError) Error() string {
	return fmt.Sprintf("birth-date-incorrect: %d attempts left", e.AttemptsLeft)
}

// PersonInvitation invites one guardian (0036) or student (0038) of one unit. It keeps a salted digest of the address, never the address.
type PersonInvitation struct {
	ID, UnitID, PersonID, InvitedBy value.ID
	EmailDigest, TokenHash          [32]byte
	EmailHint, Status, ProviderID   string
	AccountID                       *value.ID
	CreatedAt, ExpiresAt            time.Time
	Version                         int32
}

// NewPersonInvitation starts a seven-day invitation and returns the token for its link.
func NewPersonInvitation(now time.Time, unit, person, actor value.ID, email string) (PersonInvitation, string) {
	var raw [32]byte
	rand.Read(raw[:])
	i := PersonInvitation{ID: value.NewID(), UnitID: unit, PersonID: person, InvitedBy: actor, Status: "pending",
		TokenHash: sha256.Sum256(raw[:]), CreatedAt: now, ExpiresAt: now.Add(168 * time.Hour), Version: 1,
		EmailHint: Invitation{Email: strings.ToLower(email)}.MaskedEmail()}
	i.EmailDigest = i.digest(email)
	return i, base64.RawURLEncoding.EncodeToString(raw[:])
}

func (i PersonInvitation) digest(email string) [32]byte {
	return sha256.Sum256([]byte(i.ID.String() + "\n" + strings.ToLower(strings.TrimSpace(email))))
}

// SentTo reports whether email is the invited address.
func (i PersonInvitation) SentTo(email string) bool {
	d := i.digest(email)
	return email != "" && subtle.ConstantTimeCompare(d[:], i.EmailDigest[:]) == 1
}

// State is the invitation's status at now.
func (i PersonInvitation) State(now time.Time) string {
	if i.Status == "pending" && !now.Before(i.ExpiresAt) {
		return "expired"
	}
	return i.Status
}

// Open returns why the invitation can no longer be accepted, or nil.
func (i PersonInvitation) Open(now time.Time) error {
	switch i.State(now) {
	case "pending":
		return nil
	case "accepted":
		return ErrInvitationUsed
	case "revoked":
		return ErrInvitationRevoked
	case "expired":
		return ErrInvitationExpired
	}
	return ErrInvitationNotFound
}

// PersonLink connects an account to a guardian or a student in one unit.
type PersonLink struct {
	ID, UnitID, FoundationID, PersonID, AccountID value.ID
	LinkedAt                                      time.Time
	Version                                       int32
}
