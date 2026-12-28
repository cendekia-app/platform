// Package ledger is the append-only double-entry engine behind every balance
// in Cendekia (savings, canteen, allowance, coop, accounting, donation).
// Funds stay with the school; the ledger only records them.
//
// The engine owns no schema. Each module that uses it stores entries in its
// own schema and calls Validate before writing.
package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AccountID is the UUIDv7 identifier of a ledger account.
type AccountID = value.ID

// JournalID is the UUIDv7 identifier of a ledger journal.
type JournalID = value.ID

// Kind is what an account represents. The set is closed (BR-004).
type Kind string

const (
	// KindStudentSavings is a liability: what the school owes one student.
	KindStudentSavings Kind = "student_savings"
	// KindCustodyCash is an asset: cash in one holder's hands (teacher, teller, safe).
	KindCustodyCash Kind = "custody_cash"
	// KindBank is an asset: one bank account of the unit.
	KindBank Kind = "bank"
	// KindSuspense is a liability: unexplained surplus, one per unit.
	KindSuspense Kind = "suspense"
	// KindDepositClearing holds deposits awaiting a counted handover.
	KindFeeReceivable      Kind = "student_fee_receivable"
	KindFeeIncome          Kind = "fee_income"
	KindFeeBank            Kind = "fee_bank"
	KindFeeCash            Kind = "fee_cash"
	KindContributionBank   Kind = "contribution_bank"
	KindContributionCash   Kind = "contribution_cash"
	KindContributionIncome Kind = "contribution_income"
	KindOpeningBalance     Kind = "opening_balance"
	// KindFeeUnallocated is a liability: fee money taken off a wrong bill and not yet recorded on the right one.
	KindFeeUnallocated  Kind = "fee_unallocated"
	KindFeeClearing     Kind = "fee_clearing"
	KindGatewaySuspense Kind = "fee_gateway_suspense"
	KindGatewayExpense  Kind = "fee_gateway_expense"
	KindRefundPayable   Kind = "fee_refund_payable"
	KindDepositClearing Kind = "deposit_clearing"
	// KindStaffReceivable is an asset: a shortage a staff member owes.
	KindStaffReceivable Kind = "staff_receivable"
	// KindPayableRecipient is a liability: owed to a recipient of a deduction (canteen, vendor).
	KindPayableRecipient Kind = "payable_recipient"
	// KindPocketMoney is a liability: pocket money the school keeps for one student (0070).
	KindPocketMoney Kind = "pocket_money"
	// The books of a cooperative (0071). Entry, regular and voluntary are liabilities: what one member saved.
	KindCoopEntry     Kind = "coop_entry"
	KindCoopRegular   Kind = "coop_regular"
	KindCoopVoluntary Kind = "coop_voluntary"
	// KindCoopFund is a liability: a part of the profit kept for a purpose.
	KindCoopFund Kind = "coop_fund"
	// KindCoopStock is an asset: goods on the shelf, at cost.
	KindCoopStock Kind = "coop_stock"
	// KindCoopResult is what was earned and not divided yet. A loss makes it negative.
	KindCoopResult Kind = "coop_result"
)

// Side is an account's normal side.
type Side string

const (
	// Debit is the normal side of asset accounts.
	Debit Side = "debit"
	// Credit is the normal side of liability accounts.
	Credit Side = "credit"
)

// Valid reports whether k is one of the defined account kinds.
func (k Kind) Valid() bool {
	switch k {
	case KindGatewayExpense, KindRefundPayable, KindFeeClearing, KindGatewaySuspense, KindFeeReceivable, KindFeeIncome, KindFeeBank, KindFeeCash, KindContributionBank, KindContributionCash, KindContributionIncome, KindOpeningBalance, KindFeeUnallocated, KindStudentSavings, KindCustodyCash, KindBank, KindSuspense, KindDepositClearing, KindStaffReceivable, KindPayableRecipient, KindPocketMoney,
		KindCoopEntry, KindCoopRegular, KindCoopVoluntary, KindCoopFund, KindCoopStock, KindCoopResult:
		return true
	default:
		return false
	}
}

// NormalSide returns Debit for asset kinds, Credit for liability kinds, and "" for unknown kinds.
func (k Kind) NormalSide() Side {
	switch k {
	case KindGatewayExpense, KindFeeClearing, KindFeeReceivable, KindFeeBank, KindFeeCash, KindContributionBank, KindContributionCash, KindCustodyCash, KindBank, KindStaffReceivable, KindCoopStock:
		return Debit
	case KindRefundPayable, KindGatewaySuspense, KindFeeIncome, KindOpeningBalance, KindFeeUnallocated, KindContributionIncome, KindStudentSavings, KindSuspense, KindDepositClearing, KindPayableRecipient, KindPocketMoney, KindCoopEntry, KindCoopRegular, KindCoopVoluntary,
		KindCoopFund, KindCoopResult:
		return Credit
	default:
		return ""
	}
}

// AllowsNegative reports whether k may go below zero. Only the opening offset and the result of a cooperative may do so.
func (k Kind) AllowsNegative() bool { return k == KindOpeningBalance || k == KindCoopResult }

// HolderKind says whose account it is; HolderID is that holder's ID in its owning module.
type HolderKind string

const (
	// HolderStudent identifies a student (people.StudentID).
	HolderStudent HolderKind = "student"
	// HolderStaff identifies a staff member (people.StaffID).
	HolderStaff HolderKind = "staff"
	// HolderSafe identifies the unit's safe (brankas); HolderID is zero.
	HolderSafe HolderKind = "safe"
	// HolderBankAccount identifies a finance bank account ID (0012).
	HolderBankAccount HolderKind = "bank_account"
	// HolderUnit identifies the unit itself; HolderID is zero.
	HolderUnit HolderKind = "unit"
	// HolderRecipient identifies a finance recipient ID (0013).
	HolderRecipient HolderKind = "recipient"
	// HolderMember identifies a member of the cooperative (0071).
	HolderMember HolderKind = "member"
)

// AccountSpec opens or finds an account. Allowed (Kind, Holder) pairs:
// student_savings/student, custody_cash/staff, custody_cash/safe, bank/bank_account,
// suspense/unit, staff_receivable/staff, payable_recipient/recipient.
type AccountSpec struct {
	Kind     Kind
	Holder   HolderKind
	HolderID value.ID // zero for HolderSafe and HolderUnit
}

// Valid reports whether s names an allowed (Kind, Holder) pair and matching HolderID presence.
func (s AccountSpec) Valid() bool {
	// Only the safe and the unit itself have no ID.
	if (s.HolderID == (value.ID{})) != (s.Holder == HolderSafe || s.Holder == HolderUnit) {
		return false
	}
	switch s.Kind {
	case KindFeeReceivable, KindStudentSavings, KindPocketMoney:
		return s.Holder == HolderStudent
	case KindFeeCash, KindContributionCash, KindCustodyCash:
		return s.Holder == HolderStaff || s.Holder == HolderSafe
	case KindFeeBank, KindContributionBank, KindBank:
		return s.Holder == HolderBankAccount
	case KindCoopEntry, KindCoopRegular, KindCoopVoluntary:
		return s.Holder == HolderMember
	case KindGatewayExpense, KindRefundPayable, KindFeeClearing, KindGatewaySuspense, KindOpeningBalance, KindFeeIncome, KindFeeUnallocated, KindContributionIncome, KindSuspense, KindDepositClearing, KindCoopStock, KindCoopResult:
		return s.Holder == HolderUnit
	case KindStaffReceivable:
		return s.Holder == HolderStaff
	case KindPayableRecipient, KindCoopFund:
		return s.Holder == HolderRecipient
	default:
		return false
	}
}

// AccountStatus reports whether an account accepts new postings.
type AccountStatus string

const (
	// AccountOpen indicates the account accepts postings.
	AccountOpen AccountStatus = "open"
	// AccountClosed indicates the account is closed and rejects postings.
	AccountClosed AccountStatus = "closed"
)

// Account is a unit-scoped ledger account and its normal-side balance.
type Account struct {
	ID       AccountID
	Kind     Kind
	Holder   HolderKind
	HolderID value.ID
	Balance  value.Rupiah // current, on the normal side
	Status   AccountStatus
	OpenedAt time.Time
	ClosedAt time.Time // zero while open
}

// Posting moves Amount on one account: positive debits, negative credits.
type Posting struct {
	Account AccountID
	Amount  value.Rupiah
}

// Source names the business event a journal records, "module.event" in
// snake_case, matching ^[a-z]+\.[a-z_]+$ and at most 64 bytes.
type Source string

// Sources in v0.2.0. Owners add theirs here in the same PR as their spec.
const (
	SourceFeeInvoice         Source = "finance.fee_invoice"
	SourceFeePayment         Source = "finance.fee_payment"
	SourceFeeOpeningArrear   Source = "finance.fee_opening_arrear"
	SourceFeeContribution    Source = "finance.fee_contribution"
	SourceInvoiceReduction   Source = "finance.fee_credit"
	SourceFeeReallocation    Source = "finance.fee_reallocation" // 0019: money held between a wrong and a right bill
	SourceFeeRefund          Source = "finance.fee_refund"
	SourceGatewayCapture     Source = "finance.gateway_capture"
	SourceGatewayApplication Source = "finance.gateway_application"
	SourceGatewayRefund      Source = "finance.gateway_refund"
	SourceGatewaySettlement  Source = "finance.gateway_settlement"
	SourceFeeHandover        Source = "finance.fee_handover"       // 0019: desk to safe, one stream
	SourceFeeDeposit         Source = "finance.fee_deposit"        // 0019: safe to bank, one stream
	SourceCollectiveDeposit  Source = "finance.collective_deposit" // 0001
	SourceTellerDeposit      Source = "finance.teller_deposit"     // 0001
	SourceDepositCorrection  Source = "finance.deposit_correction" // 0001 replacement after a reversal
	SourceHandover           Source = "finance.handover"
	SourceDepositCredit      Source = "finance.deposit_credit"
	SourceHandoverCorrection Source = "finance.handover_correction"
	SourceCashTransfer       Source = "finance.cash_transfer"
	SourceShortageSettlement Source = "finance.shortage_settlement"
	SourceDayCloseDifference Source = "finance.day_close_difference"
	SourceMigration          Source = "finance.migration" // backfill in 0011
	SourceReversal           Source = "ledger.reversal"   // set by Reverse only
	SourcePocketDeposit      Source = "canteen.deposit"   // 0070
	SourcePocketPayout       Source = "canteen.payout"
	SourcePocketSale         Source = "canteen.sale"
	SourcePocketRefund       Source = "canteen.refund"
	SourceStallPayment       Source = "canteen.stall_payment"
	SourcePocketTransfer     Source = "canteen.transfer"
	SourceCoopSaving         Source = "coop.saving" // 0071
	SourceCoopWithdrawal     Source = "coop.withdrawal"
	SourceCoopLeaving        Source = "coop.leaving"
	SourceCoopGoods          Source = "coop.goods"
	SourceCoopSale           Source = "coop.sale"
	SourceCoopReturn         Source = "coop.return"
	SourceCoopCount          Source = "coop.count"
	SourceCoopExpense        Source = "coop.expense"
	SourceCoopIncome         Source = "coop.income"
	SourceCoopProfit         Source = "coop.profit"
	SourceCoopFundUse        Source = "coop.fund_use"
	SourceCoopTransfer       Source = "coop.transfer"
)

// PaysFee tells whether a source records what a family paid on a bill, at the desk or online.
func (s Source) PaysFee() bool { return s == SourceFeePayment || s == SourceGatewayApplication }

// Journal is one balanced business transaction. Journals are never updated or
// deleted; a mistake is fixed only with a reversing journal.
type Journal struct {
	Source     Source
	SourceRef  value.ID   // the caller's record (deposit line, handover, deduction); unique per Source per unit
	On         value.Date // the business day it belongs to (BR-007)
	Memo       string     // at most 200 characters, no control characters, no personal data
	RecordedBy value.ID   // StaffID of the actor; value.SystemActor (the nil UUID) for jobs and migrations
	Postings   []Posting  // 2 to 9,000; one per account
}

// Approval is the evidence a reversal needs (BR-006).
type Approval struct {
	CorrectionID value.ID // the caller's correction request
	RequestedBy  value.ID // StaffID
	ApprovedBy   value.ID // StaffID holding the principal's approve permission; != RequestedBy
}

// JournalView is the read representation of a posted journal and its movements.
type JournalView struct {
	ID         JournalID
	Source     Source
	SourceRef  value.ID
	On         value.Date
	Memo       string
	RecordedBy value.ID
	RecordedAt time.Time
	ReversalOf JournalID // zero unless this is a reversal
	ReversedBy JournalID // zero unless reversed
	Reason     string    // reversals only
	Approval   Approval  // reversals only
	Postings   []Movement
}

// Movement is one posting as its account sees it.
type Movement struct {
	PostingID    value.ID
	JournalID    JournalID
	Account      AccountID
	Source       Source
	SourceRef    value.ID
	On           value.Date
	RecordedAt   time.Time
	Change       value.Rupiah // signed, on the account's normal side (+ raises the balance)
	BalanceAfter value.Rupiah // on the normal side
	ReversalOf   JournalID    // zero unless this posting belongs to a reversal
}

// Page requests one cursor-paginated slice of movements.
type Page struct {
	Limit  int32  // 1..200; 0 means 50
	Cursor string // opaque, from the previous MovementPage
}

// MovementPage holds one page of movements and an optional continuation cursor.
type MovementPage struct {
	Items      []Movement
	NextCursor string // empty on the last page
}

// NextPostingDay agrees with the caller's posting calendar when today is locked.
type NextPostingDay func(ctx context.Context, lockedThrough value.Date) (value.Date, error)

// Report is the result of running Reconcile on one unit.
type Report struct {
	Unit            value.ID
	JournalsChecked int32
	AccountsChecked int32
	PostingsChecked int32
	DifferenceCount int32
	Differences     []Difference // first 100
}

// Difference describes one ledger invariant violation found by Reconcile.
type Difference struct {
	Check    string // ReconciliationCheck enum value
	Journal  JournalID
	Account  AccountID
	Posting  value.ID
	Expected value.Rupiah
	Actual   value.Rupiah
}

var (
	// ErrUnbalanced means the postings of a journal do not sum to zero.
	ErrUnbalanced = errors.New("ledger: entry is not balanced")
	// ErrTooFewPostings means a journal has fewer than two postings.
	ErrTooFewPostings = errors.New("ledger: entry needs at least two postings")
	// ErrZeroPosting means a posting has a zero amount.
	ErrZeroPosting = errors.New("ledger: posting amount is zero")
	// ErrAmountOutOfRange means a posting, posting count or balance exceeds its permitted range.
	ErrAmountOutOfRange = errors.New("ledger: posting amount out of range")
	// ErrDuplicateAccount means an account appears more than once in the same journal.
	ErrDuplicateAccount = errors.New("ledger: account appears twice in a journal")
	// ErrInvalidJournal means source, source ref, memo or recorder is invalid.
	ErrInvalidJournal = errors.New("ledger: source, source ref, memo or recorder is invalid")
	// ErrInvalidAccount means kind and holder do not match.
	ErrInvalidAccount = errors.New("ledger: kind and holder do not match")
	// ErrAccountNotFound means the account does not exist in the scoped unit.
	ErrAccountNotFound = errors.New("ledger: account not found in this unit")
	// ErrAccountClosed means the account is closed and rejects new postings.
	ErrAccountClosed = errors.New("ledger: account is closed")
	// ErrBalanceNotZero means an account with a non-zero balance cannot be closed.
	ErrBalanceNotZero = errors.New("ledger: account balance is not zero")
	// ErrJournalNotFound means the journal does not exist in the scoped unit.
	ErrJournalNotFound = errors.New("ledger: journal not found in this unit")
	// ErrSourceConflict means the source ref was already posted with different postings.
	ErrSourceConflict = errors.New("ledger: source ref already posted with other postings")
	// ErrAlreadyReversed means the journal has already been reversed.
	ErrAlreadyReversed = errors.New("ledger: journal is already reversed")
	// ErrReversalOfReversal means a reversal journal cannot itself be reversed.
	ErrReversalOfReversal = errors.New("ledger: a reversal cannot be reversed; post the original again")
	// ErrInvalidApproval means the reversal reason or approval is invalid.
	ErrInvalidApproval = errors.New("ledger: reversal reason or approval is invalid")
	// ErrDayLocked means the journal date is on or before the unit's locked-through day.
	ErrDayLocked = errors.New("ledger: day is locked")
	// ErrDateOutOfRange means the date is after the open day or before a locked day.
	ErrDateOutOfRange = errors.New("ledger: date is after the open day or before a locked day")
	// ErrInvalidCursor means a movements cursor was not issued for this account and day range, or the
	// page limit or range is invalid.
	ErrInvalidCursor = errors.New("ledger: page cursor, limit or day range is invalid")
	// ErrBusy means accounts are locked by another transaction and the caller should retry.
	ErrBusy = errors.New("ledger: accounts are locked by another transaction; retry")
)

// InsufficientBalanceError is returned (wrapped) when a posting would make a
// protected account negative. errors.As finds it.
type InsufficientBalanceError struct {
	Account   AccountID
	Balance   value.Rupiah // before the journal
	Shortfall value.Rupiah // how far below zero it would go, > 0
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("ledger: insufficient balance on account %s: balance %s, shortfall %s", e.Account, e.Balance, e.Shortfall)
}
