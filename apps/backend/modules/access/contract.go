package access

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Target names the record an operation acts on; set only the fields that
// apply (spec 0005, Module contracts).
type Target struct {
	StudentID    *value.ID  // people
	ClassGroupID *value.ID  // roster
	HolderStaff  *value.ID  // custody holder or record creator (custody relation, FR-009)
	Maker        *value.ID  // AccountID that requested, recorded or holds the record (FR-024)
	On           value.Date // school day for relations; zero means today in Asia/Jakarta
}

// An empty Filter permits no records. Only All removes the restriction.
// Filter limits a list to what the caller may see under a permission
// (FR-005). All means no limit; otherwise only the listed class groups or the
// custody holder.
type Filter struct {
	All         bool
	ClassGroups []value.ID // class relation, resolved for the given day
	HolderStaff *value.ID  // custody relation
}

// IsEmpty reports whether no records are allowed.
func (f Filter) IsEmpty() bool { return !f.All && len(f.ClassGroups) == 0 && f.HolderStaff == nil }

// Membership is one of the caller's active memberships.
type Membership struct {
	UnitID       value.ID
	FoundationID value.ID
	Roles        []string
	ReadOnly     bool
}

// Errors returned through Service. Callers map them to problems as noted.
var (
	ErrInvitationInvalid = application.ErrInvalidInvitation
	ErrForbidden         = errors.New("access: forbidden")           // role lacks the permission → 403 forbidden
	ErrNotFound          = errors.New("access: not found")           // outside the relation → 404 not-found (BR-005)
	ErrSamePerson        = errors.New("access: same person refused") // → 422 same-person-refused (FR-024)
	ErrRoleNotGrantable  = errors.New("access: role not grantable")  // → 422 role-not-grantable (FR-013)
	ErrLastOperator      = errors.New("access: last operator")       // → 422 last-operator (FR-015)
)

// Service is what other modules may ask of access. Every method works in the
// scope of the request in ctx unless it names another unit or foundation.
type Service interface {
	// CurrentStaff is the caller's staff record in the scoped unit.
	CurrentStaff(ctx context.Context) (value.ID, error)
	// CurrentRoles lists the roles the caller holds in the scoped unit, read from the database every time, so a role
	// taken away stops counting at once. Ask this instead of looking for the caller among MembersWithRole.
	CurrentRoles(ctx context.Context) ([]string, error)
	// MembersWithRole lists the active staff holding role in the scoped unit.
	MembersWithRole(ctx context.Context, role string) ([]value.ID, error)
	// HoldersOf lists only the staff who can act on target under permission in
	// the scoped unit.
	HoldersOf(ctx context.Context, permission string, target Target) ([]value.ID, error)
	// BoardAccounts lists the active board accounts of the authorised foundation.
	BoardAccounts(ctx context.Context, foundation value.ID) ([]value.ID, error)
	// Can returns nil when the caller may act on target under permission,
	// ErrForbidden when no role holds it, ErrNotFound when the record is
	// outside the caller's relation and ErrSamePerson when the caller is the
	// record's maker.
	Can(ctx context.Context, permission string, target Target) error
	// Filter returns the records the caller may list under permission on day on.
	Filter(ctx context.Context, permission string, on value.Date) (Filter, error)
	// ClassGroupsOf lists the class groups staff leads today (from roster, cached).
	ClassGroupsOf(ctx context.Context, staff value.ID) ([]value.ID, error)
	// MembershipsOf lists account's active memberships; only for the caller.
	MembershipsOf(ctx context.Context, account value.ID) ([]Membership, error)
	// AccountsInUnits lists the accounts with an active membership in units.
	AccountsInUnits(ctx context.Context, units []value.ID) ([]value.ID, error)
	// RequiresMFA reports whether any of account's roles requires a second
	// factor (BR-009).
	RequiresMFA(ctx context.Context, account value.ID) (bool, error)
	// CanGrant returns ErrRoleNotGrantable when the caller may not grant one of
	// roles in the scoped unit (FR-013).
	CanGrant(ctx context.Context, roles []string) error
	// CanMoveSignIn returns ErrRoleNotGrantable unless actor may grant every role
	// account holds, in every unit where it holds one: whoever moves a sign-in to
	// a new address decides who gets those roles (0003 FR-021).
	CanMoveSignIn(ctx context.Context, actor, account value.ID) error
	// GrantFromInvitation creates the membership of an accepted invitation in
	// the acceptance transaction (FR-016).
	GrantFromInvitation(ctx context.Context, tx pgx.Tx, unit, account, inviter value.ID, roles []string) error
	// GrantBoard creates read-only foundation_board memberships in every unit
	// of foundation in the board invitation's transaction (FR-017).
	GrantBoard(ctx context.Context, tx pgx.Tx, foundation, account value.ID) error
}

// MFARequirements is the part of Service used during session verification.
type MFARequirements interface {
	RequiresMFA(ctx context.Context, account value.ID) (bool, error)
}

// RelationSource joins the account, staff and roster contracts at startup.
type RelationSource interface {
	StaffForAccounts(context.Context, []value.ID) (map[value.ID]value.ID, error)
	// StaffNames maps staff to their full names; one the scoped unit may not see is left out.
	StaffNames(context.Context, []value.ID) (map[value.ID]string, error)
	StaffOf(context.Context, string) (value.ID, bool, error)
	ClassGroupsLedBy(context.Context, value.ID, value.Date) ([]value.ID, error)
	ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, bool, error)
}

// Family types of spec 0036. FamilySource is joined at startup, like RelationSource.
type (
	FamilyLink    = application.FamilyLink
	FamilyChild   = application.FamilyChild
	FamilySource  = application.FamilySource
	ChildGuardian = application.ChildGuardian
	StudentFacts  = application.StudentFacts
	// StudentStanding says whether a student may have an account: "ready", or what is in the way.
	StudentStanding = domain.StudentStanding
)

// ErrNoStudent is a student who is not in the scoped unit.
var ErrNoStudent = application.ErrNoStudent

// Families answers what guardians of the scoped unit see: auth asks before it invites or links one, and communication
// before a teacher writes to one.
type Families interface {
	Visible(ctx context.Context, guardian value.ID) ([]FamilyChild, error)
	Reachable(ctx context.Context, pairs []ChildGuardian) ([]ChildGuardian, error)
	// StudentStanding answers ErrNoStudent for a student who is not in the unit.
	StudentStanding(ctx context.Context, student value.ID) (StudentStanding, error)
}

// FamilyBinder receives the source after the modules it joins are built.
type FamilyBinder interface{ BindFamilies(FamilySource) }

// RelationBinder connects consumers that themselves require access.Service.
type RelationBinder interface {
	Bind(RelationSource)
	Invalidate(context.Context, event.Event, []value.ID, *value.ID) error
}

// Inbound contracts supplied by the modules owning accounts, audit and the organisation tree.
type Accounts = postgres.Accounts
type Account = application.Account
type Auditor = postgres.Auditor
type BoardDirectory = application.BoardDirectory

// LockOperators serializes account deactivation with unit membership changes.
// The caller checks account status in this same transaction.
func LockOperators(ctx context.Context, tx pgx.Tx, on value.Date) ([]value.ID, error) {
	return postgres.LockOperators(ctx, tx, on)
}

// ScopeBoardInvitations applies the same foundation lock and scope as board grants.
func ScopeBoardInvitations(ctx context.Context, tx pgx.Tx, f value.ID) error {
	return postgres.ScopeBoardInvitations(ctx, tx, f)
}
