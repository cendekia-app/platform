package finance

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// UsageStep refreshes weekly aggregates under the worker login, using the console login only for activations.
type UsageStep func(ctx context.Context, consoleURL string) error

// ErrNoSavingsAccount means the student has no savings account in the scoped unit.
var ErrNoSavingsAccount = errors.New("murid belum memiliki rekening tabungan")

// Service is what other modules may ask of finance. It uses plain types only,
// so an HTTP client can implement it if finance ever runs as its own service.
type Service interface {
	SeedRegionalCheck(ctx context.Context, unit value.ID) error
	BusinessDay(ctx context.Context) (BusinessDay, error)
	RegionalClearance(ctx context.Context, unit value.ID, on value.Date) (value.ID, error)
	SavingsCleared(ctx context.Context, unit value.ID) (bool, error)
	SavingsBalance(ctx context.Context, account value.ID) (Balance, error)
	SavingsAccountOf(ctx context.Context, student value.ID) (SavingsAccountInfo, error)
	EnsureSavingsAccounts(ctx context.Context, accounts []EnsureSavingsAccountInput) (int, error)
	RecordCollectiveDeposit(ctx context.Context, in CollectiveDepositInput) (DepositReceipt, error)
}

// Balance is the public view of a savings balance.
type Balance struct {
	AccountID value.ID
	StudentID value.ID
	Amount    value.Rupiah
}

// SavingsAccountInfo is the public view of a student's savings account and its ledger link.
type SavingsAccountInfo struct {
	AccountID       value.ID
	StudentID       value.ID
	LedgerAccountID value.ID
	Status          string
	Balance         value.Rupiah
}

// EnsureSavingsAccountInput identifies a savings account to create if absent.
type EnsureSavingsAccountInput struct {
	AccountID value.ID
	StudentID value.ID
}

// DepositLineInput is one student's deposit line in a collective deposit.
type DepositLineInput struct {
	AccountID value.ID
	Amount    value.Rupiah
}

// CollectiveDepositInput describes an idempotent collective deposit.
type CollectiveDepositInput struct {
	Key   string
	Note  string
	Lines []DepositLineInput
}

// DepositReceipt summarises a recorded or replayed collective deposit.
type DepositReceipt struct {
	BatchID value.ID
	Total   value.Rupiah
	Count   int
}

// ErrSavingsNotCleared means no eligible regional check covers the date.
var ErrSavingsNotCleared = errors.New("tabungan belum diizinkan di wilayah ini")

// BusinessDay is the posting calendar for the scoped unit.
type BusinessDay struct {
	Today              value.Date
	PostingDate        value.Date
	TodayLocked        bool
	OldestUnlockedDate *value.Date
}

// CleanWeeks reports whether an activated unit has met spec 0016 BR-003.
type CleanWeeks interface {
	HasCleanWeek(ctx context.Context, unit value.ID, since, through value.Date) (bool, error)
}

// SeedRegion is the synthetic jurisdiction shared by the local unit and its review.
const SeedRegion = "Kabupaten Contoh"

// FeePayable exposes only the authorised outstanding amount and due date.
type FeePayable struct {
	InvoiceID value.ID
	Balance   value.Rupiah
	DueOn     value.Date
	Version   int32
}

type FeeReader interface {
	PayableFeeInvoice(ctx context.Context, invoiceID value.ID) (FeePayable, error)
}

type FeeAllocation struct {
	InvoiceID value.ID
	Amount    value.Rupiah
}

type VerifiedBankCredit struct {
	AccountID          value.ID
	CanonicalReference string
	EvidenceID         value.ID
}

type ConfirmedFeePayment struct {
	CollectionOrderID value.ID
	ReceivedOn        value.Date
	Allocations       []FeeAllocation
	BankCredit        *VerifiedBankCredit
}

type RecordedFeePayment struct {
	PaymentID, ReceiptID, JournalID value.ID
	PostedOn                        value.Date
}

type ConfirmedFeeRecorder interface {
	PostConfirmedFeePayment(ctx context.Context, tx pgx.Tx, input ConfirmedFeePayment) (RecordedFeePayment, error)
}

type CollectionFeeQuery struct {
	InvoiceID *value.ID
	StudentID *people.StudentID
	Purpose   string // guardian_instruction | automated_match | reviewed_match
}

type CollectionFeeTarget struct {
	InvoiceID   value.ID
	StudentID   people.StudentID
	DueOn       value.Date
	Balance     value.Rupiah
	Version     int32
	Collectible bool
}

type ConfirmedFeeRefund struct {
	RefundID, PaymentID value.ID
	Amount              value.Rupiah
	ReceivedOn          value.Date // date the provider confirmed return, in Asia/Jakarta
	Approval            ledger.Approval
	RefundPayable       ledger.AccountID
}

type RecordedFeeRefund struct {
	CorrectionReceiptID, JournalID value.ID
	PostedOn                       value.Date
}

type FeeCollectionHandoff interface {
	SnapshotCollectibleFees(ctx context.Context, tx pgx.Tx, in CollectionFeeQuery) ([]CollectionFeeTarget, error)
	ClaimSettlementCredit(ctx context.Context, tx pgx.Tx, credit VerifiedBankCredit, settlementID value.ID) error
	PostConfirmedFeeRefund(ctx context.Context, tx pgx.Tx, in ConfirmedFeeRefund) (RecordedFeeRefund, error)
}

// PostedSum is what one source posted on a day to one kind of account. A debit is positive. MovesCash marks journals that touched
// cash or a bank.
type PostedSum struct {
	Day       value.Date
	Source    ledger.Source
	Kind      ledger.Kind
	Amount    value.Rupiah
	MovesCash bool
}

// Books lets the school's accounts read the ledger of fees and savings without copying it.
type Books interface {
	// PostedSums has every posting up to to. Those before from stand on the day before it, and a reversal counts under the source
	// it reverses.
	PostedSums(ctx context.Context, from, to value.Date) ([]PostedSum, error)
	// FirstUnlockedDay is the first day with postings up to through that no day close has locked, or nil.
	FirstUnlockedDay(ctx context.Context, through value.Date) (*value.Date, error)
}

// OutstandingFee contains the balance still due, without payer or receipt details.
type OutstandingFee struct {
	Due     value.Date
	Title   string
	Balance value.Rupiah
}

func OutstandingFees(ctx context.Context, tx db.TenantTx, student value.ID) ([]OutstandingFee, error) {
	return db.List(ctx, tx, "read outstanding fees", `SELECT i.due_on,i.title,b.balance FROM finance.fee_invoice i
 JOIN finance.fee_invoice_balance b ON (b.unit_id,b.invoice_id)=(i.unit_id,i.id)
 WHERE i.unit_id=tenancy.current_unit() AND i.student_id=$1 AND b.balance>0`, []any{student}, pgx.RowToStructByPos[OutstandingFee])
}

// PaymentGateway is the boundary with a school's own provider.
type PaymentGateway = application.PaymentGateway
type CollectionMerchant = application.Merchant
type GatewayOrder = application.GatewayOrder
type Instrument = application.Instrument
type ProviderCredit = application.ProviderCredit
type ProviderReport = application.ProviderReport
type ProviderBatch = application.ProviderBatch
type RefundResult = application.RefundResult
type Remittance = domain.Remittance
type RemittedPayment = domain.RemittedPayment
type WithheldRefund = domain.WithheldRefund

// TrialSymbol renders a non-payable code for the local provider.
func TrialSymbol(id value.ID) ([]byte, error) { return application.TrialSymbol(id) }

// UnitWeek and MonthIncidents are the aggregate rows used in monthly reports.
type PilotMetrics = application.PilotMetrics
type UsageMetrics interface {
	Read(context.Context, value.ID, value.Date, value.Date) (PilotMetrics, error)
}
type UnitWeek = application.UnitWeek
type MonthIncidents = application.MonthIncidents
