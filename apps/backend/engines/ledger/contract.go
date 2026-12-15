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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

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
	// KindStaffReceivable is an asset: a shortage a staff member owes.
	KindStaffReceivable Kind = "staff_receivable"
	// KindPayableRecipient is a liability: owed to a recipient of a deduction (canteen, vendor).
	KindPayableRecipient Kind = "payable_recipient"
)

// Side is an account's normal side.
type Side string

const (
	// Debit is the normal side of asset accounts.
	Debit Side = "debit"
	// Credit is the normal side of liability accounts.
	Credit Side = "credit"
)

// Valid reports whether k is one of the six defined account kinds.
func (k Kind) Valid() bool {
	switch k {
	case KindStudentSavings, KindCustodyCash, KindBank, KindSuspense, KindStaffReceivable, KindPayableRecipient:
		return true
	default:
		return false
	}
}

// NormalSide returns Debit for asset kinds, Credit for liability kinds, and "" for unknown kinds.
func (k Kind) NormalSide() Side {
	switch k {
	case KindCustodyCash, KindBank, KindStaffReceivable:
		return Debit
	case KindStudentSavings, KindSuspense, KindPayableRecipient:
		return Credit
	default:
		return ""
	}
}

// AllowsNegative reports whether k may go below zero. False for all six kinds in v0.2.0.
func (Kind) AllowsNegative() bool { return false }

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
	hasID := s.HolderID != (value.ID{})
	switch s.Kind {
	case KindStudentSavings:
		return s.Holder == HolderStudent && hasID
	case KindCustodyCash:
		return (s.Holder == HolderStaff && hasID) || (s.Holder == HolderSafe && !hasID)
	case KindBank:
		return s.Holder == HolderBankAccount && hasID
	case KindSuspense:
		return s.Holder == HolderUnit && !hasID
	case KindStaffReceivable:
		return s.Holder == HolderStaff && hasID
	case KindPayableRecipient:
		return s.Holder == HolderRecipient && hasID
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
	SourceCollectiveDeposit Source = "finance.collective_deposit" // 0001
	SourceTellerDeposit     Source = "finance.teller_deposit"     // 0001
	SourceDepositCorrection Source = "finance.deposit_correction" // 0001 replacement after a reversal
	SourceMigration         Source = "finance.migration"          // backfill in 0011
	SourceReversal          Source = "ledger.reversal"            // set by Reverse only
)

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
	// ErrAmountOutOfRange means a posting is larger than MaxPostingAmount or posting count exceeds 9,000.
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
	// ErrBusy means accounts are locked by another transaction and the caller should retry.
	ErrBusy = errors.New("ledger: accounts are locked by another transaction; retry")
)

var errNotImplemented = errors.New("ledger: not implemented")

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

// Book is the engine bound to one module's pool (its schema) and clock.
type Book struct{}

// NewBook constructs a Book bound to pool and clock.
func NewBook(*pgxpool.Pool, value.Clock) *Book { return &Book{} }

// EnsureAccount opens or finds the account for s inside the caller's scoped transaction.
func (*Book) EnsureAccount(context.Context, pgx.Tx, AccountSpec) (AccountID, error) {
	return AccountID{}, errNotImplemented
}

// CloseAccount closes a zero-balance account inside the caller's scoped transaction.
func (*Book) CloseAccount(context.Context, pgx.Tx, AccountID) error {
	return errNotImplemented
}

// Post writes a balanced journal and updates touched account balances inside tx.
func (*Book) Post(context.Context, pgx.Tx, Journal) (JournalID, error) {
	return JournalID{}, errNotImplemented
}

// Reverse writes a reversing journal for id with approval inside tx.
func (*Book) Reverse(context.Context, pgx.Tx, JournalID, string, value.Date, Approval) (JournalID, error) {
	return JournalID{}, errNotImplemented
}

// LockThrough locks postings on or before day inside tx.
func (*Book) LockThrough(context.Context, pgx.Tx, value.Date) error {
	return errNotImplemented
}

// OpenDay returns the earliest day open for posting inside tx.
func (*Book) OpenDay(context.Context, pgx.Tx) (value.Date, error) {
	return value.Date{}, errNotImplemented
}

// LockedThrough returns the unit's locked-through day, or false if never locked.
func (*Book) LockedThrough(context.Context, pgx.Tx) (value.Date, bool, error) {
	return value.Date{}, false, errNotImplemented
}

// Account returns the account identified by id inside tx.
func (*Book) Account(context.Context, pgx.Tx, AccountID) (Account, error) {
	return Account{}, errNotImplemented
}

// AccountFor returns the account matching s inside tx.
func (*Book) AccountFor(context.Context, pgx.Tx, AccountSpec) (Account, error) {
	return Account{}, errNotImplemented
}

// Journal returns the journal view for id inside tx.
func (*Book) Journal(context.Context, pgx.Tx, JournalID) (JournalView, error) {
	return JournalView{}, errNotImplemented
}

// JournalBySource returns the journal view for (src, ref) inside tx.
func (*Book) JournalBySource(context.Context, pgx.Tx, Source, value.ID) (JournalView, error) {
	return JournalView{}, errNotImplemented
}

// Movements returns cursor-paginated movements for id inside tx.
func (*Book) Movements(context.Context, pgx.Tx, AccountID, value.Date, value.Date, Page) (MovementPage, error) {
	return MovementPage{}, errNotImplemented
}

// Balance returns the account's normal-side balance on day using ctx's tenant scope.
func (*Book) Balance(context.Context, AccountID, value.Date) (value.Rupiah, error) {
	return 0, errNotImplemented
}

// Reconcile runs every FR-014 check for one unit inside tx, which the job opens
// as REPEATABLE READ READ ONLY with that unit's read scope.
func Reconcile(context.Context, pgx.Tx, value.ID) (Report, error) {
	return Report{}, errNotImplemented
}
