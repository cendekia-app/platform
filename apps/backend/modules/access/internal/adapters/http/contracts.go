package http

import (
	"context"
	"math"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"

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
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted membership version, at most 2147483647."`
}

// maxVersion is the largest membership version: the column is an int4.
const maxVersion = math.MaxInt32

// Resolve answers a missing version with 428 precondition-required instead
// of a validation error, and refuses a version no membership can have.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{&app.ProblemDetails{
			Type:   "https://cendekia.app/problems/precondition-required",
			Title:  "Versi data diperlukan",
			Status: nethttp.StatusPreconditionRequired,
			Detail: "If-Match header is required",
		}}
	}
	n, err := strconv.ParseInt(strings.Trim(v.IfMatch, `"`), 10, 64)
	if err != nil || n > maxVersion {
		return []error{&huma.ErrorDetail{
			Message:  "expected a quoted version from 1 to 2147483647",
			Location: "header.If-Match",
			Value:    v.IfMatch,
		}}
	}
	return nil
}

// created is a create's response: Idempotent-Replayed is "true" when a retry
// with the same Idempotency-Key gets the first response back.
type created[T any] struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"true when this is the stored response of an earlier request with the same Idempotency-Key."`
	Body               T
}

// bodyErrors are the statuses a request with a JSON body can also get: the
// body arrived too slowly, was too large, or was not JSON.
var bodyErrors = []int{nethttp.StatusRequestTimeout, nethttp.StatusRequestEntityTooLarge, nethttp.StatusUnsupportedMediaType}

type listMembershipsInput struct {
	PageParams
	Role   string `query:"role" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,console_staff" doc:"Only memberships holding this role."`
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

type onboardingInput struct {
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit that Cendekia prepares."`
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

// RegisterContracts registers access's operations (spec 0005, Contract).
func RegisterContracts(c app.Contracts, store application.Administration, names Names) {
	h := handler{store: store, names: names}
	h.registerMyAccess(c)
	h.registerMemberships(c)
	h.registerSupportGrants(c)
	h.registerBoard(c)
}

func (h handler) registerMyAccess(c app.Contracts) {
	bind[struct{}, result[MyAccess]](h, c, unitScope, "access.me.read", huma.Operation{
		OperationID: "getMyAccess", Method: nethttp.MethodGet, Path: "/me/access",
		Summary:     "Akses saya di unit ini",
		Description: "Returns the caller's roles, read-only state and every permission they hold in the unit with its relation (all or own). Every signed-in member may read their own access.",
	}, h.getMyAccess)
	registerRoles(c)
}

func (h handler) registerMemberships(c app.Contracts) {
	bind[listMembershipsInput, result[MembershipPage]](h, c, unitScope, "access.membership.read", huma.Operation{
		OperationID: "listMemberships", Method: nethttp.MethodGet, Path: "/memberships",
		Summary:     "Daftar pengguna dan peran",
		Description: "Lists the unit's memberships ordered by createdAt, then accountId, filtered by role and status (default active).",
	}, h.listMemberships)
	bind[AccountPath, result[Membership]](h, c, unitScope, "access.membership.read", huma.Operation{
		OperationID: "getMembership", Method: nethttp.MethodGet, Path: "/memberships/{accountId}",
		Summary:     "Akses satu pengguna",
		Description: "Returns one account's membership in the unit, including a revoked one.",
	}, h.getMembership)
	bind[createMembershipInput, created[Membership]](h, c, unitScope, "access.membership.create", huma.Operation{
		OperationID: "createMembership", Method: nethttp.MethodPost, Path: "/memberships",
		Summary:       "Beri akses",
		Description:   "Grants unit roles to an existing staff account of the same foundation. Problems: role-not-grantable, membership-exists, account-in-other-foundation.",
		RequestBody:   &huma.RequestBody{Description: "The account and the unit roles to grant it."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.createMembership)
	bind[updateMembershipInput, result[Membership]](h, c, unitScope, "access.membership.update", huma.Operation{
		OperationID: "updateMembership", Method: nethttp.MethodPatch, Path: "/memberships/{accountId}",
		Summary:     "Ubah peran",
		Description: "Replaces the membership's roles at the given version. Problems: role-not-grantable, same-person-refused, last-operator, membership-revoked.",
		RequestBody: &huma.RequestBody{Description: "The full new set of unit roles."},
		Errors:      append([]int{nethttp.StatusConflict, nethttp.StatusPreconditionFailed, nethttp.StatusPreconditionRequired}, bodyErrors...),
	}, h.updateMembership)
	bind[revokeMembershipInput, result[Membership]](h, c, unitScope, "access.membership.revoke", huma.Operation{
		OperationID: "revokeMembership", Method: nethttp.MethodPost, Path: "/memberships/{accountId}/revoke",
		Summary:     "Cabut akses",
		Description: "Revokes the membership at the given version; it stays readable for audit. Problems: same-person-refused, last-operator, membership-revoked.",
		Errors:      []int{nethttp.StatusConflict, nethttp.StatusPreconditionFailed, nethttp.StatusPreconditionRequired},
	}, h.revokeMembership)
}

func (h handler) registerSupportGrants(c app.Contracts) {
	bind[PageParams, result[SupportGrantPage]](h, c, unitScope, "access.support_grant.read", huma.Operation{
		OperationID: "listSupportGrants", Method: nethttp.MethodGet, Path: "/support-grants",
		Summary:     "Daftar akses dukungan Cendekia",
		Description: "Lists the unit's support and onboarding grants ordered by startsAt descending, then id.",
	}, h.listSupportGrants)
	bind[createSupportGrantInput, created[SupportGrant]](h, c, unitScope, "access.support_grant.create", huma.Operation{
		OperationID: "createSupportGrant", Method: nethttp.MethodPost, Path: "/support-grants",
		Summary:       "Beri akses dukungan Cendekia",
		Description:   "Lets Cendekia support act in the unit for 1 to 72 hours at the chosen access level. Support never gets finance writes or approvals. Problems: support-grant-active.",
		RequestBody:   &huma.RequestBody{Description: "The access level, duration and reason for the support grant."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.createSupportGrant)
	bind[revokeSupportGrantInput, result[SupportGrant]](h, c, unitScope, "access.support_grant.revoke", huma.Operation{
		OperationID: "revokeSupportGrant", Method: nethttp.MethodPost, Path: "/support-grants/{grantId}/revoke",
		Summary:     "Cabut akses dukungan Cendekia",
		Description: "Ends an active support or onboarding grant now. Problems: support-grant-ended.",
		Errors:      []int{nethttp.StatusConflict},
	}, h.revokeSupportGrant)
	bind[onboardingInput, result[Onboarding]](h, c, consoleScope, "access.onboarding.read", huma.Operation{
		OperationID: "getUnitOnboarding", Method: nethttp.MethodGet, Path: "/console/units/{unitId}/onboarding",
		Summary:     "Kemajuan penyiapan unit",
		Description: "Says whether Cendekia may still prepare the unit or its own operator or principal has taken over. It shows nothing about the people in it.",
	}, h.getOnboarding)
	bind[createOnboardingGrantInput, created[SupportGrant]](h, c, consoleScope, "access.onboarding_grant.create", huma.Operation{
		OperationID: "createOnboardingGrant", Method: nethttp.MethodPost, Path: "/console/units/{unitId}/onboarding-grants",
		Summary:       "Beri akses penyiapan unit",
		Description:   "Creates a write grant of at most 14 days for a unit that has no operator or principal membership yet. Problems: unit-has-staff, support-grant-active.",
		RequestBody:   &huma.RequestBody{Description: "The duration and reason for the onboarding grant."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.createOnboardingGrant)
}

func (h handler) registerBoard(c app.Contracts) {
	bind[listBoardMembersInput, result[BoardMemberPage]](h, c, consoleScope, "access.board_member.read", huma.Operation{
		OperationID: "listBoardMembers", Method: nethttp.MethodGet, Path: "/console/foundations/{foundationId}/board-members",
		Summary:     "Daftar pengurus yayasan",
		Description: "Lists the foundation's board accounts ordered by createdAt, then accountId. A board grant is created by accepting a board invitation.",
	}, h.listBoardMembers)
	bind[revokeBoardMemberInput, result[BoardMember]](h, c, consoleScope, "access.board_member.revoke", huma.Operation{
		OperationID: "revokeBoardMember", Method: nethttp.MethodPost, Path: "/console/foundations/{foundationId}/board-members/{accountId}/revoke",
		Summary:     "Cabut akses pengurus yayasan",
		Description: "Revokes the board grant and the read-only memberships it created in every unit of the foundation.",
	}, h.revokeBoardMember)
}

// A standalone contract export has no audit writer. It cannot serve data.
func bind[I, O any](h handler, c app.Contracts, scope, permission string, op huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if h.store == nil {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, fn)
}
