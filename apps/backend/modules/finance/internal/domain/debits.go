package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type DebitRequest struct {
	ID, AccountID, StudentID, RequestedBy        value.ID
	Kind, Status                                 string
	BatchID, PurposeID, PaidFromAccountID        *value.ID
	Note, PurposeName, CancelReason, StudentName *string
	Amount                                       value.Rupiah
	RequestedAt, ExpiresAt                       time.Time
	Version                                      int32
	PostingDate                                  *value.Date
	Approval                                     *Approval
}

func (d DebitRequest) Pending(v int32, now time.Time) error {
	if d.Version != v {
		return ErrStaleVersion
	}
	if d.Status != "pending_approval" {
		return Refusal("request-not-pending")
	}
	if !now.Before(d.ExpiresAt) {
		return Refusal("request-expired")
	}
	return nil
}

type DebitFilter struct {
	Kind                                   string
	ID                                     value.ID
	Status                                 []string
	Account, Batch, Purpose, Class, Cursor string
	Students                               []value.ID
	Limit                                  int32
}

type CancelDebit struct {
	ID           value.ID
	Kind, Reason string
	Version      int32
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
	ID           value.ID     `json:"id" format:"uuid" maxLength:"36"`
	BatchID      value.ID     `json:"batchId" format:"uuid" maxLength:"36"`
	AccountID    value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID    value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName  *string      `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"From the people contract" nullable:"false"`
	PurposeID    value.ID     `json:"purposeId" format:"uuid" maxLength:"36"`
	PurposeName  *string      `json:"purposeName,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Amount       value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	Status       string       `json:"status" enum:"pending_approval,approved,declined,expired,cancelled"`
	Approval     *Approval    `json:"approval,omitempty" nullable:"false"`
	PostingDate  *value.Date  `json:"postingDate,omitempty" format:"date" maxLength:"10" doc:"Present when approved." nullable:"false"`
	CancelReason *string      `json:"cancelReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedBy  value.ID     `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt  time.Time    `json:"requestedAt" format:"date-time" maxLength:"40"`
	ExpiresAt    time.Time    `json:"expiresAt" format:"date-time" maxLength:"40"`
	Version      int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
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

func (d DebitRequest) Deduction() Deduction {
	return Deduction{ID: d.ID, AccountID: d.AccountID, StudentID: d.StudentID, StudentName: d.StudentName, PurposeID: *d.PurposeID, BatchID: *d.BatchID, PurposeName: d.PurposeName, Amount: d.Amount, Status: d.Status, Approval: d.Approval, PostingDate: d.PostingDate, CancelReason: d.CancelReason, RequestedBy: d.RequestedBy, RequestedAt: d.RequestedAt, ExpiresAt: d.ExpiresAt, Version: d.Version}
}

// DeskDecision deliberately excludes credentials from payloads and replay keys.
type DeskDecision struct {
	ID, Guardian value.ID
	Kind, Key    string
	Version      int32
	Approve      bool
}

type DebitTask struct {
	Kind   string
	ID     value.ID
	Since  time.Time
	Amount *value.Rupiah
}
