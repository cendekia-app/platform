package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Refusals of guardian access (spec 0036). None says which child or which other person is involved.
var (
	ErrGuardianPINMissing = errors.New("guardian-pin-missing")
	ErrNoVisibleChild     = errors.New("guardian-has-no-visible-child")
	ErrGuardianLinked     = errors.New("guardian-already-linked")
	ErrAccountTaken       = errors.New("account-linked-to-other-guardian")
	ErrOtherFoundation    = errors.New("account-in-other-foundation")
	ErrAccountInactive    = errors.New("account-deactivated")
	ErrPortalClosed       = errors.New("family-portal-closed")
)

// GuardianInvitation invites one guardian of one unit. It keeps a salted digest of the address, never the address.
type GuardianInvitation struct {
	ID, UnitID, GuardianID, InvitedBy value.ID
	EmailDigest, TokenHash            [32]byte
	EmailHint, Status, ProviderID     string
	AccountID                         *value.ID
	CreatedAt, ExpiresAt              time.Time
	Version                           int32
}

// NewGuardianInvitation starts a seven-day invitation and returns the token for its link.
func NewGuardianInvitation(now time.Time, unit, guardian, actor value.ID, email string) (GuardianInvitation, string) {
	var raw [32]byte
	rand.Read(raw[:])
	i := GuardianInvitation{ID: value.NewID(), UnitID: unit, GuardianID: guardian, InvitedBy: actor, Status: "pending",
		TokenHash: sha256.Sum256(raw[:]), CreatedAt: now, ExpiresAt: now.Add(168 * time.Hour), Version: 1,
		EmailHint: Invitation{Email: strings.ToLower(email)}.MaskedEmail()}
	i.EmailDigest = i.digest(email)
	return i, base64.RawURLEncoding.EncodeToString(raw[:])
}

func (i GuardianInvitation) digest(email string) [32]byte {
	return sha256.Sum256([]byte(i.ID.String() + "\n" + strings.ToLower(strings.TrimSpace(email))))
}

// SentTo reports whether email is the invited address.
func (i GuardianInvitation) SentTo(email string) bool {
	d := i.digest(email)
	return email != "" && subtle.ConstantTimeCompare(d[:], i.EmailDigest[:]) == 1
}

// State is the invitation's status at now.
func (i GuardianInvitation) State(now time.Time) string {
	if i.Status == "pending" && !now.Before(i.ExpiresAt) {
		return "expired"
	}
	return i.Status
}

// Open returns why the invitation can no longer be accepted, or nil.
func (i GuardianInvitation) Open(now time.Time) error {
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

// GuardianLink connects an account to a guardian in one unit.
type GuardianLink struct {
	ID, UnitID, FoundationID, GuardianID, AccountID value.ID
	LinkedAt                                        time.Time
	Version                                         int32
}
