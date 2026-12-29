package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// BusinessDay describes business day.
type BusinessDay struct {
	Today              value.Date  `json:"today" format:"date" maxLength:"10"`
	PostingDate        value.Date  `json:"postingDate" format:"date" maxLength:"10"`
	TodayLocked        bool        `json:"todayLocked"`
	OldestUnlockedDate *value.Date `json:"oldestUnlockedDate,omitempty" format:"date" maxLength:"10" doc:"Earliest date with postings and no locked close; absent when none." nullable:"false"`
	SafeStreams        []string    `json:"safeStreams" enum:"fees,contributions" maxItems:"2" doc:"Money besides savings that the safe has held. A day close counts each one." nullable:"false"`
}

// SchemaDescription describes BusinessDay in the OpenAPI document.
func (BusinessDay) SchemaDescription() string {
	return "Current posting date and the oldest unlocked day in the unit."
}

// CustodyAccount describes custody account.
type CustodyAccount struct {
	ID                 value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Kind               string        `json:"kind" enum:"staff,safe,bank"`
	HolderStaffID      *value.ID     `json:"holderStaffId,omitempty" format:"uuid" maxLength:"36" doc:"Present when kind is staff." nullable:"false"`
	HolderName         string        `json:"holderName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	HolderRole         *string       `json:"holderRole,omitempty" enum:"homeroom_teacher,teller" nullable:"false"`
	Label              string        `json:"label" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	BankName           *string       `json:"bankName,omitempty" minLength:"2" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	AccountNumberLast4 *string       `json:"accountNumberLast4,omitempty" maxLength:"4" pattern:"^[0-9]{4}$" nullable:"false"`
	Balance            *value.Rupiah `json:"balance,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Absent when BR-002 hides it." nullable:"false"`
	Status             string        `json:"status" enum:"active,closed"`
	Version            int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
	CreatedAt          time.Time     `json:"createdAt" format:"date-time" maxLength:"40"`
	CanPayWithdrawal   bool          `json:"canPayWithdrawal,omitempty" doc:"True when the caller may pay a student withdrawal from this account."`
}

// SchemaDescription describes CustodyAccount in the OpenAPI document.
func (CustodyAccount) SchemaDescription() string {
	return "Cash held by staff, in the safe or at a bank. Balance visibility depends on the caller."
}

// CreateBankAccountRequest describes create bank account request.
type CreateBankAccountRequest struct {
	Label              string `json:"label" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	BankName           string `json:"bankName" minLength:"2" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	AccountNumberLast4 string `json:"accountNumberLast4" maxLength:"4" pattern:"^[0-9]{4}$"`
}

// SchemaDescription describes CreateBankAccountRequest in the OpenAPI document.
func (CreateBankAccountRequest) SchemaDescription() string { return "Create bank account request." }

// CreateHandoverRequest describes create handover request.
type CreateHandoverRequest struct {
	CustodyAccountID value.ID `json:"custodyAccountId" format:"uuid" maxLength:"36"`
	Note             *string  `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CreateHandoverRequest in the OpenAPI document.
func (CreateHandoverRequest) SchemaDescription() string { return "Create handover request." }

// HandoverCount describes handover count.
type HandoverCount struct {
	CountedAmount value.Rupiah `json:"countedAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	CountedBy     value.ID     `json:"countedBy" format:"uuid" maxLength:"36"`
	CountedAt     time.Time    `json:"countedAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes HandoverCount in the OpenAPI document.
func (HandoverCount) SchemaDescription() string { return "Handover count." }

// CorrectionLine identifies an eligible deposit by its printed receipt.
type CorrectionLine struct {
	DepositLineID value.ID     `json:"depositLineId" format:"uuid" maxLength:"36"`
	ReceiptNumber string       `json:"receiptNumber" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Amount        value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"100000000"`
}

func (CorrectionLine) SchemaDescription() string {
	return "A pending line on the holder's disputed handover."
}

// Handover describes handover.
type Handover struct {
	ClassNames       []string         `json:"classNames,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Class labels on a disputed handover visible after counting."`
	HolderName       string           `json:"holderName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	CorrectionLines  []CorrectionLine `json:"correctionLines,omitempty" maxItems:"9000" nullable:"false" doc:"Pending lines visible only to the disputed handover's holder."`
	ID               value.ID         `json:"id" format:"uuid" maxLength:"36"`
	CustodyAccountID value.ID         `json:"custodyAccountId" format:"uuid" maxLength:"36"`
	HolderStaffID    value.ID         `json:"holderStaffId" format:"uuid" maxLength:"36"`
	BusinessDate     value.Date       `json:"businessDate" format:"date" maxLength:"10"`
	Status           string           `json:"status" enum:"open,closed,disputed,closed_short,closed_over,cancelled"`
	ExpectedAmount   *value.Rupiah    `json:"expectedAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Absent while open, for pending recounters and for callers BR-002 excludes." nullable:"false"`
	DifferenceAmount *value.Rupiah    `json:"differenceAmount,omitempty" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Latest count minus expected; absent when expectedAmount is absent." nullable:"false"`
	Counts           []HandoverCount  `json:"counts,omitempty" maxItems:"20" doc:"Withheld from pending recounters." nullable:"false"`
	CorrectionCount  int32            `json:"correctionCount" format:"int32" minimum:"0" maximum:"2147483647"`
	ResolutionNote   *string          `json:"resolutionNote,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	CashDifferenceID *value.ID        `json:"cashDifferenceId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	CreatedBy        value.ID         `json:"createdBy" format:"uuid" maxLength:"36"`
	CreatedAt        time.Time        `json:"createdAt" format:"date-time" maxLength:"40"`
	ClosedAt         *time.Time       `json:"closedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	Version          int32            `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes Handover in the OpenAPI document.
func (Handover) SchemaDescription() string {
	return "Cash submission and count history, with expected amounts hidden before the count."
}

// CountHandoverRequest describes count handover request.
type CountHandoverRequest struct {
	CountedAmount value.Rupiah `json:"countedAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

// SchemaDescription describes CountHandoverRequest in the OpenAPI document.
func (CountHandoverRequest) SchemaDescription() string { return "Count handover request." }

// CorrectHandoverDepositRequest describes correct handover deposit request.
type CorrectHandoverDepositRequest struct {
	DepositLineID value.ID     `json:"depositLineId" format:"uuid" maxLength:"36"`
	CorrectAmount value.Rupiah `json:"correctAmount" format:"int64" minimum:"0" maximum:"100000000" doc:"What the student actually deposited; 0 if nothing. Same cap as a deposit line (0001)."`
	Reason        string       `json:"reason" minLength:"10" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes CorrectHandoverDepositRequest in the OpenAPI document.
func (CorrectHandoverDepositRequest) SchemaDescription() string {
	return "A holder corrects a pending line on the same day during a disputed handover. The correcting journal moves custody and deposit clearing only."
}

// ResolveHandoverRequest describes resolve handover request.
type ResolveHandoverRequest struct {
	Note string `json:"note" minLength:"10" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes ResolveHandoverRequest in the OpenAPI document.
func (ResolveHandoverRequest) SchemaDescription() string { return "Resolve handover request." }

// CashDifference describes cash difference.
type CashDifference struct {
	ID                value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Kind              string       `json:"kind" enum:"shortage,surplus"`
	Source            string       `json:"source" enum:"handover,day_close"`
	SourceID          value.ID     `json:"sourceId" format:"uuid" maxLength:"36"`
	CustodyAccountID  value.ID     `json:"custodyAccountId" format:"uuid" maxLength:"36"`
	HolderStaffID     *value.ID    `json:"holderStaffId,omitempty" format:"uuid" maxLength:"36" doc:"Staff the shortage is booked to." nullable:"false"`
	HolderName        string       `json:"holderName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	OutstandingAmount value.Rupiah `json:"outstandingAmount" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Equals amount for a surplus."`
	Status            string       `json:"status" enum:"open,settled,in_suspense"`
	BusinessDate      value.Date   `json:"businessDate" format:"date" maxLength:"10"`
	CreatedAt         time.Time    `json:"createdAt" format:"date-time" maxLength:"40"`
	Version           int32        `json:"version" format:"int32" minimum:"1" maximum:"2147483647" doc:"Increments with each settlement."`
}

// SchemaDescription describes CashDifference in the OpenAPI document.
func (CashDifference) SchemaDescription() string { return "Cash difference." }

// ShortageSettlementRequest describes shortage settlement request.
type ShortageSettlementRequest struct {
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Note   *string      `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes ShortageSettlementRequest in the OpenAPI document.
func (ShortageSettlementRequest) SchemaDescription() string { return "Shortage settlement request." }

// ShortageSettlement describes shortage settlement.
type ShortageSettlement struct {
	ID                value.ID     `json:"id" format:"uuid" maxLength:"36"`
	DifferenceID      value.ID     `json:"differenceId" format:"uuid" maxLength:"36"`
	Amount            value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	OutstandingAmount value.Rupiah `json:"outstandingAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	BusinessDate      value.Date   `json:"businessDate" format:"date" maxLength:"10"`
	CreatedBy         value.ID     `json:"createdBy" format:"uuid" maxLength:"36"`
	CreatedAt         time.Time    `json:"createdAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes ShortageSettlement in the OpenAPI document.
func (ShortageSettlement) SchemaDescription() string { return "Shortage settlement." }

// CreateCashTransferRequest describes create cash transfer request.
type CreateCashTransferRequest struct {
	FromAccountID value.ID     `json:"fromAccountId" format:"uuid" maxLength:"36"`
	ToAccountID   value.ID     `json:"toAccountId" format:"uuid" maxLength:"36"`
	Amount        value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Reference     string       `json:"reference" minLength:"1" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
}

// SchemaDescription describes CreateCashTransferRequest in the OpenAPI document.
func (CreateCashTransferRequest) SchemaDescription() string { return "Create cash transfer request." }

// CashTransfer describes cash transfer.
type CashTransfer struct {
	ID            value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Kind          string       `json:"kind" enum:"safe_to_bank,bank_to_safe"`
	FromAccountID value.ID     `json:"fromAccountId" format:"uuid" maxLength:"36"`
	ToAccountID   value.ID     `json:"toAccountId" format:"uuid" maxLength:"36"`
	Amount        value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Reference     string       `json:"reference" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	BusinessDate  value.Date   `json:"businessDate" format:"date" maxLength:"10"`
	CreatedBy     value.ID     `json:"createdBy" format:"uuid" maxLength:"36"`
	CreatedAt     time.Time    `json:"createdAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes CashTransfer in the OpenAPI document.
func (CashTransfer) SchemaDescription() string { return "Cash transfer." }

// DenominationCount describes denomination count.
type DenominationCount struct {
	Value    value.Rupiah `json:"value" format:"int64" minimum:"1" maximum:"1000000"`
	Form     string       `json:"form" enum:"note,coin"`
	Quantity int32        `json:"quantity" format:"int32" minimum:"0" maximum:"100000"`
}

// SchemaDescription describes DenominationCount in the OpenAPI document.
func (DenominationCount) SchemaDescription() string { return "Denomination count." }

// CreateDayCloseRequest describes create day close request.
type CreateDayCloseRequest struct {
	BusinessDate  value.Date            `json:"businessDate" format:"date" maxLength:"10"`
	Denominations []DenominationCount   `json:"denominations" minItems:"1" maxItems:"30" nullable:"false"`
	Streams       []DayCloseStreamCount `json:"streams,omitempty" maxItems:"2" doc:"One count for each of the business day's safeStreams." nullable:"false"`
}

// SchemaDescription describes CreateDayCloseRequest in the OpenAPI document.
func (CreateDayCloseRequest) SchemaDescription() string { return "Create day close request." }

// RecountDayCloseRequest describes recount day close request.
type RecountDayCloseRequest struct {
	Denominations []DenominationCount   `json:"denominations" minItems:"1" maxItems:"30" nullable:"false"`
	Streams       []DayCloseStreamCount `json:"streams,omitempty" maxItems:"2" doc:"One count for each of the business day's safeStreams." nullable:"false"`
}

// SchemaDescription describes RecountDayCloseRequest in the OpenAPI document.
func (RecountDayCloseRequest) SchemaDescription() string { return "Recount day close request." }

// LockDayCloseRequest describes lock day close request.
type LockDayCloseRequest struct {
	Note *string `json:"note,omitempty" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Required when differenceAmount is not 0 (FR-024), and always from a treasurer who has not recounted this day close." nullable:"false"`
}

// SchemaDescription describes LockDayCloseRequest in the OpenAPI document.
func (LockDayCloseRequest) SchemaDescription() string { return "Lock day close request." }

// DayCloseStreamCount is the counted money of one stream in the safe.
type DayCloseStreamCount struct {
	Stream        string       `json:"stream" enum:"fees,contributions"`
	CountedAmount value.Rupiah `json:"countedAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

// SchemaDescription describes DayCloseStreamCount in the OpenAPI document.
func (DayCloseStreamCount) SchemaDescription() string {
	return "Counted school fees or contributions in the safe."
}

// DayCloseStream compares one stream's count with the ledger.
type DayCloseStream struct {
	Stream           string       `json:"stream" enum:"fees,contributions"`
	OpeningAmount    value.Rupiah `json:"openingAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	ExpectedAmount   value.Rupiah `json:"expectedAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	CountedAmount    value.Rupiah `json:"countedAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	DifferenceAmount value.Rupiah `json:"differenceAmount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Recorded on the report only; no journal is posted for it."`
}

// SchemaDescription describes DayCloseStream in the OpenAPI document.
func (DayCloseStream) SchemaDescription() string {
	return "School fees or contributions in the safe at the latest count."
}

// DayCloseLine describes day close line.
type DayCloseLine struct {
	Kind   string       `json:"kind" enum:"handover_in,shortage_settlement_in,bank_to_safe,safe_to_bank,withdrawal_out,purpose_payment_out,payout_out,deposit_correction_in,deposit_correction_out"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
	Count  int32        `json:"count" format:"int32" minimum:"0" maximum:"2147483647"`
}

// SchemaDescription describes DayCloseLine in the OpenAPI document.
func (DayCloseLine) SchemaDescription() string { return "Day close line." }

// StaffCustodyAtLock describes staff custody at lock.
type StaffCustodyAtLock struct {
	CustodyAccountID value.ID      `json:"custodyAccountId" format:"uuid" maxLength:"36"`
	HolderStaffID    value.ID      `json:"holderStaffId" format:"uuid" maxLength:"36"`
	Amount           *value.Rupiah `json:"amount,omitempty" nullable:"false" format:"int64" minimum:"1" maximum:"1000000000000" doc:"Absent while the caller still has to count this staff member's handover."`
}

// SchemaDescription describes StaffCustodyAtLock in the OpenAPI document.
func (StaffCustodyAtLock) SchemaDescription() string { return "Staff custody at lock." }

// DayClose describes day close.
type DayClose struct {
	ID                 value.ID             `json:"id" format:"uuid" maxLength:"36"`
	BusinessDate       value.Date           `json:"businessDate" format:"date" maxLength:"10"`
	Status             string               `json:"status" enum:"counted,locked"`
	OpeningAmount      *value.Rupiah        `json:"openingAmount,omitempty" nullable:"false" format:"int64" minimum:"0" maximum:"1000000000000"`
	Lines              []DayCloseLine       `json:"lines,omitempty" maxItems:"20" nullable:"false"`
	ExpectedAmount     *value.Rupiah        `json:"expectedAmount,omitempty" nullable:"false" format:"int64" minimum:"0" maximum:"1000000000000"`
	CountedAmount      *value.Rupiah        `json:"countedAmount,omitempty" nullable:"false" format:"int64" minimum:"0" maximum:"1000000000000"`
	DifferenceAmount   *value.Rupiah        `json:"differenceAmount,omitempty" nullable:"false" format:"int64" minimum:"-1000000000000" maximum:"1000000000000"`
	Denominations      []DenominationCount  `json:"denominations,omitempty" minItems:"1" maxItems:"30" doc:"The latest count." nullable:"false"`
	Streams            []DayCloseStream     `json:"streams,omitempty" maxItems:"2" doc:"School fees and contributions in the same safe at the latest count." nullable:"false"`
	CountAttempts      int32                `json:"countAttempts" format:"int32" minimum:"1" maximum:"2147483647"`
	Note               *string              `json:"note,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	ReportNumber       *string              `json:"reportNumber,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"Present when locked." nullable:"false"`
	CashDifferenceID   *value.ID            `json:"cashDifferenceId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	StaffCustodyAtLock []StaffCustodyAtLock `json:"staffCustodyAtLock,omitempty" maxItems:"200" nullable:"false"`
	CreatedBy          value.ID             `json:"createdBy" format:"uuid" maxLength:"36"`
	CreatedAt          time.Time            `json:"createdAt" format:"date-time" maxLength:"40"`
	LockedBy           *value.ID            `json:"lockedBy,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	LockedAt           *time.Time           `json:"lockedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	Version            int32                `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes DayClose in the OpenAPI document.
func (DayClose) SchemaDescription() string {
	return "Cash counts, movements and lock state for one business date."
}

// SavingsTask describes savings task.
type SavingsTask struct {
	Kind          string        `json:"kind" enum:"handover_awaiting_count,handover_disputed,day_unclosed,shortage_open,deduction_awaiting_guardian,purpose_change_awaiting_approval,purpose_payment_awaiting_approval,payout_awaiting_approval,leaver_savings" doc:"Deductions and purposes are defined by 0013/FR-025, payouts by 0029/FR-012. Clients show an unknown kind as a generic task."`
	TargetID      *value.ID     `json:"targetId,omitempty" format:"uuid" maxLength:"36" doc:"The handover, day close or cash difference; absent for day_unclosed without a close and for leaver_savings." nullable:"false"`
	BusinessDate  *value.Date   `json:"businessDate,omitempty" format:"date" maxLength:"10" nullable:"false"`
	HolderStaffID *value.ID     `json:"holderStaffId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Amount        *value.Rupiah `json:"amount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Absent when BR-002 hides it." nullable:"false"`
	Since         time.Time     `json:"since" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes SavingsTask in the OpenAPI document.
func (SavingsTask) SchemaDescription() string { return "Savings task." }

// CustodyAccountPage describes custody account page.
type CustodyAccountPage struct {
	Items      []CustodyAccount `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CustodyAccountPage in the OpenAPI document.
func (CustodyAccountPage) SchemaDescription() string { return "One page of custody account records." }

// HandoverPage describes handover page.
type HandoverPage struct {
	Items      []Handover `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string    `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes HandoverPage in the OpenAPI document.
func (HandoverPage) SchemaDescription() string { return "One page of handover records." }

// CashDifferencePage describes cash difference page.
type CashDifferencePage struct {
	Items      []CashDifference `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CashDifferencePage in the OpenAPI document.
func (CashDifferencePage) SchemaDescription() string { return "One page of cash difference records." }

// CashTransferPage describes cash transfer page.
type CashTransferPage struct {
	Items      []CashTransfer `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes CashTransferPage in the OpenAPI document.
func (CashTransferPage) SchemaDescription() string { return "One page of cash transfer records." }

// DayClosePage describes day close page.
type DayClosePage struct {
	Items      []DayClose `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string    `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DayClosePage in the OpenAPI document.
func (DayClosePage) SchemaDescription() string { return "One page of day close records." }

// SavingsTaskPage describes savings task page.
type SavingsTaskPage struct {
	Items      []SavingsTask `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes SavingsTaskPage in the OpenAPI document.
func (SavingsTaskPage) SchemaDescription() string { return "One page of savings task records." }
