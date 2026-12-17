package finance

import "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"

// Events finance publishes through its outbox. Payloads are versioned: a
// consumer decodes the version it knows and ignores fields it does not.
const (
	// DepositCreated is published after a collective deposit commits.
	DepositCreated = domain.DepositCreated
	// SavingsAccountOpened is published when a student savings account is opened.
	SavingsAccountOpened = domain.SavingsAccountOpened
	// SavingsAccountStatusChanged is published when a savings account is frozen, unfrozen, or closed.
	SavingsAccountStatusChanged = domain.SavingsAccountStatusChanged
)

// DepositCreatedV1 is version 1 of DepositCreated's payload.
type DepositCreatedV1 = domain.DepositCreatedV1

// SavingsAccountOpenedV1 is version 1 of SavingsAccountOpened's payload.
type SavingsAccountOpenedV1 = domain.SavingsAccountOpenedV1

// SavingsAccountStatusChangedV1 is version 1 of SavingsAccountStatusChanged's payload.
type SavingsAccountStatusChangedV1 = domain.SavingsAccountStatusChangedV1
