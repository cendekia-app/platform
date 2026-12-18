package notify

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Template is a notice template key (spec 0015, Templates).
type Template string

// The templates of this release.
const (
	Invitation          Template = "invitation"
	SignInReset         Template = "sign_in_reset"
	VerificationPending Template = "verification_pending"
	ApprovalRequested   Template = "approval_requested"
	FinanceStatus       Template = "finance_status"
	WeeklyReportReady   Template = "weekly_report_ready"
	WorkStatus          Template = "work_status"
	IncidentNotice      Template = "incident_notice"
)

var (
	// ErrUnknownTemplate means Message.Template is not a declared template.
	ErrUnknownTemplate = errors.New("notify: unknown template")
	// ErrInvalidMessage means the recipients, parameters or source key break the template's rules (FR-040).
	ErrInvalidMessage = errors.New("notify: invalid message")
)

// Recipient is one addressee. Exactly one of StaffID and Address is set.
type Recipient struct {
	// StaffID is the staff record (people.StaffID once 0007 lands): an inbox item plus email to the record's address.
	StaffID value.ID
	// Address is set only for invitation, sign_in_reset and incident_notice.
	Address string
}

// Message is one notice to enqueue.
type Message struct {
	Template Template
	// To holds 1 to 50 recipients.
	To []Recipient
	// Params holds only the template's declared parameters (FR-040).
	Params map[string]string
	// SecretParams are erased after delivery (FR-041).
	SecretParams map[string]string
	// SourceKey dedupes per unit, template and recipient; at most 120 characters.
	SourceKey string
}

// Service enqueues notices inside the caller's transaction, so a notice exists only if the change that caused it
// commits.
type Service interface {
	Enqueue(ctx context.Context, tx pgx.Tx, m Message) error
}
