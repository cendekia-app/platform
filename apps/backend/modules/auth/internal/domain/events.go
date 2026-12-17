// Package domain holds auth's business types and rules. It imports nothing
// from the application or adapters.
package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Event names auth publishes (spec 0003, Events). Payloads carry no email
// address and no Clerk user ID.
const (
	InvitationSent     = "auth.invitation_sent"
	InvitationAccepted = "auth.invitation_accepted"
	AccountDeactivated = "auth.account_deactivated"
	AccountReactivated = "auth.account_reactivated"
)

// InvitationSentV1 is version 1 of the auth.invitation_sent payload. UnitID
// is the event unit; for a board invitation it is the foundation's first unit
// by creation.
type InvitationSentV1 struct {
	InvitationID         value.ID  `json:"invitationId"`
	Kind                 string    `json:"kind"` // staff or board
	UnitID               value.ID  `json:"unitId"`
	FoundationID         *value.ID `json:"foundationId,omitempty"`
	StaffID              *value.ID `json:"staffId,omitempty"`
	ReplacesInvitationID *value.ID `json:"replacesInvitationId,omitempty"`
	ExpiresAt            time.Time `json:"expiresAt"`
}

// InvitationAcceptedV1 is version 1 of the auth.invitation_accepted payload.
type InvitationAcceptedV1 struct {
	InvitationID value.ID  `json:"invitationId"`
	AccountID    value.ID  `json:"accountId"`
	UnitID       value.ID  `json:"unitId"`
	StaffID      *value.ID `json:"staffId,omitempty"`
	Purpose      string    `json:"purpose,omitempty"` // new_account or relink
	AcceptedAt   time.Time `json:"acceptedAt"`
}

// AccountDeactivatedV1 is version 1 of the auth.account_deactivated payload.
// UnitID is the unit the operator acted in.
type AccountDeactivatedV1 struct {
	AccountID     value.ID  `json:"accountId"`
	UnitID        value.ID  `json:"unitId"`
	DeactivatedAt time.Time `json:"deactivatedAt"`
}

// AccountReactivatedV1 is version 1 of the auth.account_reactivated payload.
type AccountReactivatedV1 struct {
	AccountID     value.ID  `json:"accountId"`
	UnitID        value.ID  `json:"unitId"`
	ReactivatedAt time.Time `json:"reactivatedAt"`
}
