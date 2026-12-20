// Package domain holds access's business types and rules. It imports nothing
// from the application or adapters.
package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Event names access publishes (spec 0005, Events).
const (
	OperatorExpiryRefused = "access.operator_expiry_refused"
	MembershipChanged     = "access.membership_changed"
	SupportGrantCreated   = "access.support_grant_created"
	SupportGrantRevoked   = "access.support_grant_revoked"
)

// MembershipChange says what happened to a membership.
type MembershipChange string

// The membership changes MembershipChangedV1 reports.
const (
	MembershipCreated      MembershipChange = "created"
	MembershipRolesChanged MembershipChange = "roles_changed"
	MembershipRevoked      MembershipChange = "revoked"
)

// MembershipChangedV1 is version 1 of the access.membership_changed payload.
type MembershipChangedV1 struct {
	UnitID        value.ID         `json:"unitId"`
	AccountID     value.ID         `json:"accountId"`
	Change        MembershipChange `json:"change"`
	Roles         []string         `json:"roles"`
	PreviousRoles []string         `json:"previousRoles,omitempty"`
}

// SupportGrantCreatedV1 is version 1 of the access.support_grant_created
// payload. Privacy records the audit reference interval from it.
type SupportGrantCreatedV1 struct {
	SchemaVersion int       `json:"schema_version"`
	UnitID        value.ID  `json:"unit_id"`
	GrantID       value.ID  `json:"grant_id"`
	Kind          string    `json:"kind"`   // support or onboarding
	Access        string    `json:"access"` // read or write
	StartsAt      time.Time `json:"starts_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

// SupportGrantRevokedV1 is version 1 of the access.support_grant_revoked
// payload. Privacy closes the audit reference interval from it.
type SupportGrantRevokedV1 struct {
	SchemaVersion int       `json:"schema_version"`
	UnitID        value.ID  `json:"unit_id"`
	GrantID       value.ID  `json:"grant_id"`
	RevokedAt     time.Time `json:"revoked_at"`
}

// OperatorExpiryRefusedV1 identifies the membership that needs a replacement operator.
type OperatorExpiryRefusedV1 struct {
	UnitID    value.ID   `json:"unitId"`
	AccountID value.ID   `json:"accountId"`
	EndsOn    value.Date `json:"endsOn"`
}
