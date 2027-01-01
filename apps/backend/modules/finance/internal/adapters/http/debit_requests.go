package http

import (
	nethttp "net/http"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type listDeductionPurposesInput struct {
	Status []string `query:"status,explode" enum:"proposed,active,rejected,deactivated" maxItems:"10" doc:"Filter by status."`
	Limit  int32    `query:"limit" minimum:"1" maximum:"200" default:"200" doc:"Maximum records per page."`
	Cursor string   `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token from the previous page."`
}

type createDeductionPurposeInput struct {
	SubmissionKey
	Body CreateDeductionPurposeRequest
}

type requestPurposeDeactivationInput struct {
	ExpectedVersion
	PurposeID value.ID `path:"purposeId" format:"uuid" maxLength:"36" doc:"Identifier of the purpose."`
}

type requestPurposeReactivationInput struct {
	ExpectedVersion
	PurposeID value.ID `path:"purposeId" format:"uuid" maxLength:"36" doc:"Identifier of the purpose."`
}

type approvePurposeChangeInput struct {
	ExpectedVersion
	PurposeID value.ID `path:"purposeId" format:"uuid" maxLength:"36" doc:"Identifier of the purpose."`
}

type rejectPurposeChangeInput struct {
	ExpectedVersion
	PurposeID value.ID `path:"purposeId" format:"uuid" maxLength:"36" doc:"Identifier of the purpose."`
	Body      RejectRequest
}

type createDeductionsInput struct {
	SubmissionKey
	Body CreateDeductionsRequest
}

type listDeductionsInput struct {
	Status       []string `query:"status,explode" enum:"pending_approval,approved,declined,expired,cancelled" maxItems:"10" doc:"Filter by status."`
	AccountID    string   `query:"accountId" format:"uuid" maxLength:"36" doc:"Filter by account ID."`
	BatchID      string   `query:"batchId" format:"uuid" maxLength:"36" doc:"Filter by batch ID."`
	PurposeID    string   `query:"purposeId" format:"uuid" maxLength:"36" doc:"Filter by purpose ID."`
	ClassGroupID string   `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter by class group ID."`
	SavingsPageParams
}

type getDeductionInput struct {
	Accept      string   `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Requested representation."`
	DeductionID value.ID `path:"deductionId" format:"uuid" maxLength:"36" doc:"Identifier of the deduction."`
}

type approveDeductionInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	DeductionID value.ID `path:"deductionId" format:"uuid" maxLength:"36" doc:"Identifier of the deduction."`
	Body        DeskDecisionRequest
}

type declineDeductionInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	DeductionID value.ID `path:"deductionId" format:"uuid" maxLength:"36" doc:"Identifier of the deduction."`
	Body        DeskDecisionRequest
}

type cancelDeductionInput struct {
	ExpectedVersion
	DeductionID value.ID `path:"deductionId" format:"uuid" maxLength:"36" doc:"Identifier of the deduction."`
	Body        CancelRequest
}

type createWithdrawalInput struct {
	response huma.Context
	SubmissionKey
	Body CreateWithdrawalRequest
}

type listWithdrawalsInput struct {
	Status    string `query:"status" enum:"pending_approval,approved,declined,expired,cancelled" doc:"Filter by status."`
	AccountID string `query:"accountId" format:"uuid" maxLength:"36" doc:"Filter by account ID."`
	SavingsPageParams
}

type getWithdrawalInput struct {
	Accept       string   `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Requested representation."`
	WithdrawalID value.ID `path:"withdrawalId" format:"uuid" maxLength:"36" doc:"Identifier of the withdrawal."`
}

type approveWithdrawalInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	WithdrawalID value.ID `path:"withdrawalId" format:"uuid" maxLength:"36" doc:"Identifier of the withdrawal."`
	Body         DeskDecisionRequest
}

type declineWithdrawalInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	WithdrawalID value.ID `path:"withdrawalId" format:"uuid" maxLength:"36" doc:"Identifier of the withdrawal."`
	Body         DeskDecisionRequest
}

type cancelWithdrawalInput struct {
	ExpectedVersion
	WithdrawalID value.ID `path:"withdrawalId" format:"uuid" maxLength:"36" doc:"Identifier of the withdrawal."`
	Body         CancelRequest
}

type createPurposePaymentInput struct {
	response huma.Context
	SubmissionKey
	Body CreatePurposePaymentRequest
}

type listPurposePaymentsInput struct {
	Status    string `query:"status" enum:"pending_approval,paid,rejected" doc:"Filter by status."`
	PurposeID string `query:"purposeId" format:"uuid" maxLength:"36" doc:"Filter by purpose ID."`
	SavingsPageParams
}

type approvePurposePaymentInput struct {
	response huma.Context
	SubmissionKey
	ExpectedVersion
	PaymentID value.ID `path:"paymentId" format:"uuid" maxLength:"36" doc:"Identifier of the payment."`
}

type rejectPurposePaymentInput struct {
	ExpectedVersion
	PaymentID value.ID `path:"paymentId" format:"uuid" maxLength:"36" doc:"Identifier of the payment."`
	Body      RejectRequest
}

func (h *Savings) registerDebitContracts(c app.Contracts) {
	h.registerDeductionContracts(c)
	h.registerWithdrawalContracts(c)
	h.registerPurposePaymentContracts(c)
	app.Handle[listDeductionPurposesInput, result[DeductionPurposePage]](c, "unit", "finance.purpose.read", huma.Operation{
		OperationID: "listDeductionPurposes", Method: nethttp.MethodGet, Path: "/savings/purposes",
		Tags: []string{"savings"}, Summary: "Daftar tujuan potongan",
		Description: "List deduction purposes by status.",
	}, h.listDeductionPurposes)
	app.Handle[createDeductionPurposeInput, result[DeductionPurpose]](c, "unit", "finance.purpose.propose", huma.Operation{
		OperationID: "createDeductionPurpose", Method: nethttp.MethodPost, Path: "/savings/purposes",
		Tags: []string{"savings"}, Summary: "Ajukan tujuan potongan",
		Description:   "Create deduction purpose. Problems: purpose-name-taken.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create deduction purpose request."},
	}, h.createDeductionPurpose)
	app.Handle[requestPurposeDeactivationInput, result[DeductionPurpose]](c, "unit", "finance.purpose.propose", huma.Operation{
		OperationID: "requestPurposeDeactivation", Method: nethttp.MethodPost, Path: "/savings/purposes/{purposeId}/deactivate",
		Tags: []string{"savings"}, Summary: "Ajukan penonaktifan tujuan",
		Description: "Request purpose deactivation. Problems: purpose-change-pending, purpose-state-invalid.",
		Errors:      ifMatchErrors(),
	}, h.requestPurposeDeactivation)
	app.Handle[requestPurposeReactivationInput, result[DeductionPurpose]](c, "unit", "finance.purpose.propose", huma.Operation{
		OperationID: "requestPurposeReactivation", Method: nethttp.MethodPost, Path: "/savings/purposes/{purposeId}/reactivate",
		Tags: []string{"savings"}, Summary: "Ajukan pengaktifan kembali tujuan",
		Description: "Request purpose reactivation. Problems: purpose-change-pending, purpose-state-invalid, purpose-name-taken.",
		Errors:      ifMatchErrors(),
	}, h.requestPurposeReactivation)
	app.Handle[approvePurposeChangeInput, result[DeductionPurpose]](c, "unit", "finance.purpose.approve", huma.Operation{
		OperationID: "approvePurposeChange", Method: nethttp.MethodPost, Path: "/savings/purposes/{purposeId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui perubahan tujuan",
		Description: "Approve purpose change. Problems: no-pending-change, same-person-refused.",
		Errors:      ifMatchErrors(),
	}, h.approvePurposeChange)
	app.Handle[rejectPurposeChangeInput, result[DeductionPurpose]](c, "unit", "finance.purpose.approve", huma.Operation{
		OperationID: "rejectPurposeChange", Method: nethttp.MethodPost, Path: "/savings/purposes/{purposeId}/reject",
		Tags: []string{"savings"}, Summary: "Tolak perubahan tujuan",
		Description: "Reject purpose change. Problems: no-pending-change, same-person-refused.",
		RequestBody: &huma.RequestBody{Description: "Reject request."},
		Errors:      ifMatchErrors(),
	}, h.rejectPurposeChange)

}

func (h *Savings) registerDeductionContracts(c app.Contracts) {
	app.Handle[createDeductionsInput, result[DeductionBatch]](c, "unit", "finance.deduction.create", huma.Operation{
		OperationID: "createDeductions", Method: nethttp.MethodPost, Path: "/savings/deductions",
		Tags: []string{"savings"}, Summary: "Ajukan potongan",
		Description:   "Create deductions. Problems: purpose-inactive, amount-above-purpose-limit, amount-above-deduction-limit, no-chargeable-students.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create deductions request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createDeductions)
	app.Handle[listDeductionsInput, result[DeductionPage]](c, "unit", "finance.deduction.read", huma.Operation{
		OperationID: "listDeductions", Method: nethttp.MethodGet, Path: "/savings/deductions",
		Tags: []string{"savings"}, Summary: "Daftar potongan",
		Description: "List deduction requests by status, account, batch, purpose or class.",
	}, h.listDeductions)
	responses := documentResponses()
	responses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[Deduction](), true, "")
	app.Handle[getDeductionInput, pdfOutput](c, "unit", "finance.deduction.read", huma.Operation{
		OperationID: "getDeduction", Method: nethttp.MethodGet, Path: "/savings/deductions/{deductionId}",
		Tags: []string{"savings"}, Summary: "Rincian potongan",
		Description: "Get deduction. Problems: not-approved (PDF only).",
		Errors:      []int{nethttp.StatusConflict},
		Responses:   responses,
	}, h.getDeduction)
	app.Handle[approveDeductionInput, result[Deduction]](c, "unit", "finance.deduction.approve", huma.Operation{
		OperationID: "approveDeduction", Method: nethttp.MethodPost, Path: "/savings/deductions/{deductionId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui potongan",
		Description: "Approve deduction. Problems: pin-incorrect, pin-not-set, pin-locked, guardian-not-linked, insufficient-balance, account-not-active, purpose-inactive, request-expired, request-not-pending, same-person-refused.",
		RequestBody: &huma.RequestBody{Description: "Desk decision request."},
		Errors:      ifMatchErrors(),
	}, h.approveDeduction)
	app.Handle[declineDeductionInput, result[Deduction]](c, "unit", "finance.deduction.approve", huma.Operation{
		OperationID: "declineDeduction", Method: nethttp.MethodPost, Path: "/savings/deductions/{deductionId}/decline",
		Tags: []string{"savings"}, Summary: "Tolak potongan",
		Description: "Decline deduction. Problems: pin-incorrect, pin-not-set, pin-locked, guardian-not-linked, request-not-pending.",
		RequestBody: &huma.RequestBody{Description: "Desk decision request."},
		Errors:      ifMatchErrors(),
	}, h.declineDeduction)
	app.Handle[cancelDeductionInput, result[Deduction]](c, "unit", "finance.deduction.cancel", huma.Operation{
		OperationID: "cancelDeduction", Method: nethttp.MethodPost, Path: "/savings/deductions/{deductionId}/cancel",
		Tags: []string{"savings"}, Summary: "Batalkan potongan",
		Description: "Cancel deduction. Problems: request-not-pending.",
		RequestBody: &huma.RequestBody{Description: "Cancel request."},
		Errors:      ifMatchErrors(),
	}, h.cancelDeduction)

}

func (h *Savings) registerWithdrawalContracts(c app.Contracts) {
	app.Handle[createWithdrawalInput, result[Withdrawal]](c, "unit", "finance.withdrawal.create", huma.Operation{
		OperationID: "createWithdrawal", Method: nethttp.MethodPost, Path: "/savings/withdrawals",
		Tags: []string{"savings"}, Summary: "Ajukan penarikan",
		Description:   "Create withdrawal. Problems: student-not-registered, student-status-unavailable, withdrawals-not-allowed, amount-above-withdrawal-limit, account-not-active, custody-account-not-yours.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create withdrawal request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createWithdrawal)
	app.Handle[listWithdrawalsInput, result[WithdrawalPage]](c, "unit", "finance.withdrawal.read", huma.Operation{
		OperationID: "listWithdrawals", Method: nethttp.MethodGet, Path: "/savings/withdrawals",
		Tags: []string{"savings"}, Summary: "Daftar penarikan",
		Description: "List withdrawals by status or savings account.",
	}, h.listWithdrawals)
	responses := documentResponses()
	responses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[Withdrawal](), true, "")
	app.Handle[getWithdrawalInput, pdfOutput](c, "unit", "finance.withdrawal.read", huma.Operation{
		OperationID: "getWithdrawal", Method: nethttp.MethodGet, Path: "/savings/withdrawals/{withdrawalId}",
		Tags: []string{"savings"}, Summary: "Rincian penarikan",
		Description: "Get withdrawal. Problems: not-approved (PDF only).",
		Errors:      []int{nethttp.StatusConflict},
		Responses:   responses,
	}, h.getWithdrawal)
	app.Handle[approveWithdrawalInput, result[Withdrawal]](c, "unit", "finance.withdrawal.approve", huma.Operation{
		OperationID: "approveWithdrawal", Method: nethttp.MethodPost, Path: "/savings/withdrawals/{withdrawalId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui penarikan",
		Description: "Approve withdrawal. Problems: as approveDeduction without purpose-inactive, plus insufficient-cash.",
		RequestBody: &huma.RequestBody{Description: "Desk decision request."},
		Errors:      ifMatchErrors(),
	}, h.approveWithdrawal)
	app.Handle[declineWithdrawalInput, result[Withdrawal]](c, "unit", "finance.withdrawal.approve", huma.Operation{
		OperationID: "declineWithdrawal", Method: nethttp.MethodPost, Path: "/savings/withdrawals/{withdrawalId}/decline",
		Tags: []string{"savings"}, Summary: "Tolak penarikan",
		Description: "Decline withdrawal. Problems: as declineDeduction.",
		RequestBody: &huma.RequestBody{Description: "Desk decision request."},
		Errors:      ifMatchErrors(),
	}, h.declineWithdrawal)
	app.Handle[cancelWithdrawalInput, result[Withdrawal]](c, "unit", "finance.withdrawal.cancel", huma.Operation{
		OperationID: "cancelWithdrawal", Method: nethttp.MethodPost, Path: "/savings/withdrawals/{withdrawalId}/cancel",
		Tags: []string{"savings"}, Summary: "Batalkan penarikan",
		Description: "Cancel withdrawal. Problems: request-not-pending.",
		RequestBody: &huma.RequestBody{Description: "Cancel request."},
		Errors:      ifMatchErrors(),
	}, h.cancelWithdrawal)

}

func (h *Savings) registerPurposePaymentContracts(c app.Contracts) {
	app.Handle[createPurposePaymentInput, result[PurposePayment]](c, "unit", "finance.purpose_payment.create", huma.Operation{
		OperationID: "createPurposePayment", Method: nethttp.MethodPost, Path: "/savings/purpose-payments",
		Tags: []string{"savings"}, Summary: "Ajukan pembayaran tujuan",
		Description:   "Create purpose payment. Problems: purpose-state-invalid, transfer-pair-not-allowed.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Create purpose payment request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createPurposePayment)
	app.Handle[listPurposePaymentsInput, result[PurposePaymentPage]](c, "unit", "finance.purpose_payment.read", huma.Operation{
		OperationID: "listPurposePayments", Method: nethttp.MethodGet, Path: "/savings/purpose-payments",
		Tags: []string{"savings"}, Summary: "Daftar pembayaran tujuan",
		Description: "List payments by purpose or status.",
	}, h.listPurposePayments)
	app.Handle[approvePurposePaymentInput, result[PurposePayment]](c, "unit", "finance.purpose_payment.approve", huma.Operation{
		OperationID: "approvePurposePayment", Method: nethttp.MethodPost, Path: "/savings/purpose-payments/{paymentId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui pembayaran tujuan",
		Description: "Approve purpose payment. Problems: exceeds-payable, insufficient-cash, request-not-pending, same-person-refused.",
		Errors:      ifMatchErrors(),
	}, h.approvePurposePayment)
	app.Handle[rejectPurposePaymentInput, result[PurposePayment]](c, "unit", "finance.purpose_payment.approve", huma.Operation{
		OperationID: "rejectPurposePayment", Method: nethttp.MethodPost, Path: "/savings/purpose-payments/{paymentId}/reject",
		Tags: []string{"savings"}, Summary: "Tolak pembayaran tujuan",
		Description: "Reject purpose payment. Problems: request-not-pending, same-person-refused.",
		RequestBody: &huma.RequestBody{Description: "Reject request."},
		Errors:      ifMatchErrors(),
	}, h.rejectPurposePayment)
}

// Resolve requires a single source for the students in a deduction batch.
func (in *createDeductionsInput) Resolve(huma.Context) []error {
	if (in.Body.AccountIDs == nil) == (in.Body.ClassGroupID == nil) {
		return []error{&huma.ErrorDetail{Location: "body.accountIds", Message: "Pilih daftar rekening atau satu kelas"}}
	}
	return nil
}

// TransformSchema exposes the same exclusive choice to generated clients.
func (*CreateDeductionsRequest) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	ids := schema.Properties["accountIds"].Items
	ids.Format = "uuid"
	ids.MaxLength = new(36)
	for _, name := range []string{"accountIds", "classGroupId"} {
		schema.OneOf = append(schema.OneOf, &huma.Schema{Type: huma.TypeObject, Required: []string{name}, Properties: map[string]*huma.Schema{name: schema.Properties[name]}})
	}
	return schema
}

func (in *approveDeductionInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *declineDeductionInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *approveWithdrawalInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *declineWithdrawalInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *createWithdrawalInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *createPurposePaymentInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (in *approvePurposePaymentInput) Resolve(ctx huma.Context) []error {
	in.response = ctx
	return nil
}
