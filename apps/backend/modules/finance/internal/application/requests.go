package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type DeductionPurpose struct {
	ID             value.ID
	Name           string
	MaxAmount      *value.Rupiah
	Status         string
	PendingAction  *string
	PayableBalance *value.Rupiah
	ProposedBy     value.ID
	ProposedAt     time.Time
	DecidedBy      *value.ID
	DecidedAt      *time.Time
	DecisionReason *string
	Version        int32
	// UseCount is the number of approved deductions.
	UseCount int32
}
type Approval struct {
	Channel     string
	Decision    *string
	GuardianID  value.ID
	DeskStaffID *value.ID
	DecidedAt   time.Time
}
type Deduction struct {
	PaidFromAccountID value.ID
	Note              *string
	ReceiptNumber     string
	ID                value.ID
	BatchID           value.ID
	AccountID         value.ID
	StudentID         value.ID
	PurposeID         value.ID
	PurposeName       *string
	Amount            value.Rupiah
	Status            string
	Approval          *Approval
	PostingDate       *value.Date
	CancelReason      *string
	RequestedBy       value.ID
	RequestedAt       time.Time
	ExpiresAt         time.Time
	Version           int32
}
type SkippedStudent struct {
	StudentID value.ID
	Reason    string
}
type DeductionBatch struct {
	ID           value.ID
	PurposeID    value.ID
	ClassGroupID *value.ID
	Amount       value.Rupiah
	Count        int32
	Total        value.Rupiah
	Deductions   []Deduction
	Skipped      []SkippedStudent
}
type DepositCorrection struct {
	ID                value.ID
	DepositLineID     value.ID
	AccountID         value.ID
	OriginalAmount    value.Rupiah
	CorrectedAmount   *value.Rupiah
	Reason            string
	Status            string
	RequestedBy       value.ID
	RequestedAt       time.Time
	DecidedBy         *value.ID
	DecidedAt         *time.Time
	DecisionReason    *string
	ReversalJournalID *value.ID
	ReplacementLineID *value.ID
	ReceiptID         *value.ID
	Version           int32
	// As printed on the original receipt.
	StudentName, ClassName, OriginalReceiptNumber *string
}

var (
	ErrAccountInactive   = errors.New("account-not-active")
	ErrPurposePending    = errors.New("purpose-change-pending")
	ErrPurposeState      = errors.New("purpose-state-invalid")
	ErrNoChange          = errors.New("no-pending-change")
	ErrStudentBalance    = errors.New("insufficient-balance")
	ErrSafeBalance       = errors.New("insufficient-cash")
	ErrReversed          = errors.New("already-reversed")
	ErrUnitLimit         = errors.New("amount-above-deduction-limit")
	ErrPurposeTaken      = errors.New("purpose-name-taken")
	ErrMaker             = errors.New("same-person-refused")
	ErrPurposeLimit      = errors.New("amount-exceeds-limit")
	ErrInactivePurpose   = errors.New("purpose-not-active")
	ErrNoAccounts        = errors.New("no-eligible-accounts")
	ErrRequestClosed     = errors.New("request-not-pending")
	ErrRequestExpired    = errors.New("request-expired")
	ErrLineBusy          = errors.New("handover-in-progress")
	ErrInvalidCorrection = errors.New("invalid-correction")
	ErrDepositLimit      = errors.New("amount-above-deposit-limit")
	ErrCorrectionExists  = errors.New("correction-pending")
)

type PurposeCommand struct {
	ID                        value.ID
	Key, Action, Name, Reason string
	Version                   int32
	MaxAmount                 *value.Rupiah
}
type BatchCommand struct {
	Key          string
	PurposeID    value.ID
	AccountIDs   []value.ID
	ClassGroupID *value.ID
	Amount       value.Rupiah
	Note         *string
}
type Decision struct {
	Kind    string
	ID      value.ID
	Version int32
	Reason  string
}
type CorrectionCommand struct {
	Decision
	Key, Action string
	Line        value.ID
	Amount      *value.Rupiah
	Scope       access.Filter
}
type RequestQuery struct {
	Kind                                   string
	Scope                                  access.Filter
	ID, Counter                            value.ID
	Status                                 []string
	Account, Batch, Purpose, Class, Cursor string
	Limit                                  int32
}
type RequestStore interface {
	Withdraw(context.Context, domain.CashActor, WithdrawCommand) (Deduction, bool, error)
	DecideDebit(context.Context, domain.CashActor, DeskCommand, string) (Deduction, bool, error)
	Payment(context.Context, domain.CashActor, PaymentCommand) (PurposePayment, bool, error)
	Payments(context.Context, RequestQuery) ([]PurposePayment, error)
	ChangePurpose(context.Context, domain.CashActor, PurposeCommand) (DeductionPurpose, error)
	Purposes(context.Context, RequestQuery) ([]DeductionPurpose, error)
	CreateBatch(context.Context, domain.CashActor, BatchCommand) (DeductionBatch, error)
	Deductions(context.Context, RequestQuery) ([]Deduction, error)
	CancelDebit(context.Context, domain.CashActor, Decision) (Deduction, error)
	ChangeCorrection(context.Context, domain.CashActor, CorrectionCommand) (DepositCorrection, error)
	Corrections(context.Context, RequestQuery) ([]DepositCorrection, error)
}
type Requests struct {
	Store RequestStore
	Roles access.Service
	Clock value.Clock
}

func (s Requests) Scope(ctx context.Context, permission string) (access.Filter, error) {
	if s.Roles == nil || s.Clock == nil || s.Store == nil {
		return access.Filter{}, domain.ErrUnavailable
	}
	return readScope(ctx, s.Roles, s.Clock, permission)
}

// readScope is what the caller may read with permission; reading nothing is forbidden.
func readScope(ctx context.Context, roles access.Service, clock value.Clock, permission string) (access.Filter, error) {
	f, err := roles.Filter(ctx, "finance."+permission, value.Today(clock))
	if errors.Is(err, access.ErrForbidden) {
		return f, domain.ErrForbidden
	}
	if err != nil {
		return f, err
	}
	if !f.All && len(f.ClassGroups) == 0 {
		return f, domain.ErrForbidden
	}
	return f, nil
}

// Counter returns the caller's staff ID when they may count handovers.
func (s Requests) Counter(ctx context.Context) (value.ID, error) {
	return CounterStaff(ctx, s.Roles, s.Roles)
}

var (
	ErrGuardian        = errors.New("guardian-not-linked")
	ErrWithdrawalLimit = errors.New("amount-above-withdrawal-limit")
	ErrWithdrawalOff   = errors.New("withdrawals-not-allowed")
	ErrSource          = errors.New("custody-account-not-yours")
	ErrPayable         = errors.New("exceeds-payable")
)

type WithdrawCommand struct {
	Key                          string
	AccountID, PaidFromAccountID value.ID
	Amount                       value.Rupiah
	Note                         *string
}

// DeskCommand is the replay identity. Credentials are never part of it.
type DeskCommand struct {
	ID, GuardianID    value.ID
	Version           int32
	Kind, Action, Key string
}
type PaymentCommand struct {
	Decision
	Key, Action                  string
	PurposeID, PaidFromAccountID value.ID
	Amount                       value.Rupiah
	Recipient, Reference         string
}
type PurposePayment struct {
	ID                value.ID
	PurposeID         value.ID
	Amount            value.Rupiah
	PaidFromAccountID value.ID
	Recipient         string
	Reference         string
	Status            string
	PostingDate       *value.Date
	DecisionReason    *string
	RequestedBy       value.ID
	RequestedAt       time.Time
	DecidedBy         *value.ID
	DecidedAt         *time.Time
	Version           int32
}
