package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// DepositCreated is published after a collective deposit commits.
const DepositCreated = "finance.deposit_created"

// DepositCreatedV1 is version 1 of DepositCreated's payload. A breaking change
// adds a V2 and publishes both until every consumer has moved.
type DepositCreatedV1 struct {
	SchemaVersion int          `json:"schema_version"`
	BatchID       value.ID     `json:"batch_id"`
	Total         value.Rupiah `json:"total"`
	Count         int          `json:"count"`
}
