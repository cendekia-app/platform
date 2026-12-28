// Package http is access's HTTP adapter: Huma operations that read a request,
// call a use case and turn domain errors into RFC 9457 problems.
package http

import (
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// HeldPermission is one permission the caller or a role holds, with the
// relation that limits it.
type HeldPermission struct {
	Key      string `json:"key" maxLength:"80" pattern:"^[a-z]+\\.[a-z_]+\\.[a-z_]+$" example:"finance.deposit.create"`
	Relation string `json:"relation" enum:"all,own" doc:"all: every record of the unit; own: only records the relation allows." example:"all"`
}

// SchemaDescription describes HeldPermission in the OpenAPI document.
func (HeldPermission) SchemaDescription() string {
	return "A permission and its relation: all records of the unit, or only the caller's own (class, custody)."
}

// MyAccess is the caller's access in the current unit (FR-006).
type MyAccess struct {
	UnitID       value.ID         `json:"unitId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Roles        []string         `json:"roles" maxItems:"9" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,console_staff"`
	ReadOnly     bool             `json:"readOnly" doc:"True when the membership may only read."`
	SupportGrant *string          `json:"supportGrant,omitempty" enum:"read,write" nullable:"false" doc:"Present when the caller is console staff acting under a support grant."`
	Permissions  []HeldPermission `json:"permissions" maxItems:"300"`
}

// SchemaDescription describes MyAccess in the OpenAPI document.
func (MyAccess) SchemaDescription() string {
	return "The caller's roles, read-only state and held permissions in the unit named by X-Unit-ID."
}

// Role is one built-in role and what it holds (FR-001).
type Role struct {
	Key         string           `json:"key" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,console_staff" example:"treasurer"`
	ReadOnly    bool             `json:"readOnly" doc:"True when the role holds no write permission."`
	MFARequired bool             `json:"mfaRequired" doc:"True when the role requires a second factor (BR-009)."`
	GrantableBy []string         `json:"grantableBy" maxItems:"9" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,console_staff"`
	Permissions []HeldPermission `json:"permissions" maxItems:"300"`
}

// SchemaDescription describes Role in the OpenAPI document.
func (Role) SchemaDescription() string {
	return "A built-in role, whether it needs a second factor, who may grant it and its permissions."
}

// RolePage is a page of roles in display order.
type RolePage struct {
	Items      []Role  `json:"items" maxItems:"50"`
	NextCursor *string `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes RolePage in the OpenAPI document.
func (RolePage) SchemaDescription() string {
	return "Roles in display order (operator, principal, treasurer, teller, homeroom_teacher, teacher, foundation_board, guardian, console_staff), then key."
}

// Membership is one account's access to the current unit.
type Membership = domain.Membership

// MembershipPage is a cursor-paginated page of memberships.
type MembershipPage struct {
	Items      []Membership `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes MembershipPage in the OpenAPI document.
func (MembershipPage) SchemaDescription() string {
	return "Memberships ordered by createdAt, then accountId."
}

// CreateMembershipRequest grants roles to an existing staff account.
type CreateMembershipRequest struct {
	AccountID value.ID `json:"accountId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"`
	Roles     []string `json:"roles" minItems:"1" maxItems:"6" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal"`
}

// SchemaDescription describes CreateMembershipRequest in the OpenAPI document.
func (CreateMembershipRequest) SchemaDescription() string {
	return "The account to give access to and the unit roles to grant (FR-011, FR-013)."
}

// UpdateMembershipRequest replaces a membership's roles.
type UpdateMembershipRequest struct {
	Roles []string `json:"roles" minItems:"1" maxItems:"6" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal"`
}

// SchemaDescription describes UpdateMembershipRequest in the OpenAPI document.
func (UpdateMembershipRequest) SchemaDescription() string {
	return "The membership's new set of unit roles; the old set is kept in the audit entry."
}

// SupportGrant lets Cendekia support act in the unit for a limited time.
type SupportGrant = domain.SupportGrant

// Onboarding says how far the preparation of a unit is.
type Onboarding = domain.Onboarding

// SupportGrantPage is a cursor-paginated page of support grants.
type SupportGrantPage struct {
	Items      []SupportGrant `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes SupportGrantPage in the OpenAPI document.
func (SupportGrantPage) SchemaDescription() string {
	return "Support grants ordered by startsAt descending, then id."
}

// CreateSupportGrantRequest asks for support access to the current unit.
type CreateSupportGrantRequest struct {
	Access string `json:"access" enum:"read,write" example:"read"`
	Hours  int32  `json:"hours" format:"int32" minimum:"1" maximum:"72" example:"24"`
	Reason string `json:"reason" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" example:"Memeriksa laporan setoran yang tidak muncul"`
}

// SchemaDescription describes CreateSupportGrantRequest in the OpenAPI document.
func (CreateSupportGrantRequest) SchemaDescription() string {
	return "Access level, duration in hours (1 to 72) and reason for a support grant (FR-021)."
}

// CreateOnboardingGrantRequest asks for onboarding access to a new unit.
type CreateOnboardingGrantRequest struct {
	Days   int32  `json:"days" format:"int32" minimum:"1" maximum:"14" example:"7"`
	Reason string `json:"reason" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" example:"Menyiapkan data awal unit baru"`
}

// SchemaDescription describes CreateOnboardingGrantRequest in the OpenAPI document.
func (CreateOnboardingGrantRequest) SchemaDescription() string {
	return "Duration in days (1 to 14) and reason for a write onboarding grant on a unit without staff (FR-022)."
}

// BoardMember is a board account granted a foundation.
type BoardMember = domain.BoardMember

// BoardMemberPage is a cursor-paginated page of board members.
type BoardMemberPage struct {
	Items      []BoardMember `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes BoardMemberPage in the OpenAPI document.
func (BoardMemberPage) SchemaDescription() string {
	return "Board members ordered by createdAt, then accountId."
}
