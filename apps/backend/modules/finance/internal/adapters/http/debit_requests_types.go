package http

import (
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"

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

type CreateWithdrawalRequest = domain.CreateWithdrawalRequest

type Withdrawal = domain.Withdrawal

type CreatePurposePaymentRequest = domain.CreatePurposePaymentRequest

type PurposePayment = domain.PurposePayment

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

type PurposePaymentPage = domain.PurposePaymentPage

type Approval = domain.Approval
type Deduction = domain.Deduction
type SkippedStudent = domain.SkippedStudent
type DeductionBatch = domain.DeductionBatch
type DeductionPurposePage = domain.DeductionPurposePage
