package finance

import "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"

// Events finance publishes through its outbox. Payloads are versioned: a
// consumer decodes the version it knows and ignores fields it does not.
const (
	// DepositCreated is published after a collective deposit commits.
	DepositCreated = domain.DepositCreated
)

// DepositCreatedV1 is version 1 of DepositCreated's payload.
type DepositCreatedV1 = domain.DepositCreatedV1
