package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Invitation stores the digest only. The original token goes into one private link.
type Invitation struct {
	Board, Replaces                    *value.ID
	ID, UnitID, StaffID, InvitedBy     value.ID
	AccountID                          *value.ID
	Purpose, Status, Email, ProviderID string
	// PreviousEmail is the address a relink leaves. It is told once and never stored here.
	PreviousEmail        string
	Roles                []string
	TokenHash            [32]byte
	CreatedAt, ExpiresAt time.Time
	AcceptedAt           *time.Time
	Version              int32
}

// Errors identify the caller-visible refusal without disclosing an address.
var (
	ErrAccountExists      = errors.New("account-exists")
	ErrKeyReused          = errors.New("idempotency-key-reused")
	ErrInvitationPending  = errors.New("invitation-pending")
	ErrInvitationNotFound = errors.New("invitation-not-found")
	ErrInvitationExpired  = errors.New("invitation-expired")
	ErrInvitationRevoked  = errors.New("invitation-revoked")
	ErrInvitationUsed     = errors.New("invitation-used")
	ErrEmailMismatch      = errors.New("invitation-email-mismatch")
)

// NewInvitation starts the 168 hour window at issuance.
func NewInvitation(now time.Time, unit, staff, actor value.ID, email string, roles []string) (Invitation, string) {
	var raw [32]byte
	rand.Read(raw[:])
	return Invitation{ID: value.NewID(), UnitID: unit, StaffID: staff, InvitedBy: actor, Purpose: "new_account", Status: "pending", Email: strings.ToLower(email), Roles: roles, TokenHash: sha256.Sum256(raw[:]), CreatedAt: now, ExpiresAt: now.Add(168 * time.Hour), Version: 1}, base64.RawURLEncoding.EncodeToString(raw[:])
}

// TokenHash refuses non-canonical encodings of a token.
func TokenHash(token string) ([32]byte, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if len(token) != 43 || err != nil || len(raw) != 32 {
		return [32]byte{}, ErrInvitationNotFound
	}
	return sha256.Sum256(raw), nil
}

// MaskedEmail exposes one rune and the domain.
func (i Invitation) MaskedEmail() string {
	local, host, ok := strings.Cut(i.Email, "@")
	if !ok || local == "" || strings.Contains(host, "@") {
		return "***"
	}
	first, _ := utf8.DecodeRuneInString(local)
	return string(first) + "***@" + host
}

// CheckAcceptance runs while holding the invitation row lock. A repeated
// acceptance by the same verified account returns its original result.
func (i Invitation) CheckAcceptance(now time.Time, account *value.ID, verifiedEmail string) (replay bool, err error) {
	switch i.Status {
	case "accepted":
		if account != nil && i.AccountID != nil && *account == *i.AccountID {
			return true, nil
		}
		return false, ErrInvitationUsed
	case "revoked":
		return false, ErrInvitationRevoked
	case "expired":
		return false, ErrInvitationExpired
	case "pending":
		if !now.Before(i.ExpiresAt) {
			return false, ErrInvitationExpired
		}
		if verifiedEmail == "" || !strings.EqualFold(i.Email, verifiedEmail) {
			return false, ErrEmailMismatch
		}
		return false, nil
	default:
		return false, ErrInvitationNotFound
	}
}

// SameRequest compares the canonical invitation fields. Actor, unit and key
// already identify the stored request. Role order carries no meaning.
func (i Invitation) SameRequest(other Invitation) bool {
	if !sameID(i.Board, other.Board) || !sameID(i.Replaces, other.Replaces) || i.Purpose != other.Purpose || i.StaffID != other.StaffID || i.Email != other.Email {
		return false
	}
	left, right := slices.Clone(i.Roles), slices.Clone(other.Roles)
	slices.Sort(left)
	slices.Sort(right)
	return slices.Equal(left, right)
}

func sameID(a, b *value.ID) bool { return a == b || a != nil && b != nil && *a == *b }
