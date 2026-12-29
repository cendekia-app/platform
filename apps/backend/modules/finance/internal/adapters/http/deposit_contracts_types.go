package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// DepositSuggestion describes deposit suggestion.
type DepositSuggestion struct {
	AccountID            value.ID      `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID            value.ID      `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName          string        `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	AccountStatus        string        `json:"accountStatus" enum:"active,frozen,closed"`
	SuggestedAmount      *value.Rupiah `json:"suggestedAmount,omitempty" format:"int64" minimum:"1" maximum:"100000000" nullable:"false"`
	Basis                string        `json:"basis" enum:"student_weekday_median,class_median,none"`
	DepositedTodayAmount value.Rupiah  `json:"depositedTodayAmount" format:"int64" minimum:"0" maximum:"6000000000" doc:"Already deposited on the open day."`
}

// SchemaDescription describes DepositSuggestion in the OpenAPI document.
func (DepositSuggestion) SchemaDescription() string {
	return "Suggested amount and deposits already recorded on the open day."
}

// DepositSuggestionList describes deposit suggestion list.
type DepositSuggestionList struct {
	PostedOn   value.Date          `json:"postedOn" format:"date" maxLength:"10" doc:"The open day a deposit made now will carry."`
	Items      []DepositSuggestion `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes DepositSuggestionList in the OpenAPI document.
func (DepositSuggestionList) SchemaDescription() string { return "Deposit suggestion list." }

// TellerDepositRequest describes teller deposit request.
type TellerDepositRequest struct {
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	CardID    *value.ID    `json:"cardId,omitempty" format:"uuid" maxLength:"36" doc:"Card used to identify the account, when scanned." nullable:"false"`
	Note      *string      `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes TellerDepositRequest in the OpenAPI document.
func (TellerDepositRequest) SchemaDescription() string { return "Teller deposit request." }

// DepositLineRecord describes deposit line record.
type DepositLineRecord struct {
	DepositLineID   value.ID      `json:"depositLineId" format:"uuid" maxLength:"36"`
	AccountID       value.ID      `json:"accountId" format:"uuid" maxLength:"36"`
	Amount          value.Rupiah  `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	JournalID       value.ID      `json:"journalId" format:"uuid" maxLength:"36"`
	ReceiptID       value.ID      `json:"receiptId" format:"uuid" maxLength:"36"`
	ReceiptNumber   string        `json:"receiptNumber" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Status          string        `json:"status" enum:"pending,credited,voided,corrected"`
	CorrectedAmount *value.Rupiah `json:"correctedAmount,omitempty" format:"int64" minimum:"0" maximum:"100000000" nullable:"false" doc:"What a corrected line is worth now, 0 when it was cancelled. Only a corrected line has it; the replacement of a voided line is a deposit of its own."`
	Reversed        *bool         `json:"reversed,omitempty" nullable:"false"`
}

// SchemaDescription describes DepositLineRecord in the OpenAPI document.
func (DepositLineRecord) SchemaDescription() string {
	return "One recorded deposit linked to its journal and numbered receipt."
}

// DepositList describes deposit list.
type DepositList struct {
	Items      []CollectiveDeposit `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes DepositList in the OpenAPI document.
func (DepositList) SchemaDescription() string { return "Deposit list." }

// Receipt describes receipt.
type Receipt struct {
	DepositID             value.ID      `json:"depositId" format:"uuid" maxLength:"36" doc:"Deposit to print through getDepositReceipts."`
	ID                    value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Number                string        `json:"number" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Kind                  string        `json:"kind" enum:"deposit,correction"`
	AccountID             value.ID      `json:"accountId" format:"uuid" maxLength:"36"`
	StudentName           string        `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName             *string       `json:"className,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Amount                value.Rupiah  `json:"amount" format:"int64" minimum:"-100000000" maximum:"100000000" doc:"Deposit amount, or for a correction the net change (corrected minus original)."`
	BalanceAfter          value.Rupiah  `json:"balanceAfter" format:"int64" minimum:"0" maximum:"1000000000000" doc:"The student's balance when the receipt is issued; a pending line does not change it."`
	LineStatus            *string       `json:"lineStatus,omitempty" enum:"pending,credited,voided,corrected" doc:"Deposit receipts only; the line's status at issuance (FR-016)." nullable:"false"`
	CurrentStatus         *string       `json:"currentStatus,omitempty" enum:"pending,credited,voided,corrected" doc:"Deposit receipts only; the line's status now: credited once the treasurer counted the cash." nullable:"false"`
	PendingAmount         *value.Rupiah `json:"pendingAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Deposit receipts only; the account's pending amount at issuance (FR-016, BR-011). Absent while the reader still has to count a handover that holds this account's cash (FR-007)." nullable:"false"`
	IssuedOn              value.Date    `json:"issuedOn" format:"date" maxLength:"10"`
	Channel               string        `json:"channel" enum:"collective,teller"`
	RecordedByName        string        `json:"recordedByName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	CorrectsReceiptNumber *string       `json:"correctsReceiptNumber,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes Receipt in the OpenAPI document.
func (Receipt) SchemaDescription() string {
	return "Slip at issuance. Deposit slips include lineStatus, and pendingAmount unless the reader still has to count cash that holds it."
}

// ReceiptList describes receipt list.
type ReceiptList struct {
	Items      []Receipt `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string   `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes ReceiptList in the OpenAPI document.
func (ReceiptList) SchemaDescription() string { return "Receipt list." }

// CreateDepositCorrectionRequest describes create deposit correction request.
type CreateDepositCorrectionRequest struct {
	DepositLineID   value.ID      `json:"depositLineId" format:"uuid" maxLength:"36"`
	Reason          string        `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	CorrectedAmount *value.Rupiah `json:"correctedAmount,omitempty" format:"int64" minimum:"1" maximum:"100000000" doc:"Absent means the line is removed." nullable:"false"`
}

// SchemaDescription describes CreateDepositCorrectionRequest in the OpenAPI document.
func (CreateDepositCorrectionRequest) SchemaDescription() string {
	return "Create deposit correction request."
}

// DecisionRequest describes decision request.
type DecisionRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes DecisionRequest in the OpenAPI document.
func (DecisionRequest) SchemaDescription() string { return "Reason for rejecting the correction." }

// DepositCorrection describes deposit correction.
type DepositCorrection struct {
	ID                    value.ID      `json:"id" format:"uuid" maxLength:"36"`
	DepositLineID         value.ID      `json:"depositLineId" format:"uuid" maxLength:"36"`
	AccountID             value.ID      `json:"accountId" format:"uuid" maxLength:"36"`
	OriginalAmount        value.Rupiah  `json:"originalAmount" format:"int64" minimum:"1" maximum:"100000000"`
	CorrectedAmount       *value.Rupiah `json:"correctedAmount,omitempty" format:"int64" minimum:"1" maximum:"100000000" nullable:"false"`
	Reason                string        `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Status                string        `json:"status" enum:"pending,approved,rejected,cancelled"`
	RequestedBy           value.ID      `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt           time.Time     `json:"requestedAt" format:"date-time" maxLength:"40"`
	DecidedBy             *value.ID     `json:"decidedBy,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	DecidedAt             *time.Time    `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	DecisionReason        *string       `json:"decisionReason,omitempty" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	ReversalJournalID     *value.ID     `json:"reversalJournalId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ReplacementLineID     *value.ID     `json:"replacementLineId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ReceiptID             *value.ID     `json:"receiptId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Version               int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
	StudentName           *string       `json:"studentName,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"As printed on the original receipt." nullable:"false"`
	ClassName             *string       `json:"className,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"As printed on the original receipt." nullable:"false"`
	OriginalReceiptNumber *string       `json:"originalReceiptNumber,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RequestedByName       *string       `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff member who asked for the correction." nullable:"false"`
	RequestedByYou        *bool         `json:"requestedByYou,omitempty" doc:"The caller asked for it, so they cannot decide it. Absent when that could not be checked." nullable:"false"`
}

// SchemaDescription describes DepositCorrection in the OpenAPI document.
func (DepositCorrection) SchemaDescription() string {
	return "Correction request with its decision and any resulting journal and receipt."
}

// DepositCorrectionList describes deposit correction list.
type DepositCorrectionList struct {
	Items      []DepositCorrection `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes DepositCorrectionList in the OpenAPI document.
func (DepositCorrectionList) SchemaDescription() string { return "Deposit correction list." }

// RecordRegionalCheckRequest describes record regional check request.
type RecordRegionalCheckRequest struct {
	CheckedOn        value.Date `json:"checkedOn" format:"date" maxLength:"10"`
	ReviewBy         value.Date `json:"reviewBy" format:"date" maxLength:"10" doc:"Exclusive end of eligibility."`
	Authority        string     `json:"authority" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Scope            string     `json:"scope" enum:"school_held_voluntary_savings"`
	Region           string     `json:"region" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Kabupaten or kota, for example Kabupaten Cirebon."`
	Outcome          string     `json:"outcome" enum:"no_ban_found,ban_found,unresolved"`
	Sources          string     `json:"sources" minLength:"20" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0e-\\x1f]*$" doc:"Regulations read and offices contacted."`
	EvidenceUploadID *value.ID  `json:"evidenceUploadId,omitempty" format:"uuid" maxLength:"36" doc:"PDF, PNG or JPEG from POST /console/uploads in document, at most 10 MiB." nullable:"false"`
}

// SchemaDescription describes RecordRegionalCheckRequest in the OpenAPI document.
func (RecordRegionalCheckRequest) SchemaDescription() string { return "Record regional check request." }

// RegionalCheck describes regional check.
type RegionalCheck struct {
	ID               value.ID   `json:"id" format:"uuid" maxLength:"36"`
	UnitID           value.ID   `json:"unitId" format:"uuid" maxLength:"36"`
	CheckedOn        value.Date `json:"checkedOn" format:"date" maxLength:"10"`
	ReviewBy         value.Date `json:"reviewBy" format:"date" maxLength:"10" doc:"Exclusive end of eligibility."`
	Authority        string     `json:"authority" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Scope            string     `json:"scope" enum:"school_held_voluntary_savings"`
	Region           string     `json:"region" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Outcome          string     `json:"outcome" enum:"no_ban_found,ban_found,unresolved"`
	Sources          string     `json:"sources" minLength:"20" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0e-\\x1f]*$"`
	EvidenceUploadID *value.ID  `json:"evidenceUploadId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	RecordedBy       value.ID   `json:"recordedBy" format:"uuid" maxLength:"36"`
	RecordedAt       time.Time  `json:"recordedAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes RegionalCheck in the OpenAPI document.
func (RegionalCheck) SchemaDescription() string {
	return "Regional savings clearance evidence and review deadline."
}

// RegionalCheckList describes regional check list.
type RegionalCheckList struct {
	Items      []RegionalCheck `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes RegionalCheckList in the OpenAPI document.
func (RegionalCheckList) SchemaDescription() string { return "Regional check list." }

// TransformSchema requires the line state and pending balance on a deposit slip.
func (*Receipt) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	// OpenAPI 3.1 supports the conditional directly. Repeating kind in a
	// oneOf branch lets generated mocks overwrite the selected variant.
	schema.Extensions = map[string]any{
		"if": map[string]any{
			"required":   []string{"kind"},
			"properties": map[string]any{"kind": map[string]string{"const": "deposit"}},
		},
		"then": map[string]any{"required": []string{"lineStatus"}},
	}
	return schema
}
