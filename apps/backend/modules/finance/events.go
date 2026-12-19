package finance

import "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"

// Events finance publishes through its outbox. Payloads are versioned: a
// consumer decodes the version it knows and ignores fields it does not.
const (
	// DepositCreated is published after a collective deposit commits.
	DepositCreated = domain.DepositCreated
	// SavingsAccountOpened is published when a student savings account is opened.
	SavingsAccountOpened = domain.SavingsAccountOpened
	// SavingsAccountStatusChanged is published when a savings account is frozen, unfrozen, or closed.
	SavingsAccountStatusChanged = domain.SavingsAccountStatusChanged
)

// DepositCreatedV1 is version 1 of DepositCreated's payload.
type DepositCreatedV1 = domain.DepositCreatedV1

// SavingsAccountOpenedV1 is version 1 of SavingsAccountOpened's payload.
type SavingsAccountOpenedV1 = domain.SavingsAccountOpenedV1

// SavingsAccountStatusChangedV1 is version 1 of SavingsAccountStatusChanged's payload.
type SavingsAccountStatusChangedV1 = domain.SavingsAccountStatusChangedV1

// DepositCreditedV1 is the public deposit credited payload.
type DepositCreditedV1 = domain.DepositCreditedV1

// DepositCorrectionRequestedV1 is the public deposit correction requested payload.
type DepositCorrectionRequestedV1 = domain.DepositCorrectionRequestedV1

// DepositCorrectionDecidedV1 is the public deposit correction decided payload.
type DepositCorrectionDecidedV1 = domain.DepositCorrectionDecidedV1

// RegionalCheckRecordedV1 is the public regional check recorded payload.
type RegionalCheckRecordedV1 = domain.RegionalCheckRecordedV1

// DepositEventLine is the public deposit event line payload.
type DepositEventLine = domain.DepositEventLine

// DepositCredited signals deposit credited.
const DepositCredited = domain.DepositCredited

// DepositCorrectionRequested signals deposit correction requested.
const DepositCorrectionRequested = domain.DepositCorrectionRequested

// DepositCorrectionDecided signals deposit correction decided.
const DepositCorrectionDecided = domain.DepositCorrectionDecided

// RegionalCheckRecorded signals regional check recorded.
const RegionalCheckRecorded = domain.RegionalCheckRecorded

// HandoverSubmittedV1 is the public handover submitted payload.
type HandoverSubmittedV1 = domain.HandoverSubmittedV1

// HandoverClosedV1 is the public handover closed payload.
type HandoverClosedV1 = domain.HandoverClosedV1

// HandoverDisputedV1 is the public handover disputed payload.
type HandoverDisputedV1 = domain.HandoverDisputedV1

// DepositCorrectedV1 is the public deposit corrected payload.
type DepositCorrectedV1 = domain.DepositCorrectedV1

// ShortageRecordedV1 is the public shortage recorded payload.
type ShortageRecordedV1 = domain.ShortageRecordedV1

// DayClosedV1 is the public day closed payload.
type DayClosedV1 = domain.DayClosedV1

// HandoverSubmitted signals handover submitted.
const HandoverSubmitted = domain.HandoverSubmitted

// HandoverClosed signals handover closed.
const HandoverClosed = domain.HandoverClosed

// HandoverDisputed signals handover disputed.
const HandoverDisputed = domain.HandoverDisputed

// DepositCorrected signals deposit corrected.
const DepositCorrected = domain.DepositCorrected

// ShortageRecorded signals shortage recorded.
const ShortageRecorded = domain.ShortageRecorded

// DayClosed signals day closed.
const DayClosed = domain.DayClosed

// PurposeProposedV1 is the public purpose proposed payload.
type PurposeProposedV1 = domain.PurposeProposedV1

// WithdrawalRequestedV1 is the public withdrawal requested payload.
type WithdrawalRequestedV1 = domain.WithdrawalRequestedV1

// DeductionRequestedV1 is the public deduction requested payload.
type DeductionRequestedV1 = domain.DeductionRequestedV1

// DebitDecidedV1 is the public debit decided payload.
type DebitDecidedV1 = domain.DebitDecidedV1

// PurposePaymentPaidV1 is the public purpose payment paid payload.
type PurposePaymentPaidV1 = domain.PurposePaymentPaidV1

// PurposeProposed signals purpose proposed.
const PurposeProposed = domain.PurposeProposed

// DeductionRequested signals deduction requested.
const DeductionRequested = domain.DeductionRequested

// DeductionApproved signals deduction approved.
const DeductionApproved = domain.DeductionApproved

// DeductionDeclined signals deduction declined.
const DeductionDeclined = domain.DeductionDeclined

// DeductionExpired signals deduction expired.
const DeductionExpired = domain.DeductionExpired

// WithdrawalRequested signals withdrawal requested.
const WithdrawalRequested = domain.WithdrawalRequested

// WithdrawalPaid signals withdrawal paid.
const WithdrawalPaid = domain.WithdrawalPaid

// PurposePaymentPaid signals purpose payment paid.
const PurposePaymentPaid = domain.PurposePaymentPaid

// WeeklyReportReadyV1 is the public weekly report ready payload.
type WeeklyReportReadyV1 = domain.WeeklyReportReadyV1

// WeeklyReportReady signals weekly report ready.
const WeeklyReportReady = domain.WeeklyReportReady
