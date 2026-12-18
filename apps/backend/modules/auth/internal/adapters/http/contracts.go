package http

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type result[T any] struct{ Body T }

// keyed is the response of an operation that takes an Idempotency-Key.
type keyed[T any] struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"true when this is the stored response of an earlier request with the same Idempotency-Key."`
	Body               T
}

// PageParams are the cursor pagination parameters every list takes.
type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

// KeyHeaders carry the key that makes a request safe to retry.
type KeyHeaders struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

// InvitationPath names an invitation.
type InvitationPath struct {
	InvitationID value.ID `path:"invitationId" format:"uuid" maxLength:"36" doc:"Invitation that is meant."`
}

type inspectInvitationInput struct {
	Token string `header:"X-Invitation-Token" required:"true" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$" doc:"The token from the invitation link, base64url without padding (32 bytes)."`
}

type acceptInvitationInput struct {
	KeyHeaders
	Body InvitationToken
}

type listInvitationsInput struct {
	PageParams
	Status  string `query:"status" enum:"pending,accepted,revoked,expired" doc:"Only invitations in this state."`
	StaffID string `query:"staffId" format:"uuid" maxLength:"36" doc:"Only invitations for this staff record."`
}

type createInvitationInput struct {
	KeyHeaders
	Body CreateInvitationRequest
}

type resendInvitationInput struct {
	InvitationPath
	KeyHeaders
}

// bodyErrors are the statuses a request with a JSON body can also get: the
// body arrived too slowly, was too large, or was not JSON.
var bodyErrors = []int{nethttp.StatusRequestTimeout, nethttp.StatusRequestEntityTooLarge, nethttp.StatusUnsupportedMediaType}

// Scopes app.Stub registers an operation in.
const (
	unitScope   = "unit"   // takes X-Unit-ID and the caller's tenancy scope
	globalScope = "global" // no unit
)

// RegisterContracts registers auth's operations (spec 0003, Contract). Every
// one is a stub that answers 501 after the permission check until its use
// case replaces it.
func RegisterContracts(c app.Contracts) {
	registerSelf(c)
	registerInvitations(c)
}

// registerSelf registers the operations a Clerk user may call before they
// have an account.
func registerSelf(c app.Contracts) {
	declareInvitationToken(c.Global)
	app.Stub[struct{}, result[MyAccount]](c, globalScope, "auth.me.read", huma.Operation{
		OperationID: "getMyAccount", Method: nethttp.MethodGet, Path: "/me",
		Summary:     "Akun saya",
		Description: "Returns the caller's account and second-factor state, or linked: false when the Clerk user has no account yet. Every signed-in Clerk user may call it.",
		Metadata:    map[string]any{app.AllowUnlinked: true},
	})
	app.Stub[inspectInvitationInput, result[InvitationPreview]](c, globalScope, "auth.invitation.inspect", huma.Operation{
		OperationID: "inspectInvitation", Method: nethttp.MethodPost, Path: "/invitations/inspect",
		Summary:     "Lihat undangan",
		Description: "Shows what an invitation link offers, without a session. The token travels in the X-Invitation-Token header, never in the path or query, so request logs never hold it. Problems: invitation-not-found.",
		Security:    []map[string][]string{{invitationTokenScheme: {}}},
		Metadata:    map[string]any{app.Public: true},
		Errors:      bodyErrors,
	})
	app.Stub[acceptInvitationInput, keyed[AcceptedInvitation]](c, globalScope, "auth.invitation.accept", huma.Operation{
		OperationID: "acceptInvitation", Method: nethttp.MethodPost, Path: "/invitations/accept",
		Summary:     "Terima undangan",
		Description: "Creates or links the caller's account with the invited roles. Needs a Clerk session but no account; accepting twice gives one account. Problems: invitation-not-found, invitation-expired, invitation-revoked, invitation-used, invitation-email-mismatch, account-in-other-foundation, identity-provider-unavailable.",
		RequestBody: &huma.RequestBody{Description: "The token from the invitation link."},
		Metadata:    map[string]any{app.AllowUnlinked: true},
		Errors:      append([]int{nethttp.StatusConflict}, bodyErrors...),
	})
}

func registerInvitations(c app.Contracts) {
	app.Stub[listInvitationsInput, result[InvitationPage]](c, unitScope, "auth.invitation.read", huma.Operation{
		OperationID: "listInvitations", Method: nethttp.MethodGet, Path: "/invitations",
		Summary:     "Daftar undangan",
		Description: "Lists the unit's staff invitations ordered by createdAt descending, then id, filtered by status and staff record.",
	})
	app.Stub[createInvitationInput, keyed[Invitation]](c, unitScope, "auth.invitation.create", huma.Operation{
		OperationID: "createInvitation", Method: nethttp.MethodPost, Path: "/invitations",
		Summary:       "Undang staf",
		Description:   "Emails a staff record of the unit a single-use link to sign in with the named roles. Problems: account-exists, invitation-pending, role-not-grantable, identity-provider-unavailable.",
		RequestBody:   &huma.RequestBody{Description: "The staff record, email address and roles to invite."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        append([]int{nethttp.StatusConflict}, bodyErrors...),
	})
	app.Stub[resendInvitationInput, keyed[Invitation]](c, unitScope, "auth.invitation.resend", huma.Operation{
		OperationID: "resendInvitation", Method: nethttp.MethodPost, Path: "/invitations/{invitationId}/resend",
		Summary:       "Kirim ulang undangan",
		Description:   "Sends a new invitation that replaces this one; the old link stops working. Problems: invitation-not-resendable, identity-provider-unavailable.",
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	})
	app.Stub[InvitationPath, result[Invitation]](c, unitScope, "auth.invitation.revoke", huma.Operation{
		OperationID: "revokeInvitation", Method: nethttp.MethodPost, Path: "/invitations/{invitationId}/revoke",
		Summary:     "Batalkan undangan",
		Description: "Cancels a pending invitation; its link stops working. Problems: invitation-not-pending.",
		Errors:      []int{nethttp.StatusConflict},
	})
}

// invitationTokenScheme names the security scheme of inspectInvitation: the
// holder of an invitation link proves it with the link's token instead of a
// Clerk session.
const invitationTokenScheme = "invitationToken"

// declareInvitationToken adds the invitation token scheme to api's document.
func declareInvitationToken(api huma.API) {
	components := api.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes[invitationTokenScheme] = &huma.SecurityScheme{
		Type: "apiKey", In: "header", Name: "X-Invitation-Token",
		Description: "The single-use token from an invitation link, base64url without padding (32 bytes). Only inspectInvitation takes it.",
	}
}
