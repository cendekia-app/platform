// Package http binds the library to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
)

// Handler serves the library. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

// LibraryPage is where a list goes on. Huma reads the fields of an embedded struct only when it is exported.
type LibraryPage struct {
	Limit  int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
	Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
}

type BookPath struct {
	ID value.ID `path:"bookId" format:"uuid" maxLength:"36" doc:"Title ID."`
}

type (
	listBooksInput struct {
		Text string `query:"q" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Part of a title, author, ISBN or call number, or the whole code of a copy."`
		LibraryPage
	}
	addBookInput struct {
		app.OnceKey
		Body NewLibraryBook
	}
	importInput   struct{ Body LibraryImportForm }
	saveBookInput struct {
		BookPath
		app.ReadVersion
		Body LibraryBookForm
	}
	addCopiesInput struct {
		BookPath
		app.ReadVersion
		Body LibraryCopiesForm
	}
	saveCopyInput struct {
		ID value.ID `path:"copyId" format:"uuid" maxLength:"36" doc:"Copy ID."`
		app.ReadVersion
		Body LibraryCopyState
	}
	saveRulesInput struct {
		app.ReadVersion
		Body LendingRulesForm
	}
	peopleInput struct {
		Class value.ID `query:"classId" format:"uuid" maxLength:"36" doc:"Also list the pupils of this class."`
	}
	lookupInput    struct{ Body BorrowerLookup }
	listLoansInput struct {
		Late  bool     `query:"late" doc:"Only books past their due date."`
		Class value.ID `query:"classId" format:"uuid" maxLength:"36" doc:"Only pupils of this class today."`
		Staff bool     `query:"staff" doc:"Only staff."`
		LibraryPage
	}
	lendInput struct {
		app.OnceKey
		Body LibraryLoanForm
	}
	returnInput struct{ Body LibraryReturnForm }
	renewInput  struct {
		ID value.ID `path:"loanId" format:"uuid" maxLength:"36" doc:"Loan ID."`
		app.ReadVersion
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "library", Title: "Cendekia Library API", Description: "The catalogue of the school library, its loans and its late books.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "library", Description: "School library."}}, Contracts: h.contracts}
}

const (
	reads   = "Problems: library-off, library-unavailable"
	desk    = reads + ", library-librarians-only"
	writes  = desk + ", library-no-staff-record"
	changes = writes + ", version-conflict"
	oneBook = "/books/{bookId}"
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.catalogueContracts(c)
	h.ruleContracts(c)
	h.loanContracts(c)
}

func (h Handler) catalogueContracts(c app.Contracts) {
	app.Handle[listBooksInput, app.PrivateBody[LibraryBookPage]](c, "unit", "library.book.read", huma.Operation{
		OperationID: "listBooks", Method: "GET", Path: "/books", Summary: "Search the catalogue", Description: "By title. " + reads + ".",
	}, h.listBooks)
	app.Handle[addBookInput, app.CreatedBody[LibraryBook]](c, "unit", "library.book.update", huma.Operation{
		OperationID: "createBook", Method: "POST", Path: "/books", Summary: "Add a title with its copies", DefaultStatus: 201, RequestBody: form("The title and its first copies."),
		Description: writes + ", library-code-taken, idempotency-key-reused.", Errors: []int{409},
	}, h.addBook)
	app.Handle[importInput, app.PrivateBody[LibraryImport]](c, "unit", "library.book.update", huma.Operation{
		OperationID: "importBooks", Method: "POST", Path: "/books/imports", Summary: "Bring in a table of titles", RequestBody: form("The rows of the table."),
		Description: "Adds what is new and names what it left out. A title that is there gets only copies with new codes, so a retry adds nothing twice. " + writes + ".", Errors: []int{409},
	}, h.importBooks)
	app.Handle[BookPath, app.PrivateBody[LibraryBook]](c, "unit", "library.book.read", huma.Operation{
		OperationID: "getBook", Method: "GET", Path: oneBook, Summary: "Read a title with its copies", Description: "Says when a copy is due, never who has it. " + reads + ".",
	}, h.getBook)
	app.Handle[saveBookInput, app.PrivateBody[LibraryBook]](c, "unit", "library.book.update", huma.Operation{
		OperationID: "updateBook", Method: "PUT", Path: oneBook, Summary: "Change a title", RequestBody: form("The whole title."),
		Description: "Its copies stay. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveBook)
	app.Handle[addCopiesInput, app.PrivateBody[LibraryBook]](c, "unit", "library.book.update", huma.Operation{
		OperationID: "addBookCopies", Method: "POST", Path: oneBook + "/copies", Summary: "Add copies", RequestBody: form("Codes on the books, or how many new ones."),
		Description: changes + ", library-code-taken.", Errors: []int{409, 412, 428},
	}, h.addCopies)
	app.Handle[saveCopyInput, app.PrivateBody[LibraryBook]](c, "unit", "library.book.update", huma.Operation{
		OperationID: "updateBookCopy", Method: "PUT", Path: "/copies/{copyId}", Summary: "Put a copy in or out of service", RequestBody: form("The state."),
		Description: "A copy on loan can only be reported lost, which ends the loan. " + changes + ", library-copy-out.", Errors: []int{409, 412, 428},
	}, h.saveCopy)
}

func (h Handler) ruleContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[LendingRules]](c, "unit", "library.book.read", huma.Operation{
		OperationID: "getLendingRules", Method: "GET", Path: "/lending-rules", Summary: "Read the lending rules", Description: reads + ".",
	}, h.getRules)
	app.Handle[saveRulesInput, app.PrivateBody[LendingRules]](c, "unit", "library.rules.update", huma.Operation{
		OperationID: "saveLendingRules", Method: "PUT", Path: "/lending-rules", Summary: "Save the lending rules", RequestBody: form("Rules for pupils and staff."),
		Description: "Loans that exist keep their due date. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveRules)
}

func (h Handler) loanContracts(c app.Contracts) {
	app.Handle[peopleInput, app.PrivateBody[LibraryPeople]](c, "unit", "library.loan.read", huma.Operation{
		OperationID: "listLibraryPeople", Method: "GET", Path: "/people", Summary: "Find a borrower without a card", Description: "Classes, the pupils of one class, and staff. " + desk + ".",
	}, h.people)
	app.Handle[lookupInput, app.PrivateBody[LibraryAccount]](c, "unit", "library.loan.read", huma.Operation{
		OperationID: "findBorrower", Method: "POST", Path: "/borrower-lookups", Summary: "Open a borrower", RequestBody: form("A card, or who they are."),
		Description: "The books they have now. The code of a card never enters an address. " + desk + ", library-card-unknown, library-card-blocked, not-found.", Errors: []int{404, 409},
	}, h.findBorrower)
	app.Handle[listLoansInput, app.PrivateBody[LibraryLoanPage]](c, "unit", "library.loan.read", huma.Operation{
		OperationID: "listLoans", Method: "GET", Path: "/loans", Summary: "List books on loan", Description: "Those that are out now, never past loans. " + desk + ".",
	}, h.listLoans)
	app.Handle[lendInput, app.CreatedBody[LibraryAccount]](c, "unit", "library.loan.update", huma.Operation{
		OperationID: "lendBook", Method: "POST", Path: "/loans", Summary: "Lend a copy", DefaultStatus: 201, RequestBody: form("Who takes which copy."),
		Description: "Answers with the borrower's account. " + writes + ", library-borrower-left, library-copy-unknown, library-copy-out, library-not-lendable, library-limit, library-borrower-late, idempotency-key-reused.", Errors: []int{404, 409},
	}, h.lend)
	app.Handle[returnInput, app.PrivateBody[LibraryLoan]](c, "unit", "library.loan.update", huma.Operation{
		OperationID: "returnBook", Method: "POST", Path: "/returns", Summary: "Take a copy back", RequestBody: form("The copy."),
		Description: "Whoever brings it. A second try finds no loan and changes nothing. " + writes + ", library-copy-unknown, library-not-out.", Errors: []int{404, 409},
	}, h.takeBack)
	app.Handle[renewInput, app.PrivateBody[LibraryLoan]](c, "unit", "library.loan.update", huma.Operation{
		OperationID: "renewLoan", Method: "POST", Path: "/loans/{loanId}/renewals", Summary: "Extend a loan",
		Description: "By the days of the rules, from today. " + changes + ", library-no-renewal, not-found.", Errors: []int{409, 412, 428},
	}, h.renew)
}
