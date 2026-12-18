package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

const (
	// DepositCreated is published after a collective deposit commits.
	DepositCreated = "finance.deposit_created"
	// SavingsAccountOpened is published when a student savings account is opened.
	SavingsAccountOpened = "finance.savings_account_opened"
	// SavingsAccountStatusChanged is published when a savings account is frozen, unfrozen, or closed.
	SavingsAccountStatusChanged = "finance.savings_account_status_changed"
)

// DepositCreatedV1 is version 1 of DepositCreated's payload. A breaking change
// adds a V2 and publishes both until every consumer has moved.
type DepositCreatedV1 struct {
	SchemaVersion int          `json:"schema_version"`
	BatchID       value.ID     `json:"batch_id"`
	Total         value.Rupiah `json:"total"`
	Count         int          `json:"count"`
}

// SavingsAccountOpenedV1 is version 1 of SavingsAccountOpened's payload.
type SavingsAccountOpenedV1 struct {
	SchemaVersion int        `json:"schema_version"`
	AccountID     value.ID   `json:"account_id"`
	StudentID     value.ID   `json:"student_id"`
	UnitID        value.ID   `json:"unit_id"`
	OpenedOn      value.Date `json:"opened_on"`
}

// SavingsAccountStatusChangedV1 is version 1 of SavingsAccountStatusChanged's payload.
type SavingsAccountStatusChangedV1 struct {
	SchemaVersion int      `json:"schema_version"`
	AccountID     value.ID `json:"account_id"`
	UnitID        value.ID `json:"unit_id"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	ChangedBy     value.ID `json:"changed_by"`
}
