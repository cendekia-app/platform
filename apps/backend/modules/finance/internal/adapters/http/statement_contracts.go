package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type importFeeStatementInput struct {
	SubmissionKey
	response huma.Context
	Body     application.FeeStatementImport
}
type listFeeStatementLinesInput struct{ application.FeeStatementQuery }
type confirmFeeStatementLineInput struct {
	SubmissionKey
	ExpectedVersion
	response huma.Context
	LineID   value.ID `path:"lineId" maxLength:"36" format:"uuid"`
	Body     application.FeeStatementConfirmation
}

func (in *importFeeStatementInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return nil
}
func (in *confirmFeeStatementLineInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return requireIfMatch(in.IfMatch)
}

func (h *Savings) registerStatements(c app.Contracts) {
	feeOperation[importFeeStatementInput, application.FeeStatementResult](h, c, "finance.gateway_bank_import.create", huma.Operation{
		OperationID: "importFeeStatement", Method: "POST", Path: "/fee-statements", Summary: "Impor mutasi bank", Description: "Check and retain incoming credits without posting payments.", DefaultStatus: 201, Errors: []int{409, 422, 503}})
	feeOperation[listFeeStatementLinesInput, application.FeeStatementPage](h, c, "finance.gateway_bank_import.read", huma.Operation{
		OperationID: "listFeeStatementLines", Method: "GET", Path: "/fee-statement-lines", Summary: "Lihat mutasi bank", Description: "List statement credits, existing claims and possible invoices, newest imports first.", DefaultStatus: 200, Errors: []int{409, 422, 503}})
	feeOperation[confirmFeeStatementLineInput, FeePayment](h, c, "finance.fee_payment.record", huma.Operation{
		OperationID: "confirmFeeStatementLine", Method: "POST", Path: "/fee-statement-lines/{lineId}/confirm", Summary: "Catat pembayaran dari mutasi bank", Description: "Confirm one verified credit against the reviewed invoice version and issue a receipt.", DefaultStatus: 201, Errors: []int{409, 412, 422, 428, 503}})
}
