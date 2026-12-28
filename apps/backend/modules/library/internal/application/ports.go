// Package application keeps the catalogue, lends books and knows which are late.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Submission identifies the original request even after edits to a book or renewals of a loan.
type Submission struct {
	Key    string
	Digest []byte
}

func submission(key string, values ...any) (Submission, error) {
	raw, err := json.Marshal(values)
	if err != nil {
		return Submission{}, fmt.Errorf("encode library request: %w", err)
	}
	sum := sha256.Sum256(raw)
	return Submission{Key: key, Digest: sum[:]}, nil
}

// Permissions the service checks for reach.
const (
	writeBooks = "library.book.update"
	writeRules = "library.rules.update"
	readLoans  = "library.loan.read"
	writeLoans = "library.loan.update"
)

// Person is the signed-in caller. Librarian is the position of that name.
type Person struct {
	roster.Caller
	Librarian bool
	Today     value.Date
}

// runs tells whether the person works at the library desk.
func (p Person) runs() bool { return p.All || p.Librarian }

type Pupil = roster.Pupil

type Class struct {
	ID   value.ID
	Name string
}

// Colleague is a member of staff who works in the unit.
type Colleague struct {
	ID   value.ID
	Name string
}

// Card is what an identity card says: whose it is, and whether it was blocked.
type Card struct {
	Student value.ID
	Blocked bool
}

// School is what the library asks of the modules that own people, classes and cards.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use the library.
	Caller(ctx context.Context, permission string) (Person, error)
	// Card returns ErrCardUnknown for a code that belongs to no pupil of the unit.
	Card(ctx context.Context, code string) (Card, error)
	// Classes lists the classes of the current school year, none between years.
	Classes(ctx context.Context, on value.Date) ([]Class, error)
	// Placements tells the class of every placed pupil on a day.
	Placements(ctx context.Context, on value.Date) (map[value.ID]Class, error)
	PupilsByID(ctx context.Context, ids []value.ID) (map[value.ID]Pupil, error)
	// Pupils lists a class by name.
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Pupil, error)
	// Colleagues lists who works in the unit on a day, by name.
	Colleagues(ctx context.Context, on value.Date) ([]Colleague, error)
	// StaffNames leaves out who has no record in the unit.
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
}

// Change is one audited write. It never carries a name, a title or a code.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Trail interface {
	Record(ctx context.Context, c Change) error
}

// Shelf is a title with how many of its copies are in service and how many of those are not on loan.
type Shelf struct {
	d.Book
	Copies, OnShelf int32
}

// CopyState is a copy and, while it is on loan, the day it is due.
type CopyState struct {
	d.Copy
	DueOn value.Date
}

// BookFilter selects titles. After is the last title of the page before.
type BookFilter struct {
	Text  string
	After value.ID
	Limit int
}

type Catalogue interface {
	Trail
	Books(ctx context.Context, f BookFilter) ([]Shelf, error)
	Book(ctx context.Context, id value.ID, lock bool) (d.Book, error)
	Copies(ctx context.Context, book value.ID) ([]CopyState, error)
	// AddBook returns the ID the key was used for first, and whether this request added it.
	AddBook(ctx context.Context, b d.Book, by value.ID, request Submission) (value.ID, bool, error)
	SaveBook(ctx context.Context, b d.Book) error
	// Alike finds a title with the same name, authors and ISBN, or ErrNotFound.
	Alike(ctx context.Context, b d.Book) (d.Book, error)
	// TakenCodes answers which of the codes are on a copy already.
	TakenCodes(ctx context.Context, codes []string) (map[string]bool, error)
	// NextCodes gives new codes, one writer at a time.
	NextCodes(ctx context.Context, count int32) ([]string, error)
	// AddCopies returns ErrCodeTaken when a code is on a copy already.
	AddCopies(ctx context.Context, book value.ID, codes []string) error
	Copy(ctx context.Context, id value.ID) (d.Copy, error)
	SaveCopy(ctx context.Context, c d.Copy) error
	// OpenLoan is the loan of a copy that is out, or ErrNotFound.
	OpenLoan(ctx context.Context, copy value.ID) (d.Loan, error)
	SaveLoan(ctx context.Context, l d.Loan) error
}

// Lent is a loan with what lies on the desk.
type Lent struct {
	d.Loan
	Title, Code string
}

// LoanFilter selects open loans. LateOn, when set, keeps only those due before that day.
type LoanFilter struct {
	LateOn    value.Date
	Students  []value.ID // nil for everybody
	OnlyStaff bool
	After     value.ID
	Limit     int
}

type Lending interface {
	Trail
	Rules(ctx context.Context, lock bool) (d.Rules, error)
	SaveRules(ctx context.Context, r d.Rules) error
	// CopyByCode locks the copy, and returns ErrCopyUnknown for a code on no copy.
	CopyByCode(ctx context.Context, code string) (d.Copy, error)
	Book(ctx context.Context, id value.ID, lock bool) (d.Book, error)
	OpenLoan(ctx context.Context, copy value.ID) (d.Loan, error)
	// OpenLoans lists what a borrower has. With lock no other loan to them starts until this transaction ends.
	OpenLoans(ctx context.Context, b d.Borrower, lock bool) ([]Lent, error)
	Loans(ctx context.Context, f LoanFilter) ([]Lent, error)
	// CountLoans answers how many books are out, and how many of them are due before the day.
	CountLoans(ctx context.Context, on value.Date) (d.Standing, error)
	Loan(ctx context.Context, id value.ID) (Lent, error)
	// LoanRecorded serializes retries and refuses a different request on the same key.
	LoanRecorded(ctx context.Context, by value.ID, request Submission) (bool, error)
	// AddLoan returns ErrCopyOut when another desk lent the copy first.
	AddLoan(ctx context.Context, l d.Loan, request Submission) error
	SaveLoan(ctx context.Context, l d.Loan) error
}

// Store opens one transaction in the caller's unit. A write needs the audit trail.
type Store interface {
	Catalogue(ctx context.Context, write bool, fn func(Catalogue) error) error
	Lending(ctx context.Context, write bool, fn func(Lending) error) error
}

type Service struct {
	School School
	Store  Store
}

// librarian is a caller who works at the desk. A write also needs a staff record, because each names who did it.
func (s *Service) librarian(ctx context.Context, permission string) (Person, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return me, err
	}
	if !me.runs() {
		return me, d.ErrLibrariansOnly
	}
	if permission != readLoans && me.Staff == (value.ID{}) {
		return me, d.ErrNoStaff
	}
	return me, nil
}
