package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// AccountID identifies a Cendekia account. It is also the request subject
// (tenancy.SubjectFrom) on every signed-in request.
type AccountID = value.ID

// AccountKind says who an account belongs to.
type AccountKind string

// The account kinds of spec 0003.
const (
	KindStaff   AccountKind = "staff"   // linked to a people staff record
	KindBoard   AccountKind = "board"   // a foundation board member
	KindConsole AccountKind = "console" // Cendekia staff
	// KindGuardian is a guardian who is not staff; a staff account keeps its kind when a guardian is linked to it.
	KindGuardian AccountKind = "guardian"
	// KindStudent is a student who signs in as themself. Such an account is never anybody else's (0038 FR-004).
	KindStudent AccountKind = "student"
)

// AccountStatus says whether an account may sign in.
type AccountStatus string

// The account statuses of spec 0003.
const (
	StatusActive      AccountStatus = "active"
	StatusDeactivated AccountStatus = "deactivated"
)

// AccountInfo is the public view of an account. It never carries the Clerk
// user ID.
type AccountInfo struct {
	ID           AccountID
	Kind         AccountKind
	StaffID      *value.ID // people.StaffID when Kind is staff
	FoundationID *value.ID
	Status       AccountStatus
}

// Caller answers who signed in, also when that person has no Cendekia account yet.
type Caller interface {
	// Key is the same for one person every time and does not reveal their Clerk user ID. It is empty when nobody signed in.
	Key(ctx context.Context) string
	// VerifiedEmail answers ErrEmailUnverified or ErrIdentityUnavailable when there is no proven address.
	VerifiedEmail(ctx context.Context) (string, error)
}

// ErrNotFound is returned for an unknown account.
var ErrNotFound = errors.New("auth: account not found")

// Service is what other modules may ask auth.
type Service interface {
	Account(ctx context.Context, id AccountID) (AccountInfo, error)
	// VerifiedEmail is for authorised console notices for the account's
	// foundation.
	VerifiedEmail(ctx context.Context, id AccountID) (string, error)
	// Accounts returns at most 200 accounts.
	Accounts(ctx context.Context, ids []AccountID) ([]AccountInfo, error)
	AccountOfStaff(ctx context.Context, staff value.ID) (AccountInfo, error)
}

// FamilyLinks lists the units where an active account is linked to a guardian or a student. Access decides with it who
// sees which child; nothing else should read it.
type FamilyLinks interface {
	FamilyLinks(ctx context.Context, account AccountID) ([]access.FamilyLink, error)
	// GuardiansLinked returns which of guardians are linked to an account in the scoped unit.
	GuardiansLinked(ctx context.Context, guardians []value.ID) ([]value.ID, error)
}

// Subject returns the AccountID of the signed-in caller. It reports false
// without a subject, and while the subject is not yet an AccountID (a Clerk
// user ID before the subject change of spec 0003).
func Subject(ctx context.Context) (AccountID, bool) {
	s, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return AccountID{}, false
	}
	id, err := value.ParseID(s)
	return id, err == nil
}

// JustVerified reports whether the caller proved who they are within the last ten minutes. A guarded operation
// answers 403 step-up-required without it, and the app asks for the proof again.
func JustVerified(ctx context.Context) bool { return application.JustVerified(ctx) }

// IdentityProvider is implemented by the Clerk adapter in the composition root.
type IdentityProvider = application.IdentityProvider

// UnavailableIdentity fails closed when Clerk credentials are absent.
type UnavailableIdentity = application.UnwiredIdentity

// ClerkInvitation is the private result of issuing an invitation.
type ClerkInvitation = application.ClerkInvitation

// Errors exposed to identity providers.
var (
	ErrEmailExists         = application.ErrEmailExists
	ErrEmailUnverified     = application.ErrEmailUnverified
	ErrIdentityUnavailable = application.ErrIdentityUnavailable
)

// InvitationMail carries the one-time link only within the issuing transaction.
type InvitationMail struct {
	ID, UnitID               value.ID
	Address, RoleLabel, Link string
	ExpiresAt                time.Time
	Reset                    bool
	// Moved tells the address a sign-in leaves about the change. That message carries no link.
	Moved bool
}

// InvitationMailer queues an invitation or sign-in reset before the account change commits.
type InvitationMailer func(context.Context, pgx.Tx, InvitationMail) error
