package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Period describes period.
type Period struct {
	From value.Date `json:"from" format:"date" maxLength:"10"`
	To   value.Date `json:"to" format:"date" maxLength:"10"`
}

// SchemaDescription describes Period in the OpenAPI document.
func (Period) SchemaDescription() string { return "Period." }

// MovementTotals describes movement totals.
type MovementTotals struct {
	OpeningBalance      value.Rupiah  `json:"openingBalance" format:"int64" minimum:"0" maximum:"1000000000000"`
	DepositAmount       value.Rupiah  `json:"depositAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	DeductionAmount     value.Rupiah  `json:"deductionAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	WithdrawalAmount    value.Rupiah  `json:"withdrawalAmount" format:"int64" minimum:"0" maximum:"1000000000000"`
	CorrectionNetAmount value.Rupiah  `json:"correctionNetAmount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000"`
	PayoutAmount        *value.Rupiah `json:"payoutAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"From v0.5.0 (0029); absent before." nullable:"false"`
	ClosingBalance      value.Rupiah  `json:"closingBalance" format:"int64" minimum:"0" maximum:"1000000000000"`
}

// SchemaDescription describes MovementTotals in the OpenAPI document.
func (MovementTotals) SchemaDescription() string {
	return "closing = opening + deposits \u2212 deductions \u2212 withdrawals + net corrections (BR-002)."
}

// StudentStatement describes student statement.
type StudentStatement struct {
	AccountID    value.ID       `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID    value.ID       `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName  string         `json:"studentName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	ClassGroupID *value.ID      `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Period       Period         `json:"period"`
	Totals       MovementTotals `json:"totals" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)."`
}

// SchemaDescription describes StudentStatement in the OpenAPI document.
func (StudentStatement) SchemaDescription() string { return "Student statement." }

// StatementLine describes statement line.
type StatementLine struct {
	ID           value.ID     `json:"id" format:"uuid" maxLength:"36" doc:"The posting's ID."`
	PostingDate  value.Date   `json:"postingDate" format:"date" maxLength:"10"`
	Kind         string       `json:"kind" enum:"deposit,deposit_correction,deduction,withdrawal,reversal,payout" doc:"Clients show an unknown kind as \"lainnya\"."`
	Amount       value.Rupiah `json:"amount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Positive raises the balance."`
	BalanceAfter value.Rupiah `json:"balanceAfter" format:"int64" minimum:"0" maximum:"1000000000000"`
	PurposeName  *string      `json:"purposeName,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Deductions only." nullable:"false"`
	Channel      *string      `json:"channel,omitempty" enum:"collective,teller" doc:"Deposits only (0001/R1)." nullable:"false"`
	RecordedBy   value.ID     `json:"recordedBy" format:"uuid" maxLength:"36"`
	RecordedAt   time.Time    `json:"recordedAt" format:"date-time" maxLength:"40"`
}

// SchemaDescription describes StatementLine in the OpenAPI document.
func (StatementLine) SchemaDescription() string { return "Statement line." }

// StudentReportRow describes student report row.
type StudentReportRow struct {
	AccountID   value.ID       `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID   value.ID       `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string         `json:"studentName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Totals      MovementTotals `json:"totals" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)."`
}

// SchemaDescription describes StudentReportRow in the OpenAPI document.
func (StudentReportRow) SchemaDescription() string { return "Student report row." }

// ClassGroupReportPage describes class group report page.
type ClassGroupReportPage struct {
	ClassGroupID value.ID           `json:"classGroupId" format:"uuid" maxLength:"36"`
	Period       Period             `json:"period"`
	Totals       MovementTotals     `json:"totals" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)."`
	Items        []StudentReportRow `json:"items" maxItems:"200" nullable:"false"`
	NextCursor   *string            `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes ClassGroupReportPage in the OpenAPI document.
func (ClassGroupReportPage) SchemaDescription() string {
	return "One page of class group report records."
}

// ClassGroupReportRow describes class group report row.
type ClassGroupReportRow struct {
	ClassGroupID   value.ID       `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string         `json:"classGroupName" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	GradeLevelID   *value.ID      `json:"gradeLevelId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	AccountCount   int32          `json:"accountCount" format:"int32" minimum:"0" maximum:"2147483647"`
	Totals         MovementTotals `json:"totals" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)."`
}

// SchemaDescription describes ClassGroupReportRow in the OpenAPI document.
func (ClassGroupReportRow) SchemaDescription() string { return "Class group report row." }

// UnitReportPage describes unit report page.
type UnitReportPage struct {
	Period       Period                `json:"period"`
	AccountCount int32                 `json:"accountCount" format:"int32" minimum:"0" maximum:"2147483647"`
	Totals       MovementTotals        `json:"totals" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)."`
	Items        []ClassGroupReportRow `json:"items" maxItems:"200" nullable:"false"`
	NextCursor   *string               `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes UnitReportPage in the OpenAPI document.
func (UnitReportPage) SchemaDescription() string { return "One page of unit report records." }

// UnitReportRow describes unit report row.
type UnitReportRow struct {
	CloseStatus        string          `json:"closeStatus" enum:"locked,awaiting_close,unavailable"`
	PhysicalDifference *value.Rupiah   `json:"physicalDifference,omitempty" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" nullable:"false"`
	ResponsibleRole    string          `json:"responsibleRole" enum:"treasurer,principal"`
	UnitID             value.ID        `json:"unitId" format:"uuid" maxLength:"36"`
	UnitName           string          `json:"unitName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	LockedThrough      *value.Date     `json:"lockedThrough,omitempty" format:"date" maxLength:"10" doc:"Absent when there is no locked day." nullable:"false"`
	IncludedFrom       *value.Date     `json:"includedFrom,omitempty" format:"date" maxLength:"10" nullable:"false"`
	IncludedThrough    *value.Date     `json:"includedThrough,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Coverage           string          `json:"coverage" enum:"complete,partial,unavailable"`
	CoverageReason     *string         `json:"coverageReason,omitempty" enum:"awaiting_close,no_locked_day,savings_unavailable,outside_period" nullable:"false"`
	AccountCount       *int32          `json:"accountCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	Totals             *MovementTotals `json:"totals,omitempty" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)." nullable:"false"`
}

// SchemaDescription describes UnitReportRow in the OpenAPI document.
func (UnitReportRow) SchemaDescription() string { return "Unit report row." }

// FoundationReportPage describes foundation report page.
type FoundationReportPage struct {
	FoundationID value.ID        `json:"foundationId" format:"uuid" maxLength:"36"`
	Period       Period          `json:"period"`
	AsOfDate     value.Date      `json:"asOfDate" format:"date" maxLength:"10"`
	Coverage     string          `json:"coverage" enum:"complete,partial,unavailable"`
	Omissions    string          `json:"omissions" enum:"scope_limited,none"`
	Totals       *MovementTotals `json:"totals,omitempty" doc:"closing = opening + deposits − deductions − withdrawals + net corrections (BR-002)." nullable:"false"`
	Items        []UnitReportRow `json:"items" maxItems:"200" nullable:"false"`
	NextCursor   *string         `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes FoundationReportPage in the OpenAPI document.
func (FoundationReportPage) SchemaDescription() string {
	return "One page of foundation report records."
}

// DormantAccount describes dormant account.
type DormantAccount struct {
	AccountID        value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	StudentID        value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName      string       `json:"studentName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	ClassGroupID     *value.ID    `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Balance          value.Rupiah `json:"balance" format:"int64" minimum:"0" maximum:"1000000000000"`
	LastMovementDate *value.Date  `json:"lastMovementDate,omitempty" format:"date" maxLength:"10" doc:"Absent if never moved." nullable:"false"`
	InactiveDays     int32        `json:"inactiveDays" format:"int32" minimum:"0" maximum:"2147483647"`
}

// SchemaDescription describes DormantAccount in the OpenAPI document.
func (DormantAccount) SchemaDescription() string { return "Dormant account." }

// BankBalance describes bank balance.
type BankBalance struct {
	CustodyAccountID value.ID     `json:"custodyAccountId" format:"uuid" maxLength:"36"`
	Label            string       `json:"label" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Balance          value.Rupiah `json:"balance" format:"int64" minimum:"0" maximum:"1000000000000"`
}

// SchemaDescription describes BankBalance in the OpenAPI document.
func (BankBalance) SchemaDescription() string { return "Bank balance." }

// ReconciliationSummary describes reconciliation summary.
type ReconciliationSummary struct {
	CloseStatus          string        `json:"closeStatus" enum:"locked,awaiting_close,unavailable"`
	PhysicalDifference   *value.Rupiah `json:"physicalDifference,omitempty" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" nullable:"false"`
	ResponsibleRole      string        `json:"responsibleRole" enum:"treasurer,principal"`
	AsOfDate             value.Date    `json:"asOfDate" format:"date" maxLength:"10" doc:"Latest locked business date on or before date."`
	StudentSavingsTotal  value.Rupiah  `json:"studentSavingsTotal" format:"int64" minimum:"0" maximum:"1000000000000"`
	PurposePayableTotal  value.Rupiah  `json:"purposePayableTotal" format:"int64" minimum:"0" maximum:"1000000000000"`
	SuspenseTotal        value.Rupiah  `json:"suspenseTotal" format:"int64" minimum:"0" maximum:"1000000000000"`
	SafeBalance          value.Rupiah  `json:"safeBalance" format:"int64" minimum:"0" maximum:"1000000000000"`
	SafeCountedAmount    value.Rupiah  `json:"safeCountedAmount" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Counted at that day close."`
	BankBalances         []BankBalance `json:"bankBalances" maxItems:"20" nullable:"false"`
	StaffCashTotal       value.Rupiah  `json:"staffCashTotal" format:"int64" minimum:"0" maximum:"1000000000000"`
	StaffReceivableTotal value.Rupiah  `json:"staffReceivableTotal" format:"int64" minimum:"0" maximum:"1000000000000"`
	DifferenceAmount     value.Rupiah  `json:"differenceAmount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"(safe + banks + staff cash + staff receivables) − (savings + payables + suspense)."`
	NightlyCheck         NightlyCheck  `json:"nightlyCheck"`
}

// SchemaDescription describes ReconciliationSummary in the OpenAPI document.
func (ReconciliationSummary) SchemaDescription() string { return "Reconciliation summary." }

// StaffSignals describes staff signals.
type StaffSignals struct {
	StaffID                         value.ID      `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName                       string        `json:"staffName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	ReversalCount                   *int32        `json:"reversalCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	ReversalAmount                  *value.Rupiah `json:"reversalAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false"`
	CorrectionCount                 *int32        `json:"correctionCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	CorrectionUpAmount              *value.Rupiah `json:"correctionUpAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false"`
	CorrectionDownAmount            *value.Rupiah `json:"correctionDownAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false"`
	DisputedAsHolderCount           *int32        `json:"disputedAsHolderCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	DisputedAsCounterCount          *int32        `json:"disputedAsCounterCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	LateHandoverCount               *int32        `json:"lateHandoverCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	ShortageCount                   *int32        `json:"shortageCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	ShortageAmount                  *value.Rupiah `json:"shortageAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false"`
	SurplusCount                    *int32        `json:"surplusCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	SurplusAmount                   *value.Rupiah `json:"surplusAmount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false"`
	PINFailureCount                 *int32        `json:"pinFailureCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
	DeclinedOrExpiredDeductionCount *int32        `json:"declinedOrExpiredDeductionCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
}

// SchemaDescription describes StaffSignals in the OpenAPI document.
func (StaffSignals) SchemaDescription() string {
	return "Every count is an int32 at least 0 and every amount a Rupiah; absent means 0."
}

// WeeklyReport describes weekly report.
type WeeklyReport struct {
	ID          value.ID       `json:"id" format:"uuid" maxLength:"36"`
	WeekStart   value.Date     `json:"weekStart" format:"date" maxLength:"10" doc:"A Monday."`
	WeekEnd     value.Date     `json:"weekEnd" format:"date" maxLength:"10" doc:"The Sunday after."`
	GeneratedAt time.Time      `json:"generatedAt" format:"date-time" maxLength:"40"`
	Staff       []StaffSignals `json:"staff" maxItems:"500" nullable:"false"`
}

// SchemaDescription describes WeeklyReport in the OpenAPI document.
func (WeeklyReport) SchemaDescription() string { return "Weekly report." }

// WeeklyReportSummary describes weekly report summary.
type WeeklyReportSummary struct {
	ID               value.ID   `json:"id" format:"uuid" maxLength:"36"`
	WeekStart        value.Date `json:"weekStart" format:"date" maxLength:"10"`
	WeekEnd          value.Date `json:"weekEnd" format:"date" maxLength:"10"`
	GeneratedAt      time.Time  `json:"generatedAt" format:"date-time" maxLength:"40"`
	StaffWithSignals int32      `json:"staffWithSignals" format:"int32" minimum:"0" maximum:"2147483647"`
}

// SchemaDescription describes WeeklyReportSummary in the OpenAPI document.
func (WeeklyReportSummary) SchemaDescription() string { return "Weekly report summary." }

// CreateReportExportRequest describes create report export request.
type CreateReportExportRequest struct {
	Report         string      `json:"report" enum:"student_statement,class_group,unit,dormant_accounts,reconciliation,weekly"`
	Format         string      `json:"format" enum:"xlsx,pdf"`
	AccountID      *value.ID   `json:"accountId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ClassGroupID   *value.ID   `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	WeeklyReportID *value.ID   `json:"weeklyReportId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	From           *value.Date `json:"from,omitempty" format:"date" maxLength:"10" nullable:"false"`
	To             *value.Date `json:"to,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Date           *value.Date `json:"date,omitempty" format:"date" maxLength:"10" nullable:"false"`
	InactiveDays   *int32      `json:"inactiveDays,omitempty" format:"int32" minimum:"30" maximum:"730" nullable:"false"`
}

// SchemaDescription describes CreateReportExportRequest in the OpenAPI document.
func (CreateReportExportRequest) SchemaDescription() string {
	return "Required parameters per report are listed under Behaviour; others are refused."
}

// Job describes job.
type Job struct {
	ID              value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Status          string     `json:"status" enum:"queued,running,succeeded,failed"`
	Progress        int32      `json:"progress" format:"int32" minimum:"0" maximum:"100" doc:"Percent."`
	ResultURL       *string    `json:"resultUrl,omitempty" format:"uri" maxLength:"2048" pattern:"^https://" doc:"When succeeded; valid 15 minutes." nullable:"false"`
	ResultExpiresAt *time.Time `json:"resultExpiresAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	ErrorCode       *string    `json:"errorCode,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"When failed; a problem code." nullable:"false"`
	CreatedAt       time.Time  `json:"createdAt" format:"date-time" maxLength:"40"`
	FinishedAt      *time.Time `json:"finishedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
}

// SchemaDescription describes Job in the OpenAPI document.
func (Job) SchemaDescription() string { return "Job." }

// StatementLinePage describes statement line page.
type StatementLinePage struct {
	Items      []StatementLine `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes StatementLinePage in the OpenAPI document.
func (StatementLinePage) SchemaDescription() string { return "One page of statement line records." }

// DormantAccountPage describes dormant account page.
type DormantAccountPage struct {
	Items      []DormantAccount `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DormantAccountPage in the OpenAPI document.
func (DormantAccountPage) SchemaDescription() string { return "One page of dormant account records." }

// WeeklyReportSummaryPage describes weekly report summary page.
type WeeklyReportSummaryPage struct {
	Items      []WeeklyReportSummary `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string               `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes WeeklyReportSummaryPage in the OpenAPI document.
func (WeeklyReportSummaryPage) SchemaDescription() string {
	return "One page of weekly report summary records."
}

// NightlyCheck describes nightly check.
type NightlyCheck struct {
	Status          string     `json:"status" enum:"passed,differences_found,not_run,failed"`
	RanAt           *time.Time `json:"ranAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	DifferenceCount *int32     `json:"differenceCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false"`
}

// SchemaDescription describes NightlyCheck in the OpenAPI document.
func (NightlyCheck) SchemaDescription() string { return "Nightly check." }
