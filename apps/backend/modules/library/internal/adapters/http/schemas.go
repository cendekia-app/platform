package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

type LibraryBookForm struct {
	Title      string `json:"title" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Authors    string `json:"authors" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Publisher  string `json:"publisher" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Year       *int32 `json:"year,omitempty" minimum:"1" maximum:"2100" doc:"Absent when unknown."`
	ISBN       string `json:"isbn" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$"`
	CallNumber string `json:"callNumber" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Where the book stands."`
	Subject    string `json:"subject" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Lendable   bool   `json:"lendable" doc:"False for a book that is only read in the library."`
}

type LibraryCopiesForm struct {
	Codes []string `json:"codes,omitempty" maxItems:"100" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$" doc:"Codes that are on the books already."`
	Count *int32   `json:"count,omitempty" minimum:"1" maximum:"100" doc:"How many copies get a new code. Ignored with codes."`
}

type NewLibraryBook struct {
	LibraryBookForm
	Copies LibraryCopiesForm `json:"copies"`
}

type LibraryImportForm struct {
	Rows []NewLibraryBook `json:"rows" minItems:"1" maxItems:"500"`
}

type LibraryImportSkip struct {
	Row    int32   `json:"row" minimum:"0" maximum:"499" doc:"Place in the rows that were sent."`
	Reason string  `json:"reason" enum:"no-title,bad-code,code-taken,known" doc:"known: the title is there and the row brought no code."`
	Code   *string `json:"code,omitempty" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$" doc:"Set when only this copy was left out."`
}

type LibraryImport struct {
	Books   int32               `json:"books" minimum:"0" maximum:"500"`
	Copies  int32               `json:"copies" minimum:"0" maximum:"50000"`
	Skipped []LibraryImportSkip `json:"skipped" maxItems:"50500"`
}

type LibraryBookSummary struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	LibraryBookForm
	Copies  int32 `json:"copies" minimum:"0" maximum:"100000" doc:"Copies in service."`
	OnShelf int32 `json:"onShelf" minimum:"0" maximum:"100000" doc:"Copies in service that are not on loan."`
}

type LibraryBookPage struct {
	Items      []LibraryBookSummary `json:"items" maxItems:"100"`
	NextCursor *string              `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
	CanEdit    bool                 `json:"canEdit" doc:"The caller runs the library."`
}

type LibraryCopy struct {
	ID      value.ID    `json:"id" format:"uuid" maxLength:"36"`
	Code    string      `json:"code" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$"`
	State   string      `json:"state" enum:"available,lost,damaged,withdrawn"`
	DueOn   *value.Date `json:"dueOn,omitempty" format:"date" maxLength:"10" doc:"Present while the copy is on loan."`
	Version int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type LibraryBook struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	LibraryBookForm
	Copies  []LibraryCopy `json:"copies" maxItems:"1000" doc:"By code."`
	CanEdit bool          `json:"canEdit"`
	Version int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type LibraryCopyState struct {
	State string `json:"state" enum:"available,lost,damaged,withdrawn"`
}

type LendingAllowance struct {
	Books    int32 `json:"books" minimum:"1" maximum:"50" doc:"How many books one person may have."`
	Days     int32 `json:"days" minimum:"1" maximum:"365"`
	Renewals int32 `json:"renewals" minimum:"0" maximum:"10" doc:"How often a loan may be extended."`
}

type LendingRulesForm struct {
	Pupils LendingAllowance `json:"pupils"`
	Staff  LendingAllowance `json:"staff"`
}

type LendingRules struct {
	LendingRulesForm
	CanEdit bool  `json:"canEdit"`
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type LibraryChoice struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NIS  *string  `json:"nis,omitempty" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$" doc:"Pupils only."`
}

type LibraryPeople struct {
	Classes []LibraryChoice `json:"classes" maxItems:"500" doc:"The classes of this school year."`
	Pupils  []LibraryChoice `json:"pupils" maxItems:"500" doc:"Active pupils of the class asked for, by name."`
	Staff   []LibraryChoice `json:"staff" maxItems:"2000" doc:"Who works at the school today, by name."`
}

type LibraryBorrowerRef struct {
	Kind string   `json:"kind" enum:"student,staff"`
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type BorrowerLookup struct {
	Card     *string             `json:"card,omitempty" maxLength:"31" pattern:"^(CDK1:)?[A-Z2-7]{26}$" doc:"What a reader sees on a student card."`
	Borrower *LibraryBorrowerRef `json:"borrower,omitempty" doc:"Instead of a card."`
}

type LibraryReader struct {
	LibraryBorrowerRef
	Name      string `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the record is gone."`
	NIS       string `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for staff."`
	ClassName string `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for staff, and for a pupil without a class today."`
	Left      bool   `json:"left" doc:"No longer at the school."`
}

type LibraryLoan struct {
	ID         value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Reader     LibraryReader `json:"reader"`
	BookID     value.ID      `json:"bookId" format:"uuid" maxLength:"36"`
	Title      string        `json:"title" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Code       string        `json:"code" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$"`
	BorrowedOn value.Date    `json:"borrowedOn" format:"date" maxLength:"10"`
	DueOn      value.Date    `json:"dueOn" format:"date" maxLength:"10"`
	LateDays   int32         `json:"lateDays" minimum:"0" maximum:"100000"`
	Renewals   int32         `json:"renewals" minimum:"0" maximum:"10"`
	Version    int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type LibraryAccount struct {
	Reader    LibraryReader `json:"reader"`
	Loans     []LibraryLoan `json:"loans" maxItems:"200" doc:"First due first."`
	Room      int32         `json:"room" minimum:"0" maximum:"50" doc:"How many more books the rules allow."`
	Renewable []value.ID    `json:"renewable" maxItems:"200" format:"uuid" maxLength:"36" doc:"IDs of the loans that can be extended today."`
}

type LibraryLoanForm struct {
	Borrower LibraryBorrowerRef `json:"borrower"`
	Code     string             `json:"code" minLength:"1" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$" doc:"The code on the book."`
	DueOn    *value.Date        `json:"dueOn,omitempty" format:"date" maxLength:"10" doc:"Absent for the day that follows from the rules."`
	Anyway   bool               `json:"anyway" doc:"Lend in spite of the limit or a late book. The audit trail says so."`
}

type LibraryReturnForm struct {
	Code string `json:"code" minLength:"1" maxLength:"32" pattern:"^[^\\x00-\\x1f]*$" doc:"The code on the book."`
}

type LibraryLoanPage struct {
	Items      []LibraryLoan `json:"items" maxItems:"100" doc:"First due first."`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
	Out        int32         `json:"out" minimum:"0" maximum:"1000000" doc:"All books on loan in the school."`
	Late       int32         `json:"late" minimum:"0" maximum:"1000000" doc:"Those of them that are late."`
}

func each[A, B any](in []A, turn func(A) B) []B {
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = turn(a)
	}
	return out
}

func (f LibraryBookForm) book() domain.Book {
	b := domain.Book{Title: f.Title, Authors: f.Authors, Publisher: f.Publisher, ISBN: f.ISBN, CallNumber: f.CallNumber, Subject: f.Subject, Lendable: f.Lendable}
	if f.Year != nil {
		b.Year = *f.Year
	}
	return b
}

func (f LibraryCopiesForm) copies() application.NewCopies {
	out := application.NewCopies{Codes: f.Codes}
	if f.Count != nil {
		out.Count = *f.Count
	}
	return out
}

func bookForm(b domain.Book) LibraryBookForm {
	f := LibraryBookForm{Title: b.Title, Authors: b.Authors, Publisher: b.Publisher, ISBN: b.ISBN, CallNumber: b.CallNumber, Subject: b.Subject, Lendable: b.Lendable}
	if b.Year > 0 {
		f.Year = &b.Year
	}
	return f
}

func bookPage(p application.BookPage) LibraryBookPage {
	out := LibraryBookPage{CanEdit: p.CanEdit, Items: each(p.Items, func(b application.Shelf) LibraryBookSummary {
		return LibraryBookSummary{ID: b.ID, LibraryBookForm: bookForm(b.Book), Copies: b.Copies, OnShelf: b.OnShelf}
	})}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func bookBody(b application.BookDetail) LibraryBook {
	return LibraryBook{ID: b.ID, LibraryBookForm: bookForm(b.Book), CanEdit: b.CanEdit, Version: b.Version, Copies: each(b.Copies, func(c application.CopyState) LibraryCopy {
		out := LibraryCopy{ID: c.ID, Code: c.Code, State: c.State, Version: c.Version}
		if !c.DueOn.IsZero() {
			out.DueOn = &c.DueOn
		}
		return out
	})}
}

func importBody(in application.Imported) LibraryImport {
	return LibraryImport{Books: in.Books, Copies: in.Copies, Skipped: each(in.Skipped, func(s application.Skipped) LibraryImportSkip {
		out := LibraryImportSkip{Row: s.Row, Reason: s.Reason}
		if s.Code != "" {
			out.Code = &s.Code
		}
		return out
	})}
}

func (a LendingAllowance) allowance() domain.Allowance {
	return domain.Allowance{Books: a.Books, Days: a.Days, Renewals: a.Renewals}
}

func rulesBody(r application.RulesView) LendingRules {
	show := func(a domain.Allowance) LendingAllowance {
		return LendingAllowance{Books: a.Books, Days: a.Days, Renewals: a.Renewals}
	}
	return LendingRules{LendingRulesForm: LendingRulesForm{Pupils: show(r.Pupils), Staff: show(r.Staff)}, CanEdit: r.CanEdit, Version: r.Version}
}

func peopleBody(p application.Directory) LibraryPeople {
	return LibraryPeople{
		Classes: each(p.Classes, func(c application.Class) LibraryChoice { return LibraryChoice{ID: c.ID, Name: c.Name} }),
		Pupils:  each(p.Pupils, func(s application.Pupil) LibraryChoice { return LibraryChoice{ID: s.ID, Name: s.Name, NIS: &s.NIS} }),
		Staff:   each(p.Staff, func(s application.Colleague) LibraryChoice { return LibraryChoice{ID: s.ID, Name: s.Name} }),
	}
}

const staffKind = "staff"

func (r LibraryBorrowerRef) borrower() domain.Borrower {
	if r.Kind == staffKind {
		return domain.Borrower{Staff: r.ID}
	}
	return domain.Borrower{Student: r.ID}
}

func readerBody(r application.Reader) LibraryReader {
	ref := LibraryBorrowerRef{Kind: "student", ID: r.Student}
	if r.Staff != (value.ID{}) {
		ref = LibraryBorrowerRef{Kind: staffKind, ID: r.Staff}
	}
	return LibraryReader{LibraryBorrowerRef: ref, Name: r.Name, NIS: r.NIS, ClassName: r.Class, Left: r.Left}
}

func loanBody(l application.LoanView) LibraryLoan {
	return LibraryLoan{ID: l.ID, Reader: readerBody(l.Reader), BookID: l.Book, Title: l.Title, Code: l.Code, BorrowedOn: l.BorrowedOn, DueOn: l.DueOn, LateDays: l.LateDays, Renewals: l.Renewals, Version: l.Version}
}

func accountBody(a application.Account) LibraryAccount {
	return LibraryAccount{Reader: readerBody(a.Reader), Loans: each(a.Loans, loanBody), Room: a.Room, Renewable: a.Renewable}
}

func loanPage(p application.LoanPage) LibraryLoanPage {
	out := LibraryLoanPage{Items: each(p.Items, loanBody), Out: p.Total.Out, Late: p.Total.Late}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}
