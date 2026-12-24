package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

const (
	// DepositCreated is published after a collective deposit commits.
	DepositCreated = "finance.deposit_created"
	// SavingsAccountOpened is published when a student savings account is opened.
	SavingsAccountOpened = "finance.savings_account_opened"
	// SavingsAccountStatusChanged is published when a savings account is frozen, unfrozen, or closed.
	SavingsAccountStatusChanged = "finance.savings_account_status_changed"
)

// DepositCreatedV1 is version 1 of DepositCreated's payload. A breaking change
// adds a V2 and publishes both until every consumer has moved.
type DepositCreatedV1 struct {
	UnitID       *value.ID          `json:"unit_id,omitempty"`
	Channel      *string            `json:"channel,omitempty"`
	PostedOn     *value.Date        `json:"posted_on,omitempty"`
	RecordedBy   *value.ID          `json:"recorded_by,omitempty"`
	ClassGroupID *value.ID          `json:"class_group_id,omitempty"`
	Lines        []DepositEventLine `json:"lines,omitempty"`

	SchemaVersion int          `json:"schema_version"`
	BatchID       value.ID     `json:"batch_id"`
	Total         value.Rupiah `json:"total"`
	Count         int          `json:"count"`
}

// SavingsAccountOpenedV1 is version 1 of SavingsAccountOpened's payload.
type SavingsAccountOpenedV1 struct {
	SchemaVersion int        `json:"schema_version"`
	AccountID     value.ID   `json:"account_id"`
	StudentID     value.ID   `json:"student_id"`
	UnitID        value.ID   `json:"unit_id"`
	OpenedOn      value.Date `json:"opened_on"`
}

// SavingsAccountStatusChangedV1 is version 1 of SavingsAccountStatusChanged's payload.
type SavingsAccountStatusChangedV1 struct {
	SchemaVersion int      `json:"schema_version"`
	AccountID     value.ID `json:"account_id"`
	UnitID        value.ID `json:"unit_id"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	ChangedBy     value.ID `json:"changed_by"`
}

const (
	// DepositCredited signals deposit credited.
	DepositCredited = "finance.deposit_credited"
	// DepositCorrectionRequested signals deposit correction requested.
	DepositCorrectionRequested = "finance.deposit_correction_requested"
	// DepositCorrectionDecided signals deposit correction decided.
	DepositCorrectionDecided = "finance.deposit_correction_decided"
	// RegionalCheckRecorded signals regional check recorded.
	RegionalCheckRecorded = "finance.regional_check_recorded"
)

// DepositCreditedV1 describes deposit credited.
type DepositCreditedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	AccountID     value.ID     `json:"account_id"`
	JournalID     value.ID     `json:"journal_id"`
	HandoverID    value.ID     `json:"handover_id"`
	Amount        value.Rupiah `json:"amount"`
	BalanceAfter  value.Rupiah `json:"balance_after"`
	LineIDs       []value.ID   `json:"line_ids"`
}

// DepositCorrectionRequestedV1 describes deposit correction requested.
type DepositCorrectionRequestedV1 struct {
	SchemaVersion   int32         `json:"schema_version"`
	CorrectionID    value.ID      `json:"correction_id"`
	UnitID          value.ID      `json:"unit_id"`
	DepositLineID   value.ID      `json:"deposit_line_id"`
	AccountID       value.ID      `json:"account_id"`
	OriginalAmount  *value.Rupiah `json:"original_amount,omitempty"`
	CorrectedAmount *value.Rupiah `json:"corrected_amount,omitempty"`
	RequestedBy     value.ID      `json:"requested_by"`
}

// DepositCorrectionDecidedV1 describes deposit correction decided.
type DepositCorrectionDecidedV1 struct {
	RequestedBy         value.ID  `json:"requested_by"`
	SchemaVersion       int32     `json:"schema_version"`
	CorrectionID        value.ID  `json:"correction_id"`
	UnitID              value.ID  `json:"unit_id"`
	Status              string    `json:"status"`
	DecidedBy           value.ID  `json:"decided_by"`
	ReversalJournalID   *value.ID `json:"reversal_journal_id,omitempty"`
	AdjustmentJournalID *value.ID `json:"adjustment_journal_id,omitempty"`
	ReceiptID           *value.ID `json:"receipt_id,omitempty"`
}

// RegionalCheckRecordedV1 describes regional check recorded.
type RegionalCheckRecordedV1 struct {
	SchemaVersion int32      `json:"schema_version"`
	CheckID       value.ID   `json:"check_id"`
	UnitID        value.ID   `json:"unit_id"`
	Outcome       string     `json:"outcome"`
	CheckedOn     value.Date `json:"checked_on"`
}

// DepositEventLine describes deposit event line.
type DepositEventLine struct {
	LineID    value.ID     `json:"line_id"`
	AccountID value.ID     `json:"account_id"`
	StudentID value.ID     `json:"student_id"`
	Amount    value.Rupiah `json:"amount"`
	ReceiptID value.ID     `json:"receipt_id"`
}

const (
	// HandoverSubmitted signals handover submitted.
	HandoverSubmitted = "finance.handover_submitted"
	// HandoverClosed signals handover closed.
	HandoverClosed = "finance.handover_closed"
	// HandoverDisputed signals handover disputed.
	HandoverDisputed = "finance.handover_disputed"
	// DepositCorrected signals deposit corrected.
	DepositCorrected = "finance.deposit_corrected"
	// ShortageRecorded signals shortage recorded.
	ShortageRecorded = "finance.shortage_recorded"
	// DayClosed signals day closed.
	DayClosed = "finance.day_closed"
)

// HandoverSubmittedV1 describes handover submitted.
type HandoverSubmittedV1 struct {
	SchemaVersion    int32      `json:"schema_version"`
	UnitID           value.ID   `json:"unit_id"`
	HandoverID       value.ID   `json:"handover_id"`
	CustodyAccountID value.ID   `json:"custody_account_id"`
	HolderStaffID    value.ID   `json:"holder_staff_id"`
	BusinessDate     value.Date `json:"business_date"`
}

// HandoverClosedV1 describes handover closed.
type HandoverClosedV1 struct {
	SchemaVersion  int32        `json:"schema_version"`
	UnitID         value.ID     `json:"unit_id"`
	HandoverID     value.ID     `json:"handover_id"`
	HolderStaffID  value.ID     `json:"holder_staff_id"`
	Status         string       `json:"status"`
	ExpectedAmount value.Rupiah `json:"expected_amount"`
	CountedAmount  value.Rupiah `json:"counted_amount"`
}

// HandoverDisputedV1 describes handover disputed. Amounts are omitted so
// downstream consumers, logs, and inboxes cannot leak blind-recount targets.
type HandoverDisputedV1 struct {
	SchemaVersion int32    `json:"schema_version"`
	UnitID        value.ID `json:"unit_id"`
	HandoverID    value.ID `json:"handover_id"`
	HolderStaffID value.ID `json:"holder_staff_id"`
	CountedBy     value.ID `json:"counted_by"`
}

// DepositCorrectedV1 describes deposit corrected.
type DepositCorrectedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	CorrectionID  value.ID     `json:"correction_id"`
	DepositLineID value.ID     `json:"deposit_line_id"`
	AccountID     value.ID     `json:"account_id"`
	StudentID     value.ID     `json:"student_id"`
	OldAmount     value.Rupiah `json:"old_amount"`
	NewAmount     value.Rupiah `json:"new_amount"`
	BalanceAfter  value.Rupiah `json:"balance_after"`
	CorrectedBy   value.ID     `json:"corrected_by"`
	BusinessDate  value.Date   `json:"business_date"`
}

// ShortageRecordedV1 describes shortage recorded.
type ShortageRecordedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	DifferenceID  value.ID     `json:"difference_id"`
	Source        string       `json:"source"`
	SourceID      value.ID     `json:"source_id"`
	HolderStaffID value.ID     `json:"holder_staff_id"`
	Amount        value.Rupiah `json:"amount"`
}

// DayClosedV1 describes day closed.
type DayClosedV1 struct {
	SchemaVersion    int32        `json:"schema_version"`
	UnitID           value.ID     `json:"unit_id"`
	DayCloseID       value.ID     `json:"day_close_id"`
	BusinessDate     value.Date   `json:"business_date"`
	ExpectedAmount   value.Rupiah `json:"expected_amount"`
	CountedAmount    value.Rupiah `json:"counted_amount"`
	DifferenceAmount value.Rupiah `json:"difference_amount"`
	ReportNumber     string       `json:"report_number"`
	LockedBy         value.ID     `json:"locked_by"`
}

const (
	// PurposeProposed signals purpose proposed.
	PurposeProposed = "finance.purpose_proposed"
	// DeductionRequested signals deduction requested.
	DeductionRequested = "finance.deduction_requested"
	// DeductionApproved signals deduction approved.
	DeductionApproved = "finance.deduction_approved"
	// DeductionDeclined signals deduction declined.
	DeductionDeclined = "finance.deduction_declined"
	// DeductionExpired signals deduction expired.
	DeductionExpired = "finance.deduction_expired"
	// WithdrawalRequested signals withdrawal requested.
	WithdrawalRequested = "finance.withdrawal_requested"
	// WithdrawalPaid signals withdrawal paid.
	WithdrawalPaid = "finance.withdrawal_paid"
	// PayoutRequested signals a planned payout day that waits for the principal.
	PayoutRequested = "finance.payout_requested"
	// SavingsPaidOut signals a whole balance handed back to a guardian.
	SavingsPaidOut = "finance.savings_paid_out"
	// PurposePaymentPaid signals purpose payment paid.
	PurposePaymentPaid = "finance.purpose_payment_paid"
)

// PurposeProposedV1 describes purpose proposed.
type PurposeProposedV1 struct {
	SchemaVersion int32    `json:"schema_version"`
	UnitID        value.ID `json:"unit_id"`
	PurposeID     value.ID `json:"purpose_id"`
	RequestedBy   value.ID `json:"requested_by"`
	PendingAction string   `json:"pending_action"`
}

// PayoutRequestedV1 is version 1 of PayoutRequested's payload.
type PayoutRequestedV1 struct {
	SchemaVersion int32      `json:"schema_version"`
	UnitID        value.ID   `json:"unit_id"`
	BatchID       value.ID   `json:"batch_id"`
	RequestedBy   value.ID   `json:"requested_by"`
	PayOn         value.Date `json:"pay_on"`
}

// SavingsPaidOutV1 is version 1 of SavingsPaidOut's payload.
type SavingsPaidOutV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	PayoutID      value.ID     `json:"payout_id"`
	AccountID     value.ID     `json:"account_id"`
	StudentID     value.ID     `json:"student_id"`
	Amount        value.Rupiah `json:"amount"`
	PostingDate   value.Date   `json:"posting_date"`
	Closed        bool         `json:"closed"`
}

// WithdrawalRequestedV1 describes withdrawal requested.
type WithdrawalRequestedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	RequestID     value.ID     `json:"request_id"`
	RequestedBy   value.ID     `json:"requested_by"`
	AccountID     value.ID     `json:"account_id"`
	Amount        value.Rupiah `json:"amount"`
}

// DeductionRequestedV1 describes deduction requested.
type DeductionRequestedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	RequestedBy   value.ID     `json:"requested_by"`
	BatchID       value.ID     `json:"batch_id"`
	PurposeID     value.ID     `json:"purpose_id"`
	Amount        value.Rupiah `json:"amount"`
	Count         int32        `json:"count"`
	DeductionIDs  []value.ID   `json:"deduction_ids"`
	StudentIDs    []value.ID   `json:"student_ids"`
}

// DebitDecidedV1 describes debit decided.
type DebitDecidedV1 struct {
	SchemaVersion int32        `json:"schema_version"`
	UnitID        value.ID     `json:"unit_id"`
	RequestedBy   value.ID     `json:"requested_by"`
	RequestID     value.ID     `json:"request_id"`
	Kind          string       `json:"kind"`
	AccountID     value.ID     `json:"account_id"`
	StudentID     value.ID     `json:"student_id"`
	PurposeID     *value.ID    `json:"purpose_id,omitempty"`
	Amount        value.Rupiah `json:"amount"`
	Status        string       `json:"status"`
	Channel       *string      `json:"channel,omitempty"`
	GuardianID    *value.ID    `json:"guardian_id,omitempty"`
	PostingDate   *value.Date  `json:"posting_date,omitempty"`
}

// PurposePaymentPaidV1 describes purpose payment paid.
type PurposePaymentPaidV1 struct {
	SchemaVersion     int32        `json:"schema_version"`
	UnitID            value.ID     `json:"unit_id"`
	RequestedBy       value.ID     `json:"requested_by"`
	PaymentID         value.ID     `json:"payment_id"`
	PurposeID         value.ID     `json:"purpose_id"`
	Amount            value.Rupiah `json:"amount"`
	PaidFromAccountID value.ID     `json:"paid_from_account_id"`
	PostingDate       value.Date   `json:"posting_date"`
	ApprovedBy        value.ID     `json:"approved_by"`
}

const (
	// WeeklyReportReady signals weekly report ready.
	WeeklyReportReady = "finance.weekly_report_ready"
)

// WeeklyReportReadyV1 describes weekly report ready.
type WeeklyReportReadyV1 struct {
	SchemaVersion    int32      `json:"schema_version"`
	UnitID           value.ID   `json:"unit_id"`
	WeeklyReportID   value.ID   `json:"weekly_report_id"`
	WeekStart        value.Date `json:"week_start"`
	StaffWithSignals int32      `json:"staff_with_signals"`
}

// FeesOverdue tells one treasurer that bills passed their due date (spec 0019).
const FeesOverdue = "finance.fees_overdue"

// FeesOverdueV1 carries a count, never a pupil or an amount.
type FeesOverdueV1 struct {
	UnitID        value.ID   `json:"unit_id"`
	HolderStaffID value.ID   `json:"holder_staff_id"`
	SchoolDay     value.Date `json:"school_day"`
	InvoiceCount  int32      `json:"invoice_count"`
}
