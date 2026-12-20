package access

import "github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"

// Events access publishes through its outbox. Payloads are versioned: a
// consumer decodes the version it knows and ignores fields it does not.
const (
	// MembershipChanged is published when a membership is created, its roles
	// change, or it is revoked.
	MembershipChanged = domain.MembershipChanged
	// SupportGrantCreated is published when a support or onboarding grant is
	// created.
	SupportGrantCreated = domain.SupportGrantCreated
	// SupportGrantRevoked is published when a support or onboarding grant is
	// revoked.
	SupportGrantRevoked = domain.SupportGrantRevoked
)

// MembershipChangedV1 is version 1 of MembershipChanged's payload.
type MembershipChangedV1 = domain.MembershipChangedV1

// SupportGrantCreatedV1 is version 1 of SupportGrantCreated's payload.
type SupportGrantCreatedV1 = domain.SupportGrantCreatedV1

// SupportGrantRevokedV1 is version 1 of SupportGrantRevoked's payload.
type SupportGrantRevokedV1 = domain.SupportGrantRevokedV1

// OperatorExpiryRefused alerts administrators that ending a membership would leave no operator.
const OperatorExpiryRefused = domain.OperatorExpiryRefused

type OperatorExpiryRefusedV1 = domain.OperatorExpiryRefusedV1
