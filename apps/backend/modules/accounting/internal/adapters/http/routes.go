// Package http binds the books to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
)

// Handler serves the books. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type AccountPath struct {
	ID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"Account ID."`
}
type FundPath struct {
	ID value.ID `path:"fundId" format:"uuid" maxLength:"36" doc:"Fund ID."`
}
type EntryPath struct {
	ID value.ID `path:"entryId" format:"uuid" maxLength:"36" doc:"Entry ID."`
}
type TransferPath struct {
	ID value.ID `path:"transferId" format:"uuid" maxLength:"36" doc:"Transfer ID."`
}
type ContributionPath struct {
	ID value.ID `path:"contributionId" format:"uuid" maxLength:"36" doc:"Contribution ID."`
}
type YearPath struct {
	Year int32 `path:"year" minimum:"2000" maximum:"9998" doc:"Calendar year in which the year of the books starts."`
}

// Between is a period inside one year of the books. Huma reads the fields of an embedded struct only when it is exported.
type Between struct {
	From value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"First day."`
	To   value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Last day."`
}

type (
	foundationInput struct {
		FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are added up."`
		Between
	}
	openBooksInput struct {
		app.OnceKey
		Body BooksForm
	}
	addAccountInput struct {
		app.OnceKey
		Body BookAccountForm
	}
	saveAccountInput struct {
		AccountPath
		app.ReadVersion
		Body BookAccountForm
	}
	addFundInput struct {
		app.OnceKey
		Body BookFundForm
	}
	saveFundInput struct {
		FundPath
		app.ReadVersion
		Body BookFundChange
	}
	listEntriesInput struct {
		Between
		Search string   `query:"q" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Part of the number, the description or the proof."`
		Limit  int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addEntryInput struct {
		app.OnceKey
		Body BookEntryForm
	}
	reverseEntryInput struct {
		EntryPath
		app.OnceKey
		Body BookReason
	}
	ledgerInput struct {
		AccountPath
		Between
	}
	closeMonthInput struct {
		app.ReadVersion
		Body MonthToClose
	}
	reopenMonthInput struct {
		app.ReadVersion
		Body BookReason
	}
	saveBudgetInput struct {
		YearPath
		app.ReadVersion
		Body BudgetForm
	}
	listTransfersInput struct {
		Waiting bool     `query:"waiting" doc:"Only those the unit has to act on: received money to confirm and transfers that were refused."`
		Limit   int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor  value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	sendTransferInput struct {
		app.OnceKey
		Body UnitTransferForm
	}
	receiveTransferInput struct {
		TransferPath
		app.ReadVersion
		Body UnitTransferReceipt
	}
	answerTransferInput struct {
		TransferPath
		app.ReadVersion
		Body BookReason
	}
	addContributionInput struct {
		app.OnceKey
		Body ContributionForm
	}
	endContributionInput struct {
		ContributionPath
		app.ReadVersion
		Body ContributionEnd
	}
	moveBudgetInput struct {
		YearPath
		app.ReadVersion
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "accounting", Title: "Cendekia Accounting API", Description: "The books of a school: accounts, journal, months, statements and budget.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "accounting", Description: "School accounting."}}, Contracts: h.contracts}
}

const (
	off     = "Problems: accounting-off, accounting-unavailable"
	reads   = off + ", books-missing"
	periods = reads + ", period-invalid"
	creates = reads + ", idempotency-key-reused"
	changes = reads + ", version-conflict"

	readGroup     = "accounting.foundation_report.read"
	readBooks     = "accounting.book.read"
	writeBooks    = "accounting.book.update"
	recordEntry   = "accounting.entry.create"
	closeMonth    = "accounting.month.close"
	reopenMonth   = "accounting.month.reopen"
	planBudget    = "accounting.budget.update"
	approveBudget = "accounting.budget.approve"

	oneBudget = "/budgets/{year}"
)

var (
	conflict  = []int{409}
	conflicts = []int{409, 412, 428}
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.bookContracts(c)
	h.entryContracts(c)
	h.reportContracts(c)
	h.transferContracts(c)
}

func (h Handler) bookContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[Books]](c, "unit", readBooks, huma.Operation{
		OperationID: "getBooks", Method: "GET", Path: "/books", Summary: "Read the calendar, accounts and funds", Description: "Before the books open there is no calendar and no account. " + off + ".",
	}, h.books)
	app.Handle[openBooksInput, app.CreatedBody[Books]](c, "unit", writeBooks, huma.Operation{
		OperationID: "openBooks", Method: "POST", Path: "/books", Summary: "Open the books", DefaultStatus: 201, RequestBody: form("When the books begin."), Errors: conflict,
		Description: "Creates the default accounts and the funds Umum and BOS. " + off + ", books-open.",
	}, h.openBooks)
	app.Handle[addAccountInput, app.CreatedBody[BookAccount]](c, "unit", writeBooks, huma.Operation{
		OperationID: "createBookAccount", Method: "POST", Path: "/accounts", Summary: "Add an account", DefaultStatus: 201, RequestBody: form("The whole account."), Errors: conflict,
		Description: creates + ", account-code-taken.",
	}, h.addAccount)
	app.Handle[saveAccountInput, app.PrivateBody[BookAccount]](c, "unit", writeBooks, huma.Operation{
		OperationID: "updateBookAccount", Method: "PUT", Path: "/accounts/{accountId}", Summary: "Change or archive an account", RequestBody: form("The whole account."), Errors: conflicts,
		Description: "An account keeps its kind once an entry names it. " + changes + ", account-code-taken, account-in-use.",
	}, h.saveAccount)
	app.Handle[addFundInput, app.CreatedBody[BookFund]](c, "unit", writeBooks, huma.Operation{
		OperationID: "createBookFund", Method: "POST", Path: "/funds", Summary: "Add a fund", DefaultStatus: 201, RequestBody: form("The whole fund."), Errors: conflict,
		Description: creates + ", fund-name-taken.",
	}, h.addFund)
	app.Handle[saveFundInput, app.PrivateBody[BookFund]](c, "unit", writeBooks, huma.Operation{
		OperationID: "updateBookFund", Method: "PUT", Path: "/funds/{fundId}", Summary: "Rename or archive a fund", RequestBody: form("Its name and whether it is still used."), Errors: conflicts,
		Description: changes + ", fund-name-taken.",
	}, h.saveFund)
	app.Handle[closeMonthInput, app.PrivateBody[BookCalendar]](c, "unit", closeMonth, huma.Operation{
		OperationID: "closeBookMonth", Method: "POST", Path: "/closes", Summary: "Close a month", DefaultStatus: 200, RequestBody: form("The month."), Errors: conflicts,
		Description: "Months close in order, after they ended and after finance locked every day it posted on. " + changes + ", month-closed, month-not-ended, finance-day-open.",
	}, h.closeMonth)
	app.Handle[reopenMonthInput, app.PrivateBody[BookCalendar]](c, "unit", reopenMonth, huma.Operation{
		OperationID: "reopenBookMonth", Method: "POST", Path: "/closes/reopen", Summary: "Open the last closed month again", DefaultStatus: 200, RequestBody: form("Why."), Errors: conflicts,
		Description: changes + ", month-open.",
	}, h.reopenMonth)
}

func (h Handler) entryContracts(c app.Contracts) {
	app.Handle[listEntriesInput, app.PrivateBody[BookEntryList]](c, "unit", readBooks, huma.Operation{
		OperationID: "listJournalEntries", Method: "GET", Path: "/entries", Summary: "List entries of the school", Description: "Newest first. The opening balance stands on the day before the books. " + reads + ".",
	}, h.entries)
	app.Handle[addEntryInput, app.CreatedBody[BookEntry]](c, "unit", recordEntry, huma.Operation{
		OperationID: "createJournalEntry", Method: "POST", Path: "/entries", Summary: "Record an entry", DefaultStatus: 201, RequestBody: form("The whole entry."), Errors: conflict,
		Description: "It gets the next number of the journal and never changes. " + creates + ", entry-unbalanced, month-closed, opening-exists.",
	}, h.addEntry)
	app.Handle[reverseEntryInput, app.CreatedBody[BookEntry]](c, "unit", recordEntry, huma.Operation{
		OperationID: "reverseJournalEntry", Method: "POST", Path: "/entries/{entryId}/reverse", Summary: "Cancel an entry", DefaultStatus: 201, RequestBody: form("Why."), Errors: conflict,
		Description: "Adds its mirror, on the same day or today when that month is closed. " + creates + ", entry-reversed, entry-of-transfer, month-closed.",
	}, h.reverseEntry)
	app.Handle[Between, app.PrivateBody[FinanceJournal]](c, "unit", readBooks, huma.Operation{
		OperationID: "listFinanceJournal", Method: "GET", Path: "/finance-entries", Summary: "List what finance posted", Description: "One entry per day and kind of transaction, read from finance. " + periods + ".",
	}, h.financeEntries)
	app.Handle[ledgerInput, app.PrivateBody[AccountLedger]](c, "unit", readBooks, huma.Operation{
		OperationID: "getBookLedger", Method: "GET", Path: "/accounts/{accountId}/ledger", Summary: "Read an account", Description: "The balance before, every entry and day of finance, and the balance after each. " + periods + ".",
	}, h.ledger)
}

func (h Handler) reportContracts(c app.Contracts) {
	app.Handle[Between, app.PrivateBody[FinancialStatements]](c, "unit", readBooks, huma.Operation{
		OperationID: "getFinancialStatements", Method: "GET", Path: "/statements", Summary: "Prepare the statements of a period", Description: "Financial position, activities, net assets and cash flows, worked out from the entries. " + periods + ".",
	}, h.statements)
	app.Handle[foundationInput, app.PrivateBody[FoundationStatements]](c, "foundation", readGroup, huma.Operation{
		OperationID: "getFoundationStatements", Method: "GET", Path: "/foundation/statements", Summary: "Add up the statements of a foundation", Description: "Each unit beside the total, without what they paid each other. Problems: period-invalid, accounting-unavailable.",
	}, h.foundation)
	app.Handle[YearPath, app.PrivateBody[BookBudget]](c, "unit", readBooks, huma.Operation{
		OperationID: "getBookBudget", Method: "GET", Path: oneBudget, Summary: "Compare a budget with the entries", Description: "A year nobody planned is an empty draft at version 1. " + periods + ".",
	}, h.budget)
	app.Handle[saveBudgetInput, app.PrivateBody[BookBudget]](c, "unit", planBudget, huma.Operation{
		OperationID: "updateBookBudget", Method: "PUT", Path: oneBudget, Summary: "Plan a year", RequestBody: form("Every planned amount."), Errors: conflicts, Description: changes + ", period-invalid, budget-approved.",
	}, h.saveBudget)
	app.Handle[moveBudgetInput, app.PrivateBody[BookBudget]](c, "unit", approveBudget, huma.Operation{
		OperationID: "approveBookBudget", Method: "POST", Path: oneBudget + "/approve", Summary: "Approve a budget", DefaultStatus: 200, Errors: conflicts, Description: changes + ", period-invalid, budget-approved.",
	}, h.approveBudget)
	app.Handle[moveBudgetInput, app.PrivateBody[BookBudget]](c, "unit", approveBudget, huma.Operation{
		OperationID: "reopenBookBudget", Method: "POST", Path: oneBudget + "/reopen", Summary: "Let the treasurer change an approved budget", DefaultStatus: 200, Errors: conflicts, Description: changes + ", period-invalid, budget-draft.",
	}, h.reopenBudget)
}

func (h Handler) transferContracts(c app.Contracts) {
	app.Handle[listTransfersInput, app.PrivateBody[UnitTransferList]](c, "unit", readBooks, huma.Operation{
		OperationID: "listUnitTransfers", Method: "GET", Path: "/transfers", Summary: "List money sent to and received from units of the foundation", Description: "Newest first. " + off + ".",
	}, h.transfers)
	app.Handle[sendTransferInput, app.CreatedBody[UnitTransfer]](c, "unit", recordEntry, huma.Operation{
		OperationID: "sendUnitTransfer", Method: "POST", Path: "/transfers", Summary: "Record money sent to another unit", DefaultStatus: 201, RequestBody: form("The transfer and the account it left."), Errors: conflict,
		Description: "Adds the entry of the sender. The receiver confirms it for their own books. " + creates + ", month-closed, unit-account-missing.",
	}, h.sendTransfer)
	app.Handle[receiveTransferInput, app.PrivateBody[UnitTransfer]](c, "unit", recordEntry, huma.Operation{
		OperationID: "receiveUnitTransfer", Method: "POST", Path: "/transfers/{transferId}/receive", Summary: "Confirm that the money came", DefaultStatus: 200, RequestBody: form("The day and the account it came to."), Errors: conflicts,
		Description: "Adds the entry of the receiver. " + changes + ", transfer-moved, month-closed, unit-account-missing.",
	}, h.receiveTransfer)
	app.Handle[answerTransferInput, app.PrivateBody[UnitTransfer]](c, "unit", recordEntry, huma.Operation{
		OperationID: "refuseUnitTransfer", Method: "POST", Path: "/transfers/{transferId}/refuse", Summary: "Say that the money did not come", DefaultStatus: 200, RequestBody: form("Why."), Errors: conflicts,
		Description: "The sender then cancels the transfer. " + changes + ", transfer-moved.",
	}, h.refuseTransfer)
	app.Handle[answerTransferInput, app.PrivateBody[UnitTransfer]](c, "unit", recordEntry, huma.Operation{
		OperationID: "takeBackUnitTransfer", Method: "POST", Path: "/transfers/{transferId}/take-back", Summary: "Undo what this unit did", DefaultStatus: 200, RequestBody: form("Why."), Errors: conflicts,
		Description: "The sender cancels a transfer that is not received. The receiver takes back an answer. The entry of the unit gets its mirror. " + changes + ", transfer-moved, month-closed.",
	}, h.takeBackTransfer)
	app.Handle[struct{}, app.PrivateBody[ContributionList]](c, "unit", readBooks, huma.Operation{
		OperationID: "listContributions", Method: "GET", Path: "/contributions", Summary: "List monthly contributions to the foundation", Description: "What a school pays, or what the office asks, with the last twelve months. " + off + ".",
	}, h.contributions)
	app.Handle[addContributionInput, app.CreatedBody[Contribution]](c, "unit", writeBooks, huma.Operation{
		OperationID: "createContribution", Method: "POST", Path: "/contributions", Summary: "Ask a school for a monthly contribution", DefaultStatus: 201, RequestBody: form("A fixed amount or a share of fees received."), Errors: conflict,
		Description: "Only the office of a foundation asks. " + off + ", idempotency-key-reused, office-only.",
	}, h.addContribution)
	app.Handle[endContributionInput, app.PrivateBody[Contribution]](c, "unit", writeBooks, huma.Operation{
		OperationID: "endContribution", Method: "POST", Path: "/contributions/{contributionId}/end", Summary: "Stop a contribution after a month", DefaultStatus: 200, RequestBody: form("The last month."), Errors: conflicts,
		Description: "The month before the first one takes the request back. " + off + ", version-conflict, office-only.",
	}, h.endContribution)
}
