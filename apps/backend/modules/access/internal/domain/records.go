package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Membership struct {
	AccountID     value.ID   `json:"accountId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"`
	StaffID       *value.ID  `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a72"`
	DisplayName   *string    `json:"displayName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"From people; absent for board accounts without a staff record."`
	Roles         []string   `json:"roles" minItems:"1" maxItems:"9" uniqueItems:"true" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,console_staff"`
	ReadOnly      bool       `json:"readOnly"`
	Status        string     `json:"status" enum:"active,revoked" example:"active"`
	AccountStatus string     `json:"accountStatus" enum:"active,deactivated" example:"active"`
	RevokedAt     *time.Time `json:"revokedAt,omitempty" format:"date-time" nullable:"false"`
	CreatedAt     time.Time  `json:"createdAt" format:"date-time" example:"2027-01-04T02:00:00Z"`
	Version       int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647" example:"1"`
}

// SchemaDescription describes Membership in the OpenAPI document.
func (Membership) SchemaDescription() string {
	return "An account's roles in the unit, whether it may only read, and its state. Revoked memberships stay readable (BR-008)."
}

type SupportGrant struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a73"`
	Kind      string     `json:"kind" enum:"support,onboarding" example:"support"`
	Access    string     `json:"access" enum:"read,write" example:"read"`
	Reason    string     `json:"reason" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" example:"Memeriksa laporan setoran yang tidak muncul"`
	StartsAt  time.Time  `json:"startsAt" format:"date-time" example:"2027-01-04T02:00:00Z"`
	ExpiresAt time.Time  `json:"expiresAt" format:"date-time" example:"2027-01-05T02:00:00Z"`
	GrantedBy value.ID   `json:"grantedBy" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"`
	Status    string     `json:"status" enum:"active,expired,revoked" example:"active"`
	RevokedAt *time.Time `json:"revokedAt,omitempty" format:"date-time" nullable:"false"`
}

// SchemaDescription describes SupportGrant in the OpenAPI document.
func (SupportGrant) SchemaDescription() string {
	return "A support or onboarding grant: its access level, reason, interval and state."
}

// Onboarding says whether Cendekia still prepares a unit or the unit's own staff have taken over.
type Onboarding struct {
	State     string     `json:"state" enum:"none,open,staffed" example:"open" doc:"open: Cendekia may work in the unit until expiresAt; staffed: an operator or principal is in and that access has ended."`
	ExpiresAt *time.Time `json:"expiresAt,omitempty" format:"date-time" nullable:"false"`
}

// SchemaDescription describes Onboarding in the OpenAPI document.
func (Onboarding) SchemaDescription() string {
	return "How far the preparation of a unit by Cendekia is."
}

type BoardMember struct {
	AccountID    value.ID  `json:"accountId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"`
	FoundationID value.ID  `json:"foundationId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a60"`
	CreatedAt    time.Time `json:"createdAt" format:"date-time" example:"2027-01-04T02:00:00Z"`
}

// SchemaDescription describes BoardMember in the OpenAPI document.
func (BoardMember) SchemaDescription() string {
	return "A foundation board account, which reads every unit of the foundation (FR-017)."
}
