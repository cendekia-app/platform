package http

import (
	"context"
	"errors"
	nethttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// SavingsAccount is one student's savings account.
type SavingsAccount struct {
	ID            value.ID            `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	StudentID     value.ID            `json:"studentId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"`
	Balance       int64               `json:"balance" minimum:"0" maximum:"1000000000000" example:"250000" doc:"Saldo dalam rupiah"`
	PendingAmount *value.Rupiah       `json:"pendingAmount,omitempty" minimum:"0" maximum:"1000000000000" nullable:"false" doc:"Deposits awaiting handover, excluded from the balance."`
	StudentName   *string             `json:"studentName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" example:"Ahmad Fauzi"`
	ClassGroupID  *value.ID           `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Class group on the open day." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77"`
	Status        *string             `json:"status,omitempty" enum:"active,frozen,closed" nullable:"false" example:"active"`
	FrozenReason  *string             `json:"frozenReason,omitempty" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" example:"Kartu hilang dan diminta dibekukan sementara"`
	OpenedOn      *value.Date         `json:"openedOn,omitempty" format:"date" maxLength:"10" nullable:"false" example:"2027-01-11"`
	ClosedOn      *value.Date         `json:"closedOn,omitempty" format:"date" maxLength:"10" nullable:"false" example:"2027-06-30"`
	Card          *SavingsCardSummary `json:"card,omitempty" nullable:"false" doc:"Present when cardCode matched or an active card exists."`
	Version       *int32              `json:"version,omitempty" format:"int32" minimum:"1" maximum:"2147483647" nullable:"false" example:"1"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (SavingsAccount) SchemaDescription() string {
	return "One student's savings account and its balance in rupiah."
}

// SavingsAccountStatus is an account after a status change: freeze, unfreeze
// or close always answer with the new status and the version for the next
// If-Match.
type SavingsAccountStatus struct {
	ID           value.ID    `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Status       string      `json:"status" enum:"active,frozen,closed" example:"frozen"`
	FrozenReason *string     `json:"frozenReason,omitempty" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"Present while the account is frozen." example:"Kartu hilang dan diminta dibekukan sementara"`
	ClosedOn     *value.Date `json:"closedOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Present once the account is closed." example:"2027-06-30"`
	Version      int32       `json:"version" format:"int32" minimum:"1" maximum:"2147483647" example:"2"`
}

// SchemaDescription describes SavingsAccountStatus in the OpenAPI document.
func (SavingsAccountStatus) SchemaDescription() string {
	return "A savings account's status and version after a freeze, unfreeze or close."
}

// SavingsAccountList is a cursor-paginated page of savings accounts.
type SavingsAccountList struct {
	Items      []SavingsAccount `json:"items" maxItems:"200"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes SavingsAccountList in the OpenAPI document.
func (SavingsAccountList) SchemaDescription() string {
	return "Savings accounts ordered by student name then ID."
}

// CreateSavingsAccountRequest opens a savings account for an enrolled student.
type CreateSavingsAccountRequest struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"`
}

// SchemaDescription describes CreateSavingsAccountRequest in the OpenAPI document.
func (CreateSavingsAccountRequest) SchemaDescription() string {
	return "Request body to open a savings account for a registered student."
}

// FreezeSavingsAccountRequest freezes an active savings account with a reason.
type FreezeSavingsAccountRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" example:"Kartu hilang dan diminta dibekukan sementara"`
}

// SchemaDescription describes FreezeSavingsAccountRequest in the OpenAPI document.
func (FreezeSavingsAccountRequest) SchemaDescription() string {
	return "Reason for freezing a savings account."
}

// SavingsMovement is one ledger posting affecting a savings account.
type SavingsMovement struct {
	ID             value.ID   `json:"id" format:"uuid" maxLength:"36" doc:"Ledger posting ID." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a78"`
	JournalID      value.ID   `json:"journalId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a79"`
	PostedOn       value.Date `json:"postedOn" format:"date" maxLength:"10" example:"2027-01-11"`
	RecordedAt     time.Time  `json:"recordedAt" format:"date-time" example:"2027-01-11T02:15:00Z"`
	Kind           string     `json:"kind" enum:"deposit,deduction,withdrawal,payout,correction_reversal,correction_replacement,migration,other" example:"deposit"`
	Channel        *string    `json:"channel,omitempty" enum:"collective,teller" nullable:"false" example:"collective"`
	Amount         int64      `json:"amount" format:"int64" minimum:"-100000000" maximum:"100000000" doc:"Signed change to the student's balance; positive raises it." example:"10000"`
	BalanceAfter   int64      `json:"balanceAfter" format:"int64" minimum:"0" maximum:"1000000000000" example:"260000"`
	RecordedByName *string    `json:"recordedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" example:"Ibu Sari"`
	ReceiptNumber  *string    `json:"receiptNumber,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" example:"TAB-2027-000123"`
}

// SchemaDescription describes SavingsMovement in the OpenAPI document.
func (SavingsMovement) SchemaDescription() string {
	return "One movement on a student's savings account."
}

// SavingsMovementList is a cursor-paginated page of savings account movements.
type SavingsMovementList struct {
	Items      []SavingsMovement `json:"items" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes SavingsMovementList in the OpenAPI document.
func (SavingsMovementList) SchemaDescription() string {
	return "Savings account movements ordered newest first."
}

type getAccountInput struct {
	AccountID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
}

type getAccountOutput struct {
	Body *SavingsAccount
}

// LookupSavingsCardRequest carries the scanned secret only in the JSON body.
type LookupSavingsCardRequest struct {
	CardCode string `json:"cardCode" minLength:"26" maxLength:"26" pattern:"^[A-Z2-7]{26}$" doc:"Base32 code scanned from the savings card."`
}

// SchemaDescription describes the private card lookup.
func (LookupSavingsCardRequest) SchemaDescription() string {
	return "A scanned savings card code, never a URL parameter."
}

type lookupSavingsCardInput struct{ Body LookupSavingsCardRequest }

type listSavingsAccountsInput struct {
	ClassGroupID string `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter accounts by class group ID."`
	StudentID    string `query:"studentId" format:"uuid" maxLength:"36" doc:"Filter accounts by student ID."`
	Status       string `query:"status" enum:"active,frozen,closed" doc:"Filter accounts by status."`
	Limit        int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor       string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type createSavingsAccountInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per form submission, so a retry never opens the account twice." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Body           CreateSavingsAccountRequest
}

type freezeSavingsAccountInput struct {
	AccountID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	IfMatch   string   `header:"If-Match" minLength:"3" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Expected account version ETag, for example \"1\". Without it the request answers 428 precondition-required."`
	Body      FreezeSavingsAccountRequest
}

type accountVersionInput struct {
	AccountID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	IfMatch   string   `header:"If-Match" minLength:"3" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Expected account version ETag, for example \"1\". Without it the request answers 428 precondition-required."`
}

type listSavingsMovementsInput struct {
	AccountID value.ID   `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	From      value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date (YYYY-MM-DD)."`
	To        value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date (YYYY-MM-DD)."`
	Limit     int32      `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor    string     `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type getSavingsPassbookInput struct {
	AccountID value.ID   `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	From      value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"Inclusive start date (YYYY-MM-DD)." example:"2027-01-01"`
	To        value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Inclusive end date (YYYY-MM-DD), at most 366 days after from." example:"2027-12-31"`
	Accept    string     `header:"Accept" enum:"application/pdf" default:"application/pdf" doc:"Requested document media type."`
}

func (h *Savings) registerAccounts(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "getSavingsAccount", Method: nethttp.MethodGet, Path: "/savings/accounts/{accountId}",
		Tags: []string{"savings"}, Summary: "Balance and identity of one savings account",
		Description: "Returns the account if it belongs to the unit in X-Unit-ID; an account of another unit is not found.",
		Errors:      []int{nethttp.StatusBadRequest, nethttp.StatusUnauthorized, nethttp.StatusNotFound},
		Metadata:    map[string]any{"permission": "finance.account.read"},
		Extensions:  map[string]any{"x-permission": "finance.account.read", "x-scope": "unit"},
	}, h.getAccount)
}

func (h *Savings) getAccount(ctx context.Context, in *getAccountInput) (*getAccountOutput, error) {
	if h.canRead() {
		view, err := h.reads.Detail(ctx, in.AccountID, "finance.account.read")
		// Local seed accounts predate ledger links and are absent from the scoped ledger query.
		if subject, _ := tenancy.SubjectFrom(ctx); h.LocalDemo && subject == tenancy.LocalSubject && errors.Is(err, domain.ErrAccountNotFound) {
			return h.demoAccount(ctx, in)
		}
		if err != nil {
			return nil, accountProblem(err)
		}
		if err := h.reads.RecordView(ctx, "getSavingsAccount", []application.AccountView{view}); err != nil {
			return nil, accountProblem(err)
		}
		body := viewBody(view)
		return &getAccountOutput{Body: &body}, nil
	}
	if !h.LocalDemo {
		return nil, unavailable()
	}
	return h.demoAccount(ctx, in)
}

func (h *Savings) demoAccount(ctx context.Context, in *getAccountInput) (*getAccountOutput, error) {
	acc, err := h.savings.Account(ctx, in.AccountID)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil, app.Problem(nethttp.StatusNotFound, domain.ErrAccountNotFound.Error(), nil)
	}
	if err != nil {
		return nil, err
	}
	if acc.Linked {
		if h.canRead() {
			return nil, accountProblem(domain.ErrAccountNotFound)
		}
		return nil, unavailable()
	}
	return &getAccountOutput{Body: &SavingsAccount{ID: acc.ID, StudentID: acc.StudentID, Balance: int64(acc.Balance)}}, nil
}

func (h *Savings) registerAccountContracts(c app.Contracts) {
	app.Handle[lookupSavingsCardInput, result[SavingsAccountList]](c, "unit", "finance.account.read", huma.Operation{
		Metadata: map[string]any{app.BodyRead: true}, OperationID: "lookupSavingsCard", Method: nethttp.MethodPost, Path: "/savings/cards/lookup",
		Tags: []string{"savings"}, Summary: "Cari rekening dengan kartu tabungan",
		Description: "Returns the account and matched card in the caller's unit and class scope. Unknown and out-of-scope cards return the same 404. More than 60 scans per subject per minute on one API instance return 429 (rate-limited).",
	}, h.lookupCard)
	app.Handle[listSavingsAccountsInput, result[SavingsAccountList]](c, "unit", "finance.account.read", huma.Operation{
		OperationID: "listSavingsAccounts", Method: nethttp.MethodGet, Path: "/savings/accounts",
		Tags: []string{"savings"}, Summary: "Daftar rekening tabungan murid",
		Description: "Lists student savings accounts in the unit ordered by student name then ID. A homeroom teacher reads only the accounts of their own class group (BR-006): without classGroupId the list holds that class, and another class group gives an empty list. Problems: invalid-cursor.",
	}, h.listAccounts)
	app.Handle[createSavingsAccountInput, result[SavingsAccount]](c, "unit", "finance.account.create", huma.Operation{
		OperationID: "createSavingsAccount", Method: nethttp.MethodPost, Path: "/savings/accounts",
		Tags: []string{"savings"}, Summary: "Buka rekening tabungan murid",
		Description:   "Opens a savings account for a student registered and enrolled in the unit on the open day. Problems: student-not-registered, account-exists, savings-not-cleared.",
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	}, h.createAccount)
	app.Handle[freezeSavingsAccountInput, result[SavingsAccountStatus]](c, "unit", "finance.account.update_status", huma.Operation{
		OperationID: "freezeSavingsAccount", Method: nethttp.MethodPost, Path: "/savings/accounts/{accountId}/freeze",
		Tags: []string{"savings"}, Summary: "Bekukan rekening tabungan",
		Description: "Freezes an active savings account with a reason; outgoing movements are blocked while deposits remain allowed. A treasurer or a principal may freeze. Problems: invalid-status.",
		Errors:      ifMatchErrors(),
	}, h.freeze)
	app.Handle[accountVersionInput, result[SavingsAccountStatus]](c, "unit", "finance.account.update_status", huma.Operation{
		OperationID: "unfreezeSavingsAccount", Method: nethttp.MethodPost, Path: "/savings/accounts/{accountId}/unfreeze",
		Tags: []string{"savings"}, Summary: "Aktifkan kembali rekening tabungan",
		Description: "Unfreezes a frozen savings account back to active status. Only a principal may unfreeze: any other holder of the permission gets 403 forbidden. Problems: invalid-status.",
		Errors:      ifMatchErrors(),
	}, h.unfreeze)
	app.Handle[accountVersionInput, result[SavingsAccountStatus]](c, "unit", "finance.account.update_status", huma.Operation{
		OperationID: "closeSavingsAccount", Method: nethttp.MethodPost, Path: "/savings/accounts/{accountId}/close",
		Tags: []string{"savings"}, Summary: "Tutup rekening tabungan",
		Description: "Closes a zero-balance savings account and blocks any active card. Only a treasurer may close: any other holder of the permission gets 403 forbidden. Problems: invalid-status, account-not-empty.",
		Errors:      ifMatchErrors(),
	}, h.closeAccount)
	app.Handle[listSavingsMovementsInput, result[SavingsMovementList]](c, "unit", "finance.account.read", huma.Operation{
		OperationID: "listSavingsMovements", Method: nethttp.MethodGet, Path: "/savings/accounts/{accountId}/movements",
		Tags: []string{"savings"}, Summary: "Daftar mutasi rekening tabungan",
		Description: "Lists ledger movements for a savings account newest first. A homeroom teacher reads only accounts of students in their own class group (BR-006); any other account is not found. Problems: invalid-cursor.",
	}, h.movements)
	app.Handle[getSavingsPassbookInput, pdfOutput](c, "unit", "finance.passbook.read", huma.Operation{
		OperationID: "getSavingsPassbook", Method: nethttp.MethodGet, Path: "/savings/accounts/{accountId}/passbook",
		Tags: []string{"savings"}, Summary: "Cetak buku tabungan PDF",
		Description: "Renders a PDF passbook for the savings account across at most 366 days and 1,000 transactions. Exceeding either limit returns 422 range-too-long. A homeroom teacher reads only accounts of students in their own class group (BR-006); any other account is not found. Problems: range-too-long.",
		Responses:   pdfResponse(),
	}, h.passbook)
}

// Resolve answers 428 when If-Match is missing.
func (in *freezeSavingsAccountInput) Resolve(huma.Context) []error { return requireIfMatch(in.IfMatch) }

// Resolve answers 428 when If-Match is missing.
func (in *accountVersionInput) Resolve(huma.Context) []error { return requireIfMatch(in.IfMatch) }

func (h *Savings) passbook(ctx context.Context, in *getSavingsPassbookInput) (*pdfOutput, error) {
	if h.Documents == nil {
		return nil, unavailable()
	}
	data, err := h.Documents.Passbook(ctx, in.AccountID, in.From, in.To)
	if errors.Is(err, domain.ErrPassbookRows) {
		return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/range-too-long", Status: 422, Title: "Lebih dari 1.000 transaksi. Pilih rentang tanggal yang lebih pendek."}
	}
	if errors.Is(err, domain.ErrPassbookRange) {
		return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/range-too-long", Status: 422, Title: "Rentang tanggal paling lama satu tahun"}
	}
	return printable(data, err)
}
