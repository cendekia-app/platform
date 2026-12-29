package notify

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"

	"github.com/jackc/pgx/v5"
)

// Template is a notice template key (spec 0015, Templates).
type Template = application.Template

// The templates of this release.
const (
	Invitation          = application.Invitation
	SignInReset         = application.SignInReset
	SignInMoved         = application.SignInMoved
	VerificationPending = application.VerificationPending
	ApprovalRequested   = application.ApprovalRequested
	FinanceStatus       = application.FinanceStatus
	WeeklyReportReady   = application.WeeklyReportReady
	WorkStatus          = application.WorkStatus
	IncidentNotice      = application.IncidentNotice
)

var (
	// ErrUnknownTemplate means Message.Template is not a declared template.
	ErrUnknownTemplate = application.ErrUnknownTemplate
	// ErrInvalidMessage means the recipients, parameters or source key break the template's rules (FR-040).
	ErrInvalidMessage = application.ErrInvalidMessage
)

// Recipient is one addressee. Exactly one of StaffID and Address is set.
type Recipient = application.Recipient

// Message is one notice to enqueue.
type Message = application.Message

// Service enqueues notices inside the caller's transaction, so a notice exists only if the change that caused it
// commits.
type Service interface {
	Enqueue(ctx context.Context, tx pgx.Tx, m Message) error
}

// SuppressionEraser handles approved erasure requests within the current unit.
type SuppressionEraser interface {
	EraseSuppression(ctx context.Context, address string) error
}
