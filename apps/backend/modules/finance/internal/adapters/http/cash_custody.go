package http

import (
	nethttp "net/http"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type listCustodyAccountsInput struct {
	Kind   string `query:"kind" enum:"staff,safe,bank" doc:"Filter by kind."`
	Status string `query:"status" enum:"active,closed" doc:"Filter by status."`
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token from the previous page."`
}

type getCustodyAccountInput struct {
	CustodyAccountID value.ID `path:"custodyAccountId" format:"uuid" maxLength:"36" doc:"Identifier of the custody account."`
}

type createBankAccountInput struct {
	response huma.Context
	SubmissionKey
	Body CreateBankAccountRequest
}

type createHandoverInput struct {
	response huma.Context
	SubmissionKey
	Body CreateHandoverRequest
}

type listHandoversInput struct {
	Status           []string   `query:"status,explode" enum:"open,closed,disputed,closed_short,closed_over,cancelled" maxItems:"10" doc:"Filter by status."`
	CustodyAccountID string     `query:"custodyAccountId" format:"uuid" maxLength:"36" doc:"Filter by custody account ID."`
	BusinessDateFrom value.Date `query:"businessDateFrom" format:"date" maxLength:"10" doc:"Filter by business date from."`
	BusinessDateTo   value.Date `query:"businessDateTo" format:"date" maxLength:"10" doc:"Filter by business date to."`
	SavingsPageParams
}

type getHandoverInput struct {
	HandoverID value.ID `path:"handoverId" format:"uuid" maxLength:"36" doc:"Identifier of the handover."`
}

type countHandoverInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	HandoverID value.ID `path:"handoverId" format:"uuid" maxLength:"36" doc:"Identifier of the handover."`
	Body       CountHandoverRequest
}

type correctHandoverDepositInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	HandoverID value.ID `path:"handoverId" format:"uuid" maxLength:"36" doc:"Identifier of the handover."`
	Body       CorrectHandoverDepositRequest
}

type resolveHandoverInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	HandoverID value.ID `path:"handoverId" format:"uuid" maxLength:"36" doc:"Identifier of the handover."`
	Body       ResolveHandoverRequest
}

type cancelHandoverInput struct {
	ExpectedVersion
	HandoverID value.ID `path:"handoverId" format:"uuid" maxLength:"36" doc:"Identifier of the handover."`
}

type listCashDifferencesInput struct {
	Kind          string `query:"kind" enum:"shortage,surplus" doc:"Filter by kind."`
	Status        string `query:"status" enum:"open,settled,in_suspense" doc:"Filter by status."`
	HolderStaffID string `query:"holderStaffId" format:"uuid" maxLength:"36" doc:"Filter by holder staff ID."`
	SavingsPageParams
}

type createShortageSettlementInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	DifferenceID value.ID `path:"differenceId" format:"uuid" maxLength:"36" doc:"Identifier of the difference."`
	Body         ShortageSettlementRequest
}

type createCashTransferInput struct {
	response huma.Context
	SubmissionKey
	Body CreateCashTransferRequest
}

type listCashTransfersInput struct {
	BusinessDateFrom value.Date `query:"businessDateFrom" format:"date" maxLength:"10" doc:"Filter by business date from."`
	BusinessDateTo   value.Date `query:"businessDateTo" format:"date" maxLength:"10" doc:"Filter by business date to."`
	SavingsPageParams
}

type createDayCloseInput struct {
	response huma.Context
	SubmissionKey
	Body CreateDayCloseRequest
}

type recountDayCloseInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	DayCloseID value.ID `path:"dayCloseId" format:"uuid" maxLength:"36" doc:"Identifier of the day close."`
	Body       RecountDayCloseRequest
}

type lockDayCloseInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	DayCloseID value.ID `path:"dayCloseId" format:"uuid" maxLength:"36" doc:"Identifier of the day close."`
	Body       LockDayCloseRequest
}

type listDayClosesInput struct {
	BusinessDateFrom value.Date `query:"businessDateFrom" format:"date" maxLength:"10" doc:"Filter by business date from."`
	BusinessDateTo   value.Date `query:"businessDateTo" format:"date" maxLength:"10" doc:"Filter by business date to."`
	Status           string     `query:"status" enum:"counted,locked" doc:"Filter by status."`
	SavingsPageParams
}

type getDayCloseInput struct {
	Accept     string   `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Requested representation."`
	DayCloseID value.ID `path:"dayCloseId" format:"uuid" maxLength:"36" doc:"Identifier of the day close."`
}

type listSavingsTasksInput struct {
	SavingsPageParams
}

func (h *Savings) registerCustodyContracts(c app.Contracts) {
	h.registerHandoverContracts(c)
	h.registerCashMovementContracts(c)
	h.registerDayCloseContracts(c)
	app.Handle[struct{}, result[BusinessDay]](c, "unit", "finance.business_day.read", huma.Operation{
		OperationID: "getBusinessDay", Method: nethttp.MethodGet, Path: "/savings/business-day",
		Tags: []string{"savings"}, Summary: "Tanggal pembukuan",
		Description: "Get business day.",
	}, h.businessDay)
	app.Handle[listCustodyAccountsInput, result[CustodyAccountPage]](c, "unit", "finance.custody.read", huma.Operation{
		OperationID: "listCustodyAccounts", Method: nethttp.MethodGet, Path: "/savings/custody-accounts",
		Tags: []string{"savings"}, Summary: "Daftar rekening kas",
		Description: "List custody accounts.",
	}, h.listCustodyAccounts)
	app.Handle[getCustodyAccountInput, result[CustodyAccount]](c, "unit", "finance.custody.read", huma.Operation{
		OperationID: "getCustodyAccount", Method: nethttp.MethodGet, Path: "/savings/custody-accounts/{custodyAccountId}",
		Tags: []string{"savings"}, Summary: "Rincian rekening kas",
		Description: "Get custody account.",
	}, h.getCustodyAccount)
	app.Handle[createBankAccountInput, result[CustodyAccount]](c, "unit", "finance.bank_account.create", huma.Operation{
		OperationID: "createBankAccount", Method: nethttp.MethodPost, Path: "/savings/bank-accounts",
		Tags: []string{"savings"}, Summary: "Tambah rekening bank",
		Description:   "Create bank account.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create bank account request."},
	}, h.createBankAccount)

}

func (h *Savings) registerHandoverContracts(c app.Contracts) {
	app.Handle[createHandoverInput, result[Handover]](c, "unit", "finance.handover.create", huma.Operation{
		OperationID: "createHandover", Method: nethttp.MethodPost, Path: "/savings/handovers",
		Tags: []string{"savings"}, Summary: "Ajukan serah terima kas",
		Description:   "Create handover. Problems: nothing-to-hand-over, handover-already-open, custody-account-not-staff.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create handover request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createHandover)
	app.Handle[listHandoversInput, result[HandoverPage]](c, "unit", "finance.handover.read", huma.Operation{
		OperationID: "listHandovers", Method: nethttp.MethodGet, Path: "/savings/handovers",
		Tags: []string{"savings"}, Summary: "Daftar serah terima kas",
		Description: "List handovers.",
	}, h.listHandovers)
	app.Handle[getHandoverInput, result[Handover]](c, "unit", "finance.handover.read", huma.Operation{
		OperationID: "getHandover", Method: nethttp.MethodGet, Path: "/savings/handovers/{handoverId}",
		Tags: []string{"savings"}, Summary: "Rincian serah terima kas",
		Description: "Get handover.",
	}, h.getHandover)
	app.Handle[countHandoverInput, result[Handover]](c, "unit", "finance.handover.count", huma.Operation{
		OperationID: "countHandover", Method: nethttp.MethodPost, Path: "/savings/handovers/{handoverId}/count",
		Tags: []string{"savings"}, Summary: "Hitung uang yang diserahkan",
		Description: "Count handover. Problems: handover-not-countable, same-person-refused, correction-window-closed.",
		RequestBody: &huma.RequestBody{Description: "Count handover request."},
		Errors:      ifMatchErrors(),
	}, h.countHandover)
	app.Handle[correctHandoverDepositInput, result[Handover]](c, "unit", "finance.handover.correct", huma.Operation{
		OperationID: "correctHandoverDeposit", Method: nethttp.MethodPost, Path: "/savings/handovers/{handoverId}/corrections",
		Tags: []string{"savings"}, Summary: "Koreksi setoran saat serah terima",
		Description: "Correct handover deposit. Problems: deposit-not-in-handover, correction-window-closed, correction-unchanged.",
		RequestBody: &huma.RequestBody{Description: "Correct handover deposit request."},
		Errors:      ifMatchErrors(),
	}, h.correctHandoverDeposit)
	app.Handle[resolveHandoverInput, result[Handover]](c, "unit", "finance.handover.resolve", huma.Operation{
		OperationID: "resolveHandover", Method: nethttp.MethodPost, Path: "/savings/handovers/{handoverId}/resolve",
		Tags: []string{"savings"}, Summary: "Selesaikan selisih serah terima",
		Description: "Resolve handover. Problems: handover-not-disputed, same-person-refused.",
		RequestBody: &huma.RequestBody{Description: "Resolve handover request."},
		Errors:      ifMatchErrors(),
	}, h.resolveHandover)
	app.Handle[cancelHandoverInput, result[Handover]](c, "unit", "finance.handover.cancel", huma.Operation{
		OperationID: "cancelHandover", Method: nethttp.MethodPost, Path: "/savings/handovers/{handoverId}/cancel",
		Tags: []string{"savings"}, Summary: "Batalkan serah terima",
		Description: "Cancel handover. Problems: handover-not-open.",
		Errors:      ifMatchErrors(),
	}, h.cancelHandover)

}

func (h *Savings) registerCashMovementContracts(c app.Contracts) {
	app.Handle[listCashDifferencesInput, result[CashDifferencePage]](c, "unit", "finance.cash_difference.read", huma.Operation{
		OperationID: "listCashDifferences", Method: nethttp.MethodGet, Path: "/savings/cash-differences",
		Tags: []string{"savings"}, Summary: "Daftar selisih kas",
		Description: "List cash differences.",
	}, h.listCashDifferences)
	app.Handle[createShortageSettlementInput, result[ShortageSettlement]](c, "unit", "finance.shortage.settle", huma.Operation{
		OperationID: "createShortageSettlement", Method: nethttp.MethodPost, Path: "/savings/cash-differences/{differenceId}/settlements",
		Tags: []string{"savings"}, Summary: "Catat pelunasan kekurangan kas",
		Description:   "Create shortage settlement. Problems: settlement-exceeds-shortage, not-a-shortage.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Shortage settlement request."},
		Errors:        ifMatchErrors(),
	}, h.createShortageSettlement)
	app.Handle[createCashTransferInput, result[CashTransfer]](c, "unit", "finance.cash_transfer.create", huma.Operation{
		OperationID: "createCashTransfer", Method: nethttp.MethodPost, Path: "/savings/cash-transfers",
		Tags: []string{"savings"}, Summary: "Catat pemindahan kas",
		Description:   "Create cash transfer. Problems: insufficient-cash, transfer-pair-not-allowed, custody-account-closed.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create cash transfer request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createCashTransfer)
	app.Handle[listCashTransfersInput, result[CashTransferPage]](c, "unit", "finance.cash_transfer.read", huma.Operation{
		OperationID: "listCashTransfers", Method: nethttp.MethodGet, Path: "/savings/cash-transfers",
		Tags: []string{"savings"}, Summary: "Daftar pemindahan kas",
		Description: "List cash transfers.",
	}, h.listCashTransfers)

}

func (h *Savings) registerDayCloseContracts(c app.Contracts) {
	app.Handle[createDayCloseInput, result[DayClose]](c, "unit", "finance.day_close.create", huma.Operation{
		OperationID: "createDayClose", Method: nethttp.MethodPost, Path: "/savings/day-closes",
		Tags: []string{"savings"}, Summary: "Catat hitungan tutup kas",
		Description:   "Create day close. Problems: day-close-in-future, day-already-closed, day-close-out-of-order, handovers-pending, denomination-unknown, stream-count-required.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create day close request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createDayClose)
	app.Handle[recountDayCloseInput, result[DayClose]](c, "unit", "finance.day_close.create", huma.Operation{
		OperationID: "recountDayClose", Method: nethttp.MethodPost, Path: "/savings/day-closes/{dayCloseId}/recount",
		Tags: []string{"savings"}, Summary: "Hitung ulang kas",
		Description: "Recount day close. Problems: day-already-closed, denomination-unknown, stream-count-required.",
		RequestBody: &huma.RequestBody{Description: "Recount day close request."},
		Errors:      ifMatchErrors(),
	}, h.recountDayClose)
	app.Handle[lockDayCloseInput, result[DayClose]](c, "unit", "finance.day_close.lock", huma.Operation{
		OperationID: "lockDayClose", Method: nethttp.MethodPost, Path: "/savings/day-closes/{dayCloseId}/lock",
		Tags: []string{"savings"}, Summary: "Kunci tutup kas",
		Description: "Lock day close. Problems: day-already-closed, difference-note-required, handovers-pending.",
		RequestBody: &huma.RequestBody{Description: "Lock day close request."},
		Errors:      ifMatchErrors(),
	}, h.lockDayClose)
	app.Handle[listDayClosesInput, result[DayClosePage]](c, "unit", "finance.day_close.read", huma.Operation{
		OperationID: "listDayCloses", Method: nethttp.MethodGet, Path: "/savings/day-closes",
		Tags: []string{"savings"}, Summary: "Riwayat tutup kas",
		Description: "List day closes.",
	}, h.listDayCloses)
	responses := documentResponses()
	responses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[DayClose](), true, "")
	app.Handle[getDayCloseInput, pdfOutput](c, "unit", "finance.day_close.read", huma.Operation{
		OperationID: "getDayClose", Method: nethttp.MethodGet, Path: "/savings/day-closes/{dayCloseId}",
		Tags: []string{"savings"}, Summary: "Rincian tutup kas",
		Description: "Get day close. Problems: day-close-not-locked (PDF only).",
		Errors:      []int{nethttp.StatusConflict, nethttp.StatusServiceUnavailable},
		Responses:   responses,
	}, h.getDayClose)
	app.Handle[listSavingsTasksInput, result[SavingsTaskPage]](c, "unit", "finance.task.read", huma.Operation{
		OperationID: "listSavingsTasks", Method: nethttp.MethodGet, Path: "/savings/tasks",
		Tags: []string{"savings"}, Summary: "Tugas tabungan",
		Description: "List savings tasks.",
	}, h.listSavingsTasks)
}

func (in *createHandoverInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *countHandoverInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return requireIfMatch(in.IfMatch)
}

func (in *correctHandoverDepositInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return requireIfMatch(in.IfMatch)
}

func (in *createDayCloseInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *recountDayCloseInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return requireIfMatch(in.IfMatch)
}

func (in *lockDayCloseInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return requireIfMatch(in.IfMatch)
}

func (in *resolveHandoverInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }
func (in *createShortageSettlementInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return nil
}
