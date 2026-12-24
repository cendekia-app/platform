package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PayoutClass is one class of a payout day.
type PayoutClass struct {
	ClassGroupID    value.ID     `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName       *string      `json:"className,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RemainingCount  int32        `json:"remainingCount" format:"int32" minimum:"0" maximum:"1000" doc:"Pupils with savings who were not paid yet; 0 once the payout ended."`
	RemainingAmount value.Rupiah `json:"remainingAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	PaidCount       int32        `json:"paidCount" format:"int32" minimum:"0" maximum:"1000"`
	PaidAmount      value.Rupiah `json:"paidAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

// SchemaDescription describes PayoutClass in the OpenAPI document.
func (PayoutClass) SchemaDescription() string {
	return "One class of a payout day, with the money paid and still to hand out."
}

// PayoutBatch is one payout day.
type PayoutBatch struct {
	ID              value.ID      `json:"id" format:"uuid" maxLength:"36"`
	PayOn           value.Date    `json:"payOn" format:"date" maxLength:"10"`
	Status          string        `json:"status" enum:"waiting,open,closed,rejected,cancelled"`
	Classes         []PayoutClass `json:"classes" maxItems:"200" nullable:"false" doc:"Only the classes the caller may read."`
	Reason          *string       `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was sent back or cancelled." nullable:"false"`
	RequestedBy     value.ID      `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedByName *string       `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedByYou  *bool         `json:"requestedByYou,omitempty" doc:"The caller planned it, so they cannot approve it. Absent when that could not be checked." nullable:"false"`
	RequestedAt     time.Time     `json:"requestedAt" format:"date-time" maxLength:"40"`
	DecidedByName   *string       `json:"decidedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	DecidedAt       *time.Time    `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	EndedAt         *time.Time    `json:"endedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	Version         int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes PayoutBatch in the OpenAPI document.
func (PayoutBatch) SchemaDescription() string {
	return "A day on which some classes collect their savings."
}

// PayoutBatchPage describes one page of payouts.
type PayoutBatchPage struct {
	Items      []PayoutBatch `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes PayoutBatchPage in the OpenAPI document.
func (PayoutBatchPage) SchemaDescription() string { return "One page of payout days." }

// CreatePayoutBatchRequest plans a payout day.
type CreatePayoutBatchRequest struct {
	PayOn         value.Date `json:"payOn" format:"date" maxLength:"10"`
	ClassGroupIDs []value.ID `json:"classGroupIds" minItems:"1" maxItems:"200" nullable:"false" format:"uuid" maxLength:"36"`
}

// SchemaDescription describes CreatePayoutBatchRequest in the OpenAPI document.
func (CreatePayoutBatchRequest) SchemaDescription() string { return "The day and the classes." }

// DuePayout is an account whose whole balance may be handed to a guardian.
type DuePayout struct {
	AccountID    value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID    value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName  *string      `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	ClassGroupID *value.ID    `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ClassName    *string      `json:"className,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	BatchID      *value.ID    `json:"batchId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Reason       string       `json:"reason" enum:"scheduled,graduated,withdrawn,transferred_out"`
	LeftOn       *value.Date  `json:"leftOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Amount       value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000" doc:"The whole balance."`
	Blocked      *string      `json:"blocked,omitempty" enum:"account-frozen,debit-pending,deposit-pending" doc:"Why it cannot be paid yet." nullable:"false"`
}

// SchemaDescription describes DuePayout in the OpenAPI document.
func (DuePayout) SchemaDescription() string { return "Savings ready to be handed back." }

// DuePayoutPage describes one page of the desk list.
type DuePayoutPage struct {
	Items       []DuePayout  `json:"items" maxItems:"200" nullable:"false"`
	TotalCount  int32        `json:"totalCount" format:"int32" minimum:"0" maximum:"1000000" doc:"Accounts in the whole filtered list."`
	TotalAmount value.Rupiah `json:"totalAmount" format:"int64" minimum:"0" maximum:"9007199254740991"`
	NextCursor  *string      `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DuePayoutPage in the OpenAPI document.
func (DuePayoutPage) SchemaDescription() string {
	return "One page of savings ready to be handed back."
}

// PayPayoutRequest pays one account in full.
type PayPayoutRequest struct {
	AccountID         value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	PaidFromAccountID value.ID     `json:"paidFromAccountId" format:"uuid" maxLength:"36" doc:"The safe (treasurer) or the caller's own custody account (teller)."`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000" doc:"The balance shown to the guardian. A different balance is refused."`
	Channel           string       `json:"channel" enum:"teller_pin"`
	GuardianID        value.ID     `json:"guardianId" format:"uuid" maxLength:"36"`
	PIN               string       `json:"pin" minLength:"6" maxLength:"6" pattern:"^[0-9]{6}$" writeOnly:"true" doc:"Never echoed, logged or stored."`
}

// SchemaDescription describes PayPayoutRequest in the OpenAPI document.
func (PayPayoutRequest) SchemaDescription() string {
	return "The account, the paying cash and the guardian's PIN."
}

// Payout is one balance handed to a guardian.
type Payout struct {
	ID            value.ID     `json:"id" format:"uuid" maxLength:"36"`
	AccountID     value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID     value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName   *string      `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	BatchID       *value.ID    `json:"batchId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ClassGroupID  *value.ID    `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ClassName     *string      `json:"className,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Reason        string       `json:"reason" enum:"scheduled,graduated,withdrawn,transferred_out"`
	Amount        value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	PostingDate   value.Date   `json:"postingDate" format:"date" maxLength:"10"`
	ReceiptNumber string       `json:"receiptNumber" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	GuardianID    value.ID     `json:"guardianId" format:"uuid" maxLength:"36"`
	PaidByName    *string      `json:"paidByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	PaidAt        time.Time    `json:"paidAt" format:"date-time" maxLength:"40"`
	ClosedAccount bool         `json:"closedAccount" doc:"The pupil had left, so the account was closed."`
}

// SchemaDescription describes Payout in the OpenAPI document.
func (Payout) SchemaDescription() string { return "Savings handed to a guardian." }

// PayoutPage describes one page of payments.
type PayoutPage struct {
	Items      []Payout `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes PayoutPage in the OpenAPI document.
func (PayoutPage) SchemaDescription() string { return "One page of payments." }
