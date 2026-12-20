package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PaymentCommand struct {
	Action, Key, Reason string
	ID                  value.ID
	Version             int32
	Body                CreatePurposePaymentRequest
}

// CreatePurposePaymentRequest describes create purpose payment request.
type CreatePurposePaymentRequest struct {
	PurposeID         value.ID     `json:"purposeId" format:"uuid" maxLength:"36"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	PaidFromAccountID value.ID     `json:"paidFromAccountId" format:"uuid" maxLength:"36" doc:"The safe or a bank account."`
	Recipient         string       `json:"recipient" minLength:"3" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Reference         string       `json:"reference" minLength:"1" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes CreatePurposePaymentRequest in the OpenAPI document.
func (CreatePurposePaymentRequest) SchemaDescription() string {
	return "Create purpose payment request."
}

// PurposePayment describes purpose payment.
type PurposePayment struct {
	ID                value.ID     `json:"id" format:"uuid" maxLength:"36"`
	PurposeID         value.ID     `json:"purposeId" format:"uuid" maxLength:"36"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	PaidFromAccountID value.ID     `json:"paidFromAccountId" format:"uuid" maxLength:"36"`
	Recipient         string       `json:"recipient" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Reference         string       `json:"reference" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Status            string       `json:"status" enum:"pending_approval,paid,rejected"`
	PostingDate       *value.Date  `json:"postingDate,omitempty" format:"date" maxLength:"10" nullable:"false"`
	DecisionReason    *string      `json:"decisionReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedBy       value.ID     `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt       time.Time    `json:"requestedAt" format:"date-time" maxLength:"40"`
	DecidedBy         *value.ID    `json:"decidedBy,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	DecidedAt         *time.Time   `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	Version           int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes PurposePayment in the OpenAPI document.
func (PurposePayment) SchemaDescription() string { return "Purpose payment." }

// PurposePaymentPage describes purpose payment page.
type PurposePaymentPage struct {
	Items      []PurposePayment `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes PurposePaymentPage in the OpenAPI document.
func (PurposePaymentPage) SchemaDescription() string { return "One page of purpose payment records." }
