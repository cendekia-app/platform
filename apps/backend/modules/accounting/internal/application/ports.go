// Package application keeps the books of a school: it checks what a treasurer records and reads finance's ledger beside it.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// Person is the signed-in caller.
type Person struct {
	Account value.ID
	Today   value.Date
}

// School tells who calls, or roster.ErrOff when the unit keeps no books here.
type School interface {
	Caller(ctx context.Context) (Person, error)
	// Joined answers roster.ErrOff while the unit is not in the view of its foundation (0054).
	Joined(ctx context.Context) error
}

// FinanceSum is what finance posted on a day from one source to one kind of account. A debit is positive.
type FinanceSum struct {
	Day       value.Date
	Source    string
	Kind      ledger.Kind
	Amount    value.Rupiah
	MovesCash bool
}

// Finance is the ledger of fees and savings. It is read and never copied.
type Finance interface {
	// Sums has a row per day, source and kind up to to. Everything before from stands on the day before it.
	Sums(ctx context.Context, from, to value.Date) ([]FinanceSum, error)
	// FirstUnlocked is the first day with postings up to through that finance may still change, or nil.
	FirstUnlocked(ctx context.Context, through value.Date) (*value.Date, error)
}

// Unit is a school or office of the foundation.
type Unit struct {
	ID          value.ID
	Name, Level string
}

// Units names what a foundation request may read.
type Units interface {
	Readable(ctx context.Context) (map[value.ID]Unit, error)
}

// Change is one audited write. It never carries an amount or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Lock is how a transaction holds the book: Recording lets others record at the same time, Closing waits for all of them.
type Lock int

const (
	Reading Lock = iota
	Recording
	Closing
)

// Shelf is what every part of the module needs from storage.
type Shelf interface {
	Record(ctx context.Context, c Change) error
	// Book returns ErrBooksMissing before the books open.
	Book(ctx context.Context, lock Lock) (d.Book, error)
	Chart(ctx context.Context) (d.Chart, error)
}

// Setup opens the books and changes their accounts and funds.
type Setup interface {
	Shelf
	// OpenBook reports false when this key opened the books before, and ErrBooksOpen when another one did.
	OpenBook(ctx context.Context, b d.Book, c d.Chart, key string) (bool, error)
	SaveBook(ctx context.Context, b d.Book) error
	// AddAccount and AddFund return the ID the key was used for first, and whether this request added it.
	AddAccount(ctx context.Context, a d.Account, key string) (value.ID, bool, error)
	SaveAccount(ctx context.Context, a d.Account) error
	AccountUsed(ctx context.Context, id value.ID) (bool, error)
	AddFund(ctx context.Context, f d.Fund, key string) (value.ID, bool, error)
	SaveFund(ctx context.Context, f d.Fund) error
}

// EntryFilter selects entries between two days. An empty search finds all of them.
type EntryFilter struct {
	Search   string
	From, To value.Date
	Before   value.ID
	Limit    int
}

// AccountRow is one line of an entry on an account.
type AccountRow struct {
	Entry        value.ID
	Day          value.Date
	Number, Memo string
	Amount       value.Rupiah
}

// Journal records and reads entries.
type Journal interface {
	Shelf
	// Number gives the next number of the journal. It is lost with the transaction.
	Number(ctx context.Context, on value.Date) (string, error)
	Entries(ctx context.Context, f EntryFilter) ([]d.Entry, error)
	// Entry returns ErrNotFound for an unknown entry.
	Entry(ctx context.Context, id value.ID) (d.Entry, error)
	// Earlier finds what the key recorded before, or ErrNotFound.
	Earlier(ctx context.Context, by value.ID, key string) (d.Entry, error)
	HasOpening(ctx context.Context) (bool, error)
	AddEntry(ctx context.Context, e d.Entry, key string) error
	// Movements has a row per day and account up to to. Everything before from stands on the day before it.
	Movements(ctx context.Context, from, to value.Date) ([]d.Movement, error)
	AccountRows(ctx context.Context, account value.ID, from, to value.Date) ([]AccountRow, error)
}

// Budgets keeps the plan of each year.
type Budgets interface {
	Journal
	// Budget returns the empty draft of a year nobody planned.
	Budget(ctx context.Context, year int32) (d.Budget, error)
	SaveBudget(ctx context.Context, b d.Budget) error
}

// Store opens one transaction per use case.
type Store interface {
	Setup(ctx context.Context, write bool, fn func(Setup) error) error
	Journal(ctx context.Context, write bool, fn func(Journal) error) error
	Budgets(ctx context.Context, write bool, fn func(Budgets) error) error
}

type Service struct {
	School  School
	Units   Units
	Finance Finance
	Store   Store
}

// atVersion refuses a write from an old version.
func atVersion(current, read int32) error {
	if current != read {
		return &d.VersionError{Current: current}
	}
	return nil
}
