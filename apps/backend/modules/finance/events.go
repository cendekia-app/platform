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
