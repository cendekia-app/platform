package http

import (
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type DeductionPurpose = domain.DeductionPurpose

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

type CreateDeductionsRequest domain.CreateDeductionsRequest

func (CreateDeductionsRequest) SchemaDescription() string {
	return domain.CreateDeductionsRequest{}.SchemaDescription()
}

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
}

// SchemaDescription describes PurposePayment in the OpenAPI document.
func (PurposePayment) SchemaDescription() string { return "Purpose payment." }

type DeductionPurposePage = domain.DeductionPurposePage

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

type Approval = domain.Approval

type Deduction = domain.Deduction

type SkippedStudent = domain.SkippedStudent

type DeductionBatch = domain.DeductionBatch
