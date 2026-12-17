package auth

import "github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"

// Events auth publishes through its outbox. Payloads are versioned: a
// consumer decodes the version it knows and ignores fields it does not.
const (
	// InvitationSent is published when a staff or board invitation is created
	// or resent.
	InvitationSent = domain.InvitationSent
	// InvitationAccepted is published when an invitation is accepted.
	InvitationAccepted = domain.InvitationAccepted
	// AccountDeactivated is published when an account is deactivated.
	AccountDeactivated = domain.AccountDeactivated
	// AccountReactivated is published when an account is reactivated.
	AccountReactivated = domain.AccountReactivated
)

// InvitationSentV1 is version 1 of InvitationSent's payload.
type InvitationSentV1 = domain.InvitationSentV1

// InvitationAcceptedV1 is version 1 of InvitationAccepted's payload.
type InvitationAcceptedV1 = domain.InvitationAcceptedV1

// AccountDeactivatedV1 is version 1 of AccountDeactivated's payload.
type AccountDeactivatedV1 = domain.AccountDeactivatedV1

// AccountReactivatedV1 is version 1 of AccountReactivated's payload.
type AccountReactivatedV1 = domain.AccountReactivatedV1
