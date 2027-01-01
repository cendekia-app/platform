package http

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// SubmissionKey identifies retries of one submission.
type SubmissionKey struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"Reuse this key only for retries of the same submission."`
}

// ExpectedVersion guards changes to an existing record.
type ExpectedVersion struct {
	IfMatch string `header:"If-Match" minLength:"3" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted record version. Missing values return 428."`
}

func (v *ExpectedVersion) Resolve(huma.Context) []error { return requireIfMatch(v.IfMatch) }

// SavingsPageParams selects a page in a savings list.
type SavingsPageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token from the previous page."`
}

type listDepositSuggestionsInput struct {
	ClassGroupID string `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter by class group ID."`
	AccountID    string `query:"accountId" format:"uuid" maxLength:"36" doc:"Filter by account ID."`
	Limit        int32  `query:"limit" minimum:"1" maximum:"200" default:"60" doc:"Maximum records per page."`
	Cursor       string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token from the previous page."`
}

func (in *listDepositSuggestionsInput) Resolve(huma.Context) []error {
	if (in.ClassGroupID == "") == (in.AccountID == "") {
		return []error{&app.ProblemDetails{Status: nethttp.StatusUnprocessableEntity, Type: "https://cendekia.app/problems/class-group-required", Title: "Pilih kelas terlebih dahulu"}}
	}
	return nil
}

// documentResponses lets Huma fill in the typed JSON body alongside the PDF.
func documentResponses() map[string]*huma.Response {
	responses := pdfResponse()
	responses["200"].Description = "JSON record or printable document"
	responses["200"].Content["application/json"] = &huma.MediaType{}
	return responses
}

func (in *createTellerDepositInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

type createTellerDepositInput struct {
	response huma.Context
	SubmissionKey
	Body TellerDepositRequest
}

type listDepositsInput struct {
	ClassGroupID string     `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter by class group ID."`
	Channel      string     `query:"channel" enum:"collective,teller" doc:"Filter by channel."`
	From         value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To           value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	RecordedBy   string     `query:"recordedBy" format:"uuid" maxLength:"36" doc:"Staff member who recorded the deposit."`
	SavingsPageParams
}

type getDepositInput struct {
	DepositID value.ID `path:"depositId" format:"uuid" maxLength:"36" doc:"Identifier of the deposit."`
}

type listReceiptsInput struct {
	Mine      bool       `query:"mine" doc:"Only teller deposits recorded by the signed-in staff member."`
	AccountID string     `query:"accountId" format:"uuid" maxLength:"36" doc:"Filter by account ID."`
	DepositID string     `query:"depositId" format:"uuid" maxLength:"36" doc:"Filter by deposit ID."`
	From      value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To        value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	SavingsPageParams
}

type getReceiptInput struct {
	Accept    string   `header:"Accept" enum:"application/json,*/*" default:"application/json" doc:"Requested representation."`
	ReceiptID value.ID `path:"receiptId" format:"uuid" maxLength:"36" doc:"Identifier of the receipt."`
}

type getDepositReceiptsInput struct {
	Accept    string   `header:"Accept" enum:"application/pdf,*/*" default:"application/pdf" doc:"Requested representation."`
	DepositID value.ID `path:"depositId" format:"uuid" maxLength:"36" doc:"Identifier of the deposit."`
}

type createDepositCorrectionInput struct {
	SubmissionKey
	Body CreateDepositCorrectionRequest
}

type listDepositCorrectionsInput struct {
	Status string `query:"status" enum:"pending,approved,rejected,cancelled" doc:"Filter by status."`
	SavingsPageParams
}

type getDepositCorrectionInput struct {
	CorrectionID value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Identifier of the correction."`
}

type approveDepositCorrectionInput struct {
	SubmissionKey
	ExpectedVersion
	CorrectionID value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Identifier of the correction."`
}

type rejectDepositCorrectionInput struct {
	ExpectedVersion
	CorrectionID value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Identifier of the correction."`
	Body         DecisionRequest
}

type cancelDepositCorrectionInput struct {
	ExpectedVersion
	CorrectionID value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Identifier of the correction."`
}

type recordRegionalCheckInput struct {
	SubmissionKey
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Identifier of the unit."`
	Body   RecordRegionalCheckRequest
}

type listRegionalChecksInput struct {
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Identifier of the unit."`
	SavingsPageParams
}

func (h *Savings) registerDepositContracts(c app.Contracts) {
	h.registerCorrectionContracts(c)
	h.registerRegionalCheckContracts(c)
	app.Handle[listDepositSuggestionsInput, result[DepositSuggestionList]](c, "unit", "finance.deposit_suggestion.read", huma.Operation{
		OperationID: "listDepositSuggestions", Method: nethttp.MethodGet, Path: "/savings/deposit-suggestions",
		Tags: []string{"savings"}, Summary: "Saran setoran murid",
		Description: "List deposit suggestions. Supply exactly one of classGroupId and accountId. Problems: class-group-required, student-not-registered, student-status-unavailable.",
	}, h.suggestions)
	app.Handle[createTellerDepositInput, result[CollectiveDeposit]](c, "unit", "finance.deposit.create", huma.Operation{
		OperationID: "createTellerDeposit", Method: nethttp.MethodPost, Path: "/savings/deposits/teller",
		Tags: []string{"savings"}, Summary: "Catat setoran di loket",
		Description:   "Create teller deposit. Problems: channel-not-enabled, student-not-registered, student-status-unavailable, card-blocked, account-closed, savings-not-cleared, ledger-busy.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Teller deposit request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.teller)
	app.Handle[listDepositsInput, result[DepositList]](c, "unit", "finance.deposit.read", huma.Operation{
		OperationID: "listDeposits", Method: nethttp.MethodGet, Path: "/savings/deposits",
		Tags: []string{"savings"}, Summary: "Daftar setoran",
		Description: "List deposits. Problems: invalid-cursor.",
	}, h.listDeposits)
	app.Handle[getDepositInput, result[CollectiveDeposit]](c, "unit", "finance.deposit.read", huma.Operation{
		OperationID: "getDeposit", Method: nethttp.MethodGet, Path: "/savings/deposits/{depositId}",
		Tags: []string{"savings"}, Summary: "Rincian setoran",
		Description: "Get deposit.",
	}, h.getDeposit)
	app.Handle[listReceiptsInput, result[ReceiptList]](c, "unit", "finance.receipt.read", huma.Operation{
		OperationID: "listReceipts", Method: nethttp.MethodGet, Path: "/savings/receipts",
		Tags: []string{"savings"}, Summary: "Daftar bukti setoran",
		Description: "List receipts the caller may see: a homeroom teacher reads only the receipts of their own class groups. Problems: invalid-cursor.",
	}, h.listReceipts)
	app.Handle[getReceiptInput, result[Receipt]](c, "unit", "finance.receipt.read", huma.Operation{
		OperationID: "getReceipt", Method: nethttp.MethodGet, Path: "/savings/receipts/{receiptId}",
		Tags: []string{"savings"}, Summary: "Bukti setoran atau koreksi",
		Description: "Get one receipt as JSON. A receipt outside the caller's class is not found.",
	}, h.getReceipt)
	app.Handle[getDepositReceiptsInput, pdfOutput](c, "unit", "finance.receipt.read", huma.Operation{
		OperationID: "getDepositReceipts", Method: nethttp.MethodGet, Path: "/savings/deposits/{depositId}/receipts",
		Tags: []string{"savings"}, Summary: "Cetak bukti satu kelompok setoran",
		Description: "Prints the receipt slips of one deposit, eight to an A4 page. The first print of a receipt is the original; every later print marks it SALINAN. Each print is logged as a read, and a deposit outside the caller's class is not found.",
		Responses:   pdfResponse(),
	}, h.getDepositReceipts)

}

func (h *Savings) registerCorrectionContracts(c app.Contracts) {
	app.Handle[createDepositCorrectionInput, result[DepositCorrection]](c, "unit", "finance.correction.create", huma.Operation{
		OperationID: "createDepositCorrection", Method: nethttp.MethodPost, Path: "/savings/corrections",
		Tags: []string{"savings"}, Summary: "Ajukan koreksi setoran",
		Description:   "Create deposit correction. Problems: already-reversed, correction-pending, correction-no-change, savings-not-cleared.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create deposit correction request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createDepositCorrection)
	app.Handle[listDepositCorrectionsInput, result[DepositCorrectionList]](c, "unit", "finance.correction.read", huma.Operation{
		OperationID: "listDepositCorrections", Method: nethttp.MethodGet, Path: "/savings/corrections",
		Tags: []string{"savings"}, Summary: "Daftar koreksi setoran",
		Description: "List deposit corrections. Problems: invalid-cursor.",
	}, h.listDepositCorrections)
	app.Handle[getDepositCorrectionInput, result[DepositCorrection]](c, "unit", "finance.correction.read", huma.Operation{
		OperationID: "getDepositCorrection", Method: nethttp.MethodGet, Path: "/savings/corrections/{correctionId}",
		Tags: []string{"savings"}, Summary: "Rincian koreksi setoran",
		Description: "Get deposit correction.",
	}, h.getDepositCorrection)
	app.Handle[approveDepositCorrectionInput, result[DepositCorrection]](c, "unit", "finance.correction.approve", huma.Operation{
		OperationID: "approveDepositCorrection", Method: nethttp.MethodPost, Path: "/savings/corrections/{correctionId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui koreksi setoran",
		Description: "Approve deposit correction. Problems: self-approval, correction-not-pending, already-reversed, correction-no-change, line-in-handover, insufficient-balance, insufficient-cash, ledger-busy.",
		Errors:      ifMatchErrors(),
	}, h.approveDepositCorrection)
	app.Handle[rejectDepositCorrectionInput, result[DepositCorrection]](c, "unit", "finance.correction.approve", huma.Operation{
		OperationID: "rejectDepositCorrection", Method: nethttp.MethodPost, Path: "/savings/corrections/{correctionId}/reject",
		Tags: []string{"savings"}, Summary: "Tolak koreksi setoran",
		Description: "Reject deposit correction. Problems: correction-not-pending.",
		RequestBody: &huma.RequestBody{Description: "Decision request."},
		Errors:      ifMatchErrors(),
	}, h.rejectDepositCorrection)
	app.Handle[cancelDepositCorrectionInput, result[DepositCorrection]](c, "unit", "finance.correction.create", huma.Operation{
		OperationID: "cancelDepositCorrection", Method: nethttp.MethodPost, Path: "/savings/corrections/{correctionId}/cancel",
		Tags: []string{"savings"}, Summary: "Batalkan koreksi setoran",
		Description: "Cancel deposit correction. Problems: correction-not-pending.",
		Errors:      ifMatchErrors(),
	}, h.cancelDepositCorrection)

}

func (h *Savings) registerRegionalCheckContracts(c app.Contracts) {
	app.Handle[recordRegionalCheckInput, result[RegionalCheck]](c, "console", "finance.regional_check.create", huma.Operation{
		OperationID: "recordRegionalCheck", Method: nethttp.MethodPost, Path: "/console/units/{unitId}/savings-regional-checks",
		Tags: []string{"savings"}, Summary: "Catat pemeriksaan aturan daerah",
		Description:   "Append a regional check for school-held voluntary savings. Review eligibility ends before reviewBy.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Record regional check request."},
	}, h.recordCheck)
	app.Handle[listRegionalChecksInput, result[RegionalCheckList]](c, "console", "finance.regional_check.read", huma.Operation{
		OperationID: "listRegionalChecks", Method: nethttp.MethodGet, Path: "/console/units/{unitId}/savings-regional-checks",
		Tags: []string{"savings"}, Summary: "Riwayat pemeriksaan aturan daerah",
		Description: "List regional checks. Problems: invalid-cursor.",
	}, h.listChecks)
}
