package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// DeductionPurpose describes deduction purpose.
type DeductionPurpose struct {
	ID             value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Name           string        `json:"name" minLength:"3" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	MaxAmount      *value.Rupiah `json:"maxAmount,omitempty" format:"int64" minimum:"1" maximum:"1000000000000" doc:"Cap per deduction; absent if none." nullable:"false"`
	Status         string        `json:"status" enum:"proposed,active,rejected,deactivated"`
	PendingAction  *string       `json:"pendingAction,omitempty" enum:"activate,deactivate,reactivate" nullable:"false"`
	PayableBalance *value.Rupiah `json:"payableBalance,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Collected and not yet paid out; present for treasurer and principal." nullable:"false"`
	ProposedBy     value.ID      `json:"proposedBy" format:"uuid" maxLength:"36"`
	ProposedAt     time.Time     `json:"proposedAt" format:"date-time" maxLength:"40"`
	DecidedBy      *value.ID     `json:"decidedBy,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	DecidedAt      *time.Time    `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	DecisionReason *string       `json:"decisionReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Version        int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
	UseCount       int32         `json:"useCount" format:"int32" minimum:"0" maximum:"2147483647" doc:"Approved deductions so far; pickers list the most used first."`
	ProposedByName *string       `json:"proposedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff member who proposed the pending or last change." nullable:"false"`
	ProposedByYou  *bool         `json:"proposedByYou,omitempty" doc:"The caller proposed it, so they cannot decide it. Absent when that could not be checked." nullable:"false"`
}

// SchemaDescription describes DeductionPurpose in the OpenAPI document.
func (DeductionPurpose) SchemaDescription() string { return "Deduction purpose." }

// CreateDeductionPurposeRequest describes create deduction purpose request.
type CreateDeductionPurposeRequest struct {
	Name      string        `json:"name" minLength:"3" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	MaxAmount *value.Rupiah `json:"maxAmount,omitempty" format:"int64" minimum:"1" maximum:"100000000" nullable:"false"`
}

// SchemaDescription describes CreateDeductionPurposeRequest in the OpenAPI document.
func (CreateDeductionPurposeRequest) SchemaDescription() string {
	return "Create deduction purpose request."
}

// RejectRequest describes reject request.
type RejectRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes RejectRequest in the OpenAPI document.
func (RejectRequest) SchemaDescription() string { return "Reject request." }

// CancelRequest describes cancel request.
type CancelRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes CancelRequest in the OpenAPI document.
func (CancelRequest) SchemaDescription() string { return "Cancel request." }

// CreateDeductionsRequest describes create deductions request.
type CreateDeductionsRequest struct {
	PurposeID    value.ID     `json:"purposeId" format:"uuid" maxLength:"36"`
	Amount       value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	AccountIDs   []value.ID   `json:"accountIds,omitempty" minItems:"1" maxItems:"60" uniqueItems:"true" nullable:"false"`
	ClassGroupID *value.ID    `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Note         *string      `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CreateDeductionsRequest in the OpenAPI document.
func (CreateDeductionsRequest) SchemaDescription() string {
	return "Exactly one of accountIds and classGroupId."
}

// Approval describes approval.
type Approval struct {
	Channel     string    `json:"channel" enum:"teller_pin,guardian_app" doc:"guardian_app arrives in v0.4.0 (spec 0025). Clients show an unknown channel as \"lainnya\"."`
	Decision    *string   `json:"decision,omitempty" enum:"approved,declined" nullable:"false"`
	GuardianID  value.ID  `json:"guardianId" format:"uuid" maxLength:"36"`
	DeskStaffID *value.ID `json:"deskStaffId,omitempty" format:"uuid" maxLength:"36" doc:"Present for teller_pin." nullable:"false"`
	DecidedAt   time.Time `json:"decidedAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes Approval in the OpenAPI document.
func (Approval) SchemaDescription() string { return "Approval." }

// Deduction describes deduction.
type Deduction struct {
	ID              value.ID     `json:"id" format:"uuid" maxLength:"36"`
	BatchID         value.ID     `json:"batchId" format:"uuid" maxLength:"36"`
	AccountID       value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID       value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName     *string      `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"From the people contract" nullable:"false"`
	PurposeID       value.ID     `json:"purposeId" format:"uuid" maxLength:"36"`
	PurposeName     *string      `json:"purposeName,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Amount          value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	Status          string       `json:"status" enum:"pending_approval,approved,declined,expired,cancelled"`
	Approval        *Approval    `json:"approval,omitempty" nullable:"false"`
	PostingDate     *value.Date  `json:"postingDate,omitempty" format:"date" maxLength:"10" doc:"Present when approved." nullable:"false"`
	CancelReason    *string      `json:"cancelReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedBy     value.ID     `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt     time.Time    `json:"requestedAt" format:"date-time" maxLength:"40"`
	ExpiresAt       time.Time    `json:"expiresAt" format:"date-time" maxLength:"40"`
	Version         int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
	RequestedByName *string      `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff member who recorded the request." nullable:"false"`
	RequestedByYou  *bool        `json:"requestedByYou,omitempty" doc:"The caller recorded it, so they cannot run its desk step. Absent when that could not be checked." nullable:"false"`
	ReceiptNumber   *string      `json:"receiptNumber,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Present once a desk decision was numbered." nullable:"false"`
}

// SchemaDescription describes Deduction in the OpenAPI document.
func (Deduction) SchemaDescription() string { return "Deduction." }

// SkippedStudent describes skipped student.
type SkippedStudent struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Reason    string   `json:"reason" enum:"no_account,account_frozen,account_closed"`
}

// SchemaDescription describes SkippedStudent in the OpenAPI document.
func (SkippedStudent) SchemaDescription() string { return "Skipped student." }

// DeductionBatch describes deduction batch.
type DeductionBatch struct {
	ID           value.ID         `json:"id" format:"uuid" maxLength:"36"`
	PurposeID    value.ID         `json:"purposeId" format:"uuid" maxLength:"36"`
	ClassGroupID *value.ID        `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Amount       value.Rupiah     `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	Count        int32            `json:"count" format:"int32" minimum:"1" maximum:"60"`
	Total        value.Rupiah     `json:"total" format:"int64" minimum:"1" maximum:"6000000000"`
	Deductions   []Deduction      `json:"deductions" minItems:"1" maxItems:"60" nullable:"false"`
	Skipped      []SkippedStudent `json:"skipped" maxItems:"60" nullable:"false"`
}

// SchemaDescription describes DeductionBatch in the OpenAPI document.
func (DeductionBatch) SchemaDescription() string { return "Deduction batch." }

// DeskDecisionRequest describes desk decision request.
type DeskDecisionRequest struct {
	Channel    string   `json:"channel" enum:"teller_pin"`
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	PIN        string   `json:"pin" minLength:"6" maxLength:"6" pattern:"^[0-9]{6}$" writeOnly:"true" doc:"Never echoed, logged or stored."`
}

// SchemaDescription describes DeskDecisionRequest in the OpenAPI document.
func (DeskDecisionRequest) SchemaDescription() string { return "Desk decision request." }

// CreateWithdrawalRequest describes create withdrawal request.
type CreateWithdrawalRequest struct {
	AccountID         value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	PaidFromAccountID value.ID     `json:"paidFromAccountId" format:"uuid" maxLength:"36" doc:"The safe (treasurer) or the caller's own custody account (teller), from 0012."`
	Note              *string      `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CreateWithdrawalRequest in the OpenAPI document.
func (CreateWithdrawalRequest) SchemaDescription() string { return "Create withdrawal request." }

// Withdrawal describes withdrawal.
type Withdrawal struct {
	ID                value.ID     `json:"id" format:"uuid" maxLength:"36"`
	AccountID         value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID         value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName       *string      `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	PaidFromAccountID value.ID     `json:"paidFromAccountId" format:"uuid" maxLength:"36"`
	Status            string       `json:"status" enum:"pending_approval,approved,declined,expired,cancelled"`
	Approval          *Approval    `json:"approval,omitempty" nullable:"false"`
	PostingDate       *value.Date  `json:"postingDate,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Note              *string      `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	CancelReason      *string      `json:"cancelReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedBy       value.ID     `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt       time.Time    `json:"requestedAt" format:"date-time" maxLength:"40"`
	ExpiresAt         time.Time    `json:"expiresAt" format:"date-time" maxLength:"40"`
	Version           int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
	RequestedByName   *string      `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff member who recorded the request." nullable:"false"`
	RequestedByYou    *bool        `json:"requestedByYou,omitempty" doc:"The caller recorded it, so they cannot run its desk step. Absent when that could not be checked." nullable:"false"`
	ReceiptNumber     *string      `json:"receiptNumber,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Present once a desk decision was numbered." nullable:"false"`
}

// SchemaDescription describes Withdrawal in the OpenAPI document.
func (Withdrawal) SchemaDescription() string { return "Withdrawal." }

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
	RequestedByName   *string      `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff member who recorded the payment." nullable:"false"`
	RequestedByYou    *bool        `json:"requestedByYou,omitempty" doc:"The caller recorded it, so they cannot decide it. Absent when that could not be checked." nullable:"false"`
}

// SchemaDescription describes PurposePayment in the OpenAPI document.
func (PurposePayment) SchemaDescription() string { return "Purpose payment." }

// DeductionPurposePage describes deduction purpose page.
type DeductionPurposePage struct {
	Items      []DeductionPurpose `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string            `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DeductionPurposePage in the OpenAPI document.
func (DeductionPurposePage) SchemaDescription() string {
	return "One page of deduction purpose records."
}

// DeductionPage describes deduction page.
type DeductionPage struct {
	Items      []Deduction `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DeductionPage in the OpenAPI document.
func (DeductionPage) SchemaDescription() string { return "One page of deduction records." }

// WithdrawalPage describes withdrawal page.
type WithdrawalPage struct {
	Items      []Withdrawal `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes WithdrawalPage in the OpenAPI document.
func (WithdrawalPage) SchemaDescription() string { return "One page of withdrawal records." }

// PurposePaymentPage describes purpose payment page.
type PurposePaymentPage struct {
	Items      []PurposePayment `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes PurposePaymentPage in the OpenAPI document.
func (PurposePaymentPage) SchemaDescription() string { return "One page of purpose payment records." }
