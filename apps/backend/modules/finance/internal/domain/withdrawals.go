package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (d DebitRequest) Withdrawal() Withdrawal {
	return Withdrawal{ID: d.ID, AccountID: d.AccountID, StudentID: d.StudentID, StudentName: d.StudentName, PaidFromAccountID: *d.PaidFromAccountID, Note: d.Note, Amount: d.Amount, Status: d.Status, Approval: d.Approval, PostingDate: d.PostingDate, CancelReason: d.CancelReason, RequestedBy: d.RequestedBy, RequestedAt: d.RequestedAt, ExpiresAt: d.ExpiresAt, Version: d.Version}
}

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
