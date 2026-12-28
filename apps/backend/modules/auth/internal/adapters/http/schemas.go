package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MFAState says whether the account needs a second factor and whether the
// current session shows one.
type MFAState struct {
	Required bool `json:"required" doc:"The account holds a role that needs a second factor (spec 0005 BR-009)."`
	Verified bool `json:"verified" doc:"The current session's fva claim shows a verified second factor."`
}

// Account is a Cendekia account. It never carries the Clerk user ID.
type Account struct {
	ID            value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Kind          string     `json:"kind" enum:"staff,board,console,guardian,student" doc:"staff links to a people staff record; board is a foundation board member; console is Cendekia staff; guardian is a parent or guardian without staff access; student is a student who signs in as themself."`
	StaffID       *value.ID  `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Present when kind is staff."`
	FoundationID  *value.ID  `json:"foundationId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent when kind is console."`
	Status        string     `json:"status" enum:"active,deactivated"`
	MFAEnrolled   *bool      `json:"mfaEnrolled,omitempty" nullable:"false" doc:"Whether the Clerk user has a second factor; only in getAccount and listAccounts."`
	DeactivatedAt *time.Time `json:"deactivatedAt,omitempty" nullable:"false"`
	CreatedAt     time.Time  `json:"createdAt"`
	Version       int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes Account in the OpenAPI document.
func (Account) SchemaDescription() string {
	return "A Cendekia account: who it belongs to and whether it may sign in."
}

// MyAccount is the caller's account, or the news that there is none yet.
type MyAccount struct {
	Linked      bool     `json:"linked" doc:"false when the Clerk user has no account yet (only invitations work)."`
	Account     *Account `json:"account,omitempty" nullable:"false"`
	DisplayName *string  `json:"displayName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"The signed-in staff member's name when available."`
	MFA         MFAState `json:"mfa"`
}

// SchemaDescription describes MyAccount in the OpenAPI document.
func (MyAccount) SchemaDescription() string {
	return "The signed-in caller's account and second-factor state."
}

// Invitation is a staff invitation of the current unit. The email is only
// ever shown masked.
type Invitation struct {
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Purpose     string     `json:"purpose" enum:"new_account,relink"`
	StaffID     value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	AccountID   *value.ID  `json:"accountId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Present once accepted, and for relink invitations from the start."`
	Roles       []string   `json:"roles" minItems:"1" maxItems:"8" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,console_staff"`
	MaskedEmail string     `json:"maskedEmail" maxLength:"254" pattern:"^[^\\x00-\\x1f]*$" doc:"First character of the local part, asterisks, and the domain, e.g. f***@gmail.com."`
	Status      string     `json:"status" enum:"pending,accepted,revoked,expired"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	InvitedBy   value.ID   `json:"invitedBy" format:"uuid" maxLength:"36" doc:"AccountID of the operator or principal who sent it."`
	AcceptedAt  *time.Time `json:"acceptedAt,omitempty" nullable:"false"`
	CreatedAt   time.Time  `json:"createdAt"`
	Version     int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes Invitation in the OpenAPI document.
func (Invitation) SchemaDescription() string {
	return "An invitation for a staff record of the unit to sign in with the named roles."
}

// InvitationPage is a page of invitations, newest first.
type InvitationPage struct {
	Items      []Invitation `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes InvitationPage in the OpenAPI document.
func (InvitationPage) SchemaDescription() string {
	return "A page of invitations ordered by createdAt descending, then id."
}

// CreateInvitationRequest invites a staff record of the current unit.
type CreateInvitationRequest struct {
	StaffID value.ID `json:"staffId" format:"uuid" maxLength:"36" doc:"A staff record of the current unit (spec 0007)."`
	Email   string   `json:"email" format:"email" minLength:"3" maxLength:"254" doc:"Stored lowercased and trimmed. Never echoed in errors."`
	Roles   []string `json:"roles" minItems:"1" maxItems:"6" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal"`
}

// InvitationToken is the token from the email link: 32 bytes, base64url
// without padding.
type InvitationToken struct {
	Token string `json:"token" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$" doc:"The token from the email link, base64url without padding (32 bytes)."`
}

// InvitationPreview is what the holder of an invitation link may see before
// signing in.
type InvitationPreview struct {
	Kind           string    `json:"kind" enum:"staff,board"`
	Status         string    `json:"status" enum:"pending,accepted,revoked,expired"`
	UnitName       *string   `json:"unitName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"Present for staff invitations."`
	FoundationName *string   `json:"foundationName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	MaskedEmail    string    `json:"maskedEmail" maxLength:"254" pattern:"^[^\\x00-\\x1f]*$"`
	Roles          []string  `json:"roles" maxItems:"8" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,console_staff"`
	ExpiresAt      time.Time `json:"expiresAt"`
}

// SchemaDescription describes InvitationPreview in the OpenAPI document.
func (InvitationPreview) SchemaDescription() string {
	return "The unit or foundation, roles, masked email and expiry an invitation link shows."
}

// AcceptedInvitation is the account an accepted invitation created or linked.
type AcceptedInvitation struct {
	Account Account   `json:"account"`
	UnitID  *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"The unit to open first; absent for board invitations (the unit switcher decides)."`
}

// SchemaDescription describes AcceptedInvitation in the OpenAPI document.
func (AcceptedInvitation) SchemaDescription() string {
	return "The caller's account after accepting, and the unit to open first."
}

// SchemaDescription describes MFAState in the OpenAPI document.
func (MFAState) SchemaDescription() string {
	return "Whether the account needs a second factor and whether this session has one."
}

// SchemaDescription describes CreateInvitationRequest in the OpenAPI document.
func (CreateInvitationRequest) SchemaDescription() string {
	return "The staff record, email address and roles of a new invitation."
}

// SchemaDescription describes InvitationToken in the OpenAPI document.
func (InvitationToken) SchemaDescription() string {
	return "The single-use token from an invitation link."
}

// AccountPage is a page of accounts with a membership in the current unit.
type AccountPage struct {
	Items      []Account `json:"items" maxItems:"200"`
	NextCursor *string   `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes AccountPage in the OpenAPI document.
func (AccountPage) SchemaDescription() string {
	return "A page of the unit's accounts ordered by createdAt, then id."
}

// ResetSignInRequest optionally moves the account to a new email address.
type ResetSignInRequest struct {
	NewEmail *string `json:"newEmail,omitempty" format:"email" minLength:"3" maxLength:"254" nullable:"false" doc:"When given, a relink invitation is sent to this address (FR-021)."`
}

// SchemaDescription describes ResetSignInRequest in the OpenAPI document.
func (ResetSignInRequest) SchemaDescription() string {
	return "An optional new email address for the account's next sign-in."
}

// ResetSignInResult is the account after its sessions and second factors
// were cleared, and the relink invitation when one was sent.
type ResetSignInResult struct {
	Account          Account     `json:"account"`
	RelinkInvitation *Invitation `json:"relinkInvitation,omitempty" nullable:"false"`
}

// SchemaDescription describes ResetSignInResult in the OpenAPI document.
func (ResetSignInResult) SchemaDescription() string {
	return "The account after a sign-in reset, and the relink invitation if one was sent."
}

// BoardInvitation invites a foundation board member. The email is only ever
// shown masked.
type BoardInvitation struct {
	ID           value.ID  `json:"id" format:"uuid" maxLength:"36"`
	FoundationID value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	MaskedEmail  string    `json:"maskedEmail" maxLength:"254" pattern:"^[^\\x00-\\x1f]*$"`
	Status       string    `json:"status" enum:"pending,accepted,revoked,expired"`
	AccountID    *value.ID `json:"accountId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ExpiresAt    time.Time `json:"expiresAt"`
	InvitedBy    value.ID  `json:"invitedBy" format:"uuid" maxLength:"36"`
	CreatedAt    time.Time `json:"createdAt"`
	Version      int32     `json:"version" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes BoardInvitation in the OpenAPI document.
func (BoardInvitation) SchemaDescription() string {
	return "An invitation for a foundation board member to sign in with read-only access."
}

// BoardInvitationPage is a page of board invitations, newest first.
type BoardInvitationPage struct {
	Items      []BoardInvitation `json:"items" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes BoardInvitationPage in the OpenAPI document.
func (BoardInvitationPage) SchemaDescription() string {
	return "A page of a foundation's board invitations ordered by createdAt descending, then id."
}

// CreateBoardInvitationRequest invites a board member of a foundation.
type CreateBoardInvitationRequest struct {
	FoundationID value.ID `json:"foundationId" format:"uuid" maxLength:"36"`
	Email        string   `json:"email" format:"email" minLength:"3" maxLength:"254" doc:"Stored lowercased and trimmed. Never echoed in errors."`
}

// SchemaDescription describes CreateBoardInvitationRequest in the OpenAPI document.
func (CreateBoardInvitationRequest) SchemaDescription() string {
	return "The foundation and email address of a new board invitation."
}
