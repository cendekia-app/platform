package billing

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Events billing publishes through its outbox. Payloads are versioned and
// snake_case: a consumer decodes the version it knows and ignores fields it
// does not.
const (
	// CreditToppedUp is published when a topup entry is appended (FR-016, FR-018).
	CreditToppedUp = "billing.credit_topped_up"
	// CreditLow is published when available credit crosses below the alert
	// threshold, once per crossing (FR-020).
	CreditLow = "billing.credit_low"
	// SupportAnswered is published when Cendekia writes in a question that came from the app (spec 0030, FR-014).
	SupportAnswered = "billing.support_answered"
)

// SupportAnsweredV1 is version 1 of SupportAnswered's payload: who asked, and which question.
type SupportAnsweredV1 struct {
	AccountID  value.ID `json:"accountId"`
	QuestionID value.ID `json:"questionId"`
}

// CreditToppedUpV1 is version 1 of CreditToppedUp's payload. Amounts are rupiah.
type CreditToppedUpV1 struct {
	FoundationID value.ID     `json:"foundation_id"`
	EntryID      value.ID     `json:"entry_id"`
	FundingID    value.ID     `json:"funding_id"`
	Amount       value.Rupiah `json:"amount"`
	BalanceAfter value.Rupiah `json:"balance_after"`
}

// CreditLowV1 is version 1 of CreditLow's payload. Amounts are rupiah.
type CreditLowV1 struct {
	FoundationID value.ID     `json:"foundation_id"`
	Available    value.Rupiah `json:"available"`
	Threshold    value.Rupiah `json:"threshold"`
}
