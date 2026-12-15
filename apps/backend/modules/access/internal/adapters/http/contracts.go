package http

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type result[T any] struct{ Body T }

// PageParams are the cursor pagination parameters every list takes.
type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

// CreationHeaders carry the key that makes a create safe to retry.
type CreationHeaders struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

// VersionHeaders carry the version a change was made against.
type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted membership version."`
}

// Resolve answers a missing version with 428 instead of a validation error.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type listMembershipsInput struct {
	PageParams
	Role   string `query:"role" enum:"operator,treasurer,teller,homeroom_teacher,principal,foundation_board,guardian,console_staff" doc:"Only memberships holding this role."`
	Status string `query:"status" enum:"active,revoked" default:"active" doc:"Membership state to list."`
}

// AccountPath names a membership by its account.
type AccountPath struct {
	AccountID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"Account whose membership in the unit is meant."`
}

type createMembershipInput struct {
	CreationHeaders
	Body CreateMembershipRequest
}

type updateMembershipInput struct {
	AccountPath
	VersionHeaders
	Body UpdateMembershipRequest
}

type revokeMembershipInput struct {
	AccountPath
	VersionHeaders
}

type createSupportGrantInput struct {
	CreationHeaders
	Body CreateSupportGrantRequest
}

type revokeSupportGrantInput struct {
	GrantID value.ID `path:"grantId" format:"uuid" maxLength:"36" doc:"Support grant to revoke."`
}

type createOnboardingGrantInput struct {
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit that has no operator or principal yet."`
	CreationHeaders
	Body CreateOnboardingGrantRequest
}

// FoundationPath names a foundation.
type FoundationPath struct {
	FoundationID value.ID `path:"foundationId" format:"uuid" maxLength:"36" doc:"Foundation whose board is meant."`
}

type listBoardMembersInput struct {
	FoundationPath
	PageParams
}

type revokeBoardMemberInput struct {
	FoundationPath
	AccountPath
}

// Scopes app.Stub registers an operation in.
const (
	unitScope    = "unit"    // takes X-Unit-ID and the caller's tenancy scope
	globalScope  = "global"  // signed in, no unit
	consoleScope = "console" // console staff only, no unit
)

// RegisterContracts registers access's operations (spec 0005, Contract) as
// stubs that answer 501 after the permission check. Nothing is enabled until
// the use cases replace them.
func RegisterContracts(c app.Contracts) {
	registerMyAccess(c)
	registerMemberships(c)
	registerSupportGrants(c)
	registerBoard(c)
}

func registerMyAccess(c app.Contracts) {
	app.Stub[struct{}, result[MyAccess]](c, unitScope, "access.me.read", huma.Operation{
		OperationID: "getMyAccess", Method: nethttp.MethodGet, Path: "/me/access",
		Summary:     "Akses saya di unit ini",
		Description: "Returns the caller's roles, read-only state and every permission they hold in the unit with its relation (all or own). Every signed-in member may read their own access.",
	})
	app.Stub[PageParams, result[RolePage]](c, globalScope, "access.role.read", huma.Operation{
		OperationID: "listRoles", Method: nethttp.MethodGet, Path: "/roles",
		Summary:     "Daftar peran",
		Description: "Lists the built-in roles in display order, each with its permissions, whether it requires a second factor and who may grant it.",
	})
}

func registerMemberships(c app.Contracts) {
	app.Stub[listMembershipsInput, result[MembershipPage]](c, unitScope, "access.membership.read", huma.Operation{
		OperationID: "listMemberships", Method: nethttp.MethodGet, Path: "/memberships",
		Summary:     "Daftar pengguna dan peran",
		Description: "Lists the unit's memberships ordered by createdAt, then accountId, filtered by role and status (default active).",
	})
	app.Stub[AccountPath, result[Membership]](c, unitScope, "access.membership.read", huma.Operation{
		OperationID: "getMembership", Method: nethttp.MethodGet, Path: "/memberships/{accountId}",
		Summary:     "Akses satu pengguna",
		Description: "Returns one account's membership in the unit, including a revoked one.",
	})
	app.Stub[createMembershipInput, result[Membership]](c, unitScope, "access.membership.create", huma.Operation{
		OperationID: "createMembership", Method: nethttp.MethodPost, Path: "/memberships",
		Summary:       "Beri akses",
		Description:   "Grants unit roles to an existing staff account of the same foundation. Problems: role-not-grantable, membership-exists, account-in-other-foundation.",
		RequestBody:   &huma.RequestBody{Description: "The account and the unit roles to grant it."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	})
	app.Stub[updateMembershipInput, result[Membership]](c, unitScope, "access.membership.update", huma.Operation{
		OperationID: "updateMembership", Method: nethttp.MethodPatch, Path: "/memberships/{accountId}",
		Summary:     "Ubah peran",
		Description: "Replaces the membership's roles at the given version. Problems: role-not-grantable, same-person-refused, last-operator, membership-revoked.",
		RequestBody: &huma.RequestBody{Description: "The full new set of unit roles."},
		Errors:      []int{nethttp.StatusConflict, nethttp.StatusPreconditionFailed, nethttp.StatusPreconditionRequired},
	})
	app.Stub[revokeMembershipInput, result[Membership]](c, unitScope, "access.membership.revoke", huma.Operation{
		OperationID: "revokeMembership", Method: nethttp.MethodPost, Path: "/memberships/{accountId}/revoke",
		Summary:     "Cabut akses",
		Description: "Revokes the membership at the given version; it stays readable for audit. Problems: same-person-refused, last-operator, membership-revoked.",
		Errors:      []int{nethttp.StatusConflict, nethttp.StatusPreconditionFailed, nethttp.StatusPreconditionRequired},
	})
}

func registerSupportGrants(c app.Contracts) {
	app.Stub[PageParams, result[SupportGrantPage]](c, unitScope, "access.support_grant.read", huma.Operation{
		OperationID: "listSupportGrants", Method: nethttp.MethodGet, Path: "/support-grants",
		Summary:     "Daftar akses dukungan Cendekia",
		Description: "Lists the unit's support and onboarding grants ordered by startsAt descending, then id.",
	})
	app.Stub[createSupportGrantInput, result[SupportGrant]](c, unitScope, "access.support_grant.create", huma.Operation{
		OperationID: "createSupportGrant", Method: nethttp.MethodPost, Path: "/support-grants",
		Summary:       "Beri akses dukungan Cendekia",
		Description:   "Lets Cendekia support act in the unit for 1 to 72 hours at the chosen access level. Support never gets finance writes or approvals. Problems: support-grant-active.",
		RequestBody:   &huma.RequestBody{Description: "The access level, duration and reason for the support grant."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	})
	app.Stub[revokeSupportGrantInput, result[SupportGrant]](c, unitScope, "access.support_grant.revoke", huma.Operation{
		OperationID: "revokeSupportGrant", Method: nethttp.MethodPost, Path: "/support-grants/{grantId}/revoke",
		Summary:     "Cabut akses dukungan Cendekia",
		Description: "Ends an active support or onboarding grant now. Problems: support-grant-ended.",
		Errors:      []int{nethttp.StatusConflict},
	})
	app.Stub[createOnboardingGrantInput, result[SupportGrant]](c, consoleScope, "access.onboarding_grant.create", huma.Operation{
		OperationID: "createOnboardingGrant", Method: nethttp.MethodPost, Path: "/console/units/{unitId}/onboarding-grants",
		Summary:       "Beri akses penyiapan unit",
		Description:   "Creates a write grant of at most 14 days for a unit that has no operator or principal membership yet. Problems: unit-has-staff, support-grant-active.",
		RequestBody:   &huma.RequestBody{Description: "The duration and reason for the onboarding grant."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	})
}

func registerBoard(c app.Contracts) {
	app.Stub[listBoardMembersInput, result[BoardMemberPage]](c, consoleScope, "access.board_member.read", huma.Operation{
		OperationID: "listBoardMembers", Method: nethttp.MethodGet, Path: "/console/foundations/{foundationId}/board-members",
		Summary:     "Daftar pengurus yayasan",
		Description: "Lists the foundation's board accounts ordered by createdAt, then accountId. A board grant is created by accepting a board invitation.",
	})
	app.Stub[revokeBoardMemberInput, result[BoardMember]](c, consoleScope, "access.board_member.revoke", huma.Operation{
		OperationID: "revokeBoardMember", Method: nethttp.MethodPost, Path: "/console/foundations/{foundationId}/board-members/{accountId}/revoke",
		Summary:     "Cabut akses pengurus yayasan",
		Description: "Revokes the board grant and the read-only memberships it created in every unit of the foundation.",
	})
}
