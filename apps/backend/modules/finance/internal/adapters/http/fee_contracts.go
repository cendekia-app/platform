package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/danielgtaylor/huma/v2"
	"reflect"
)

type listFeePlansInput struct {
	FeePlanQuery
}
type createFeePlanInput struct {
	SubmissionKey
	Body FeePlanCreate
}
type updateFeePlanInput struct {
	ExpectedVersion
	FeePlanID value.ID `path:"feePlanId" format:"uuid"`
	Body      FeePlanPatch
}
type publishFeePlanInput struct {
	SubmissionKey
	ExpectedVersion
	FeePlanID value.ID `path:"feePlanId" format:"uuid"`
	Body      *FeeEmpty
}
type archiveFeePlanInput struct {
	SubmissionKey
	ExpectedVersion
	FeePlanID value.ID `path:"feePlanId" format:"uuid"`
	Body      *FeeEmpty
}
type listFeeReliefsInput struct {
	FeeReliefQuery
}
type proposeFeeReliefInput struct {
	SubmissionKey
	Body FeeReliefCreate
}
type decideFeeReliefInput struct {
	SubmissionKey
	ExpectedVersion
	FeeReliefID value.ID `path:"feeReliefId" format:"uuid"`
	Body        FeeDecision
}
type proposeFeeReliefRevocationInput struct {
	SubmissionKey
	ExpectedVersion
	FeeReliefID value.ID `path:"feeReliefId" format:"uuid"`
	Body        FeeReliefRevokeCreate
}
type decideFeeReliefRevocationInput struct {
	SubmissionKey
	ExpectedVersion
	FeeReliefID value.ID `path:"feeReliefId" format:"uuid"`
	Body        FeeDecision
}
type previewFeeBillRunInput struct {
	SubmissionKey
	Body FeeBillSelection
}
type issueFeeBillRunInput struct {
	SubmissionKey
	Body FeeBillIssue
}
type getFeeBillRunInput struct {
	BillRunID value.ID `path:"billRunId" format:"uuid"`
}
type resumeFeeBillRunInput struct {
	SubmissionKey
	ExpectedVersion
	BillRunID value.ID `path:"billRunId" format:"uuid"`
	Body      FeeBillRunResume
}
type issueEarlyFeeInvoicesInput struct {
	SubmissionKey
	Body FeeEarlyIssueCreate
}
type previewOpeningArrearsInput struct {
	SubmissionKey
	Body FeeOpeningPreviewCreate
}
type listOpeningArrearBatchesInput struct {
	FeeOpeningBatchQuery
}
type proposeOpeningArrearsInput struct {
	SubmissionKey
	Body FeeOpeningBatchCreate
}
type decideOpeningArrearsInput struct {
	SubmissionKey
	ExpectedVersion
	BatchID value.ID `path:"batchId" format:"uuid"`
	Body    FeeDecision
}
type listFeeInvoicesInput struct {
	FeeInvoiceQuery
}
type getFeeInvoiceInput struct {
	FeeInvoiceID value.ID `path:"feeInvoiceId" format:"uuid"`
}
type listFeePaymentsInput struct {
	FeePaymentQuery
}
type recordFeePaymentInput struct {
	SubmissionKey
	Body FeePaymentCreate
}
type recordFeePaymentSessionInput struct {
	SubmissionKey
	Body FeePaymentSessionCreate
}
type recordFeeContributionInput struct {
	SubmissionKey
	Body FeeContributionCreate
}
type listFeeCorrectionsInput struct {
	FeeCorrectionQuery
}
type proposeFeeCorrectionInput struct {
	SubmissionKey
	Body FeeCorrectionCreate
}
type decideFeeCorrectionInput struct {
	SubmissionKey
	ExpectedVersion
	FeeCorrectionID value.ID `path:"feeCorrectionId" format:"uuid"`
	Body            FeeDecision
}
type listFeeReceiptsInput struct {
	FeeReceiptQuery
}
type getFeeReceiptInput struct {
	Accept       string   `header:"Accept"`
	FeeReceiptID value.ID `path:"feeReceiptId" format:"uuid"`
}
type getFeeAgingInput struct {
	FeeAgingQuery
}
type getFeeMonthlySummaryInput struct {
	FeeMonthlySummaryQuery
}
type listGuardianFeeInvoicesInput struct {
	GuardianFeeQuery
}
type listGuardianFeeReceiptsInput struct {
	GuardianFeeQuery
}
type getGuardianFeeReceiptInput struct {
	Accept       string   `header:"Accept"`
	FeeReceiptID value.ID `path:"feeReceiptId" format:"uuid"`
}

func feeReceiptResponse(c app.Contracts) map[string]*huma.Response {
	responses := documentResponses()
	responses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[FeeReceipt](), true, "")
	return responses
}
func feeAccepted(c app.Contracts) map[string]*huma.Response {
	return map[string]*huma.Response{"202": {Description: "Penerbitan tagihan sedang berjalan", Content: map[string]*huma.MediaType{"application/json": {Schema: c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[FeeBillRun](), true, "")}}}}
}
func (h *Savings) registerFeeContracts(c app.Contracts) {
	app.Stub[listFeePlansInput, result[FeePlanPage]](c, "unit", "finance.fee_plan.read", huma.Operation{OperationID: "listFeePlans", Method: "GET", Path: "/fee-plans", Summary: "Lihat rencana biaya", Description: "List the unit plans with their schedules, target scopes and approval state.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[createFeePlanInput, result[FeePlan]](c, "unit", "finance.fee_plan.create", huma.Operation{OperationID: "createFeePlan", Method: "POST", Path: "/fee-plans", Summary: "Buat rencana biaya", Description: "Save a draft against the scoped fee rule. Problems: fee-not-authorised, fee-schedule-invalid, plan-scope-overlap, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[updateFeePlanInput, result[FeePlan]](c, "unit", "finance.fee_plan.update", huma.Operation{OperationID: "updateFeePlan", Method: "PATCH", Path: "/fee-plans/{feePlanId}", Summary: "Ubah rencana biaya", Description: "Edit the schedule, scope, title or amount of a draft. Problems: fee-state-conflict, fee-not-authorised, fee-schedule-invalid, plan-scope-overlap, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[publishFeePlanInput, result[FeePlan]](c, "unit", "finance.fee_plan.publish", huma.Operation{OperationID: "publishFeePlan", Method: "POST", Path: "/fee-plans/{feePlanId}/publish", Summary: "Terbitkan rencana biaya", Description: "Approve the current version of a draft. Problems: same-person-refused, fee-state-conflict, fee-not-authorised, plan-scope-overlap, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[archiveFeePlanInput, result[FeePlan]](c, "unit", "finance.fee_plan.archive", huma.Operation{OperationID: "archiveFeePlan", Method: "POST", Path: "/fee-plans/{feePlanId}/archive", Summary: "Arsipkan rencana biaya", Description: "Stop new billing from the plan while retaining its history. Problems: fee-state-conflict, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listFeeReliefsInput, result[FeeReliefPage]](c, "unit", "finance.fee_relief.read", huma.Operation{OperationID: "listFeeReliefs", Method: "GET", Path: "/fee-reliefs", Summary: "Lihat usulan keringanan", Description: "List scoped relief proposals, ranges, decisions and revocation state. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[proposeFeeReliefInput, result[FeeRelief]](c, "unit", "finance.fee_relief.propose", huma.Operation{OperationID: "proposeFeeRelief", Method: "POST", Path: "/fee-reliefs", Summary: "Ajukan keringanan biaya", Description: "Record one proposed relief for a pupil across a contiguous occurrence range. Problems: fee-state-conflict, fee-schedule-invalid, fee-not-authorised, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[decideFeeReliefInput, result[FeeRelief]](c, "unit", "finance.fee_relief.decide", huma.Operation{OperationID: "decideFeeRelief", Method: "POST", Path: "/fee-reliefs/{feeReliefId}/decide", Summary: "Putuskan keringanan biaya", Description: "Approve or reject a pending relief range in one decision. Problems: same-person-refused, fee-state-conflict, fee-not-authorised, child-processing-refused, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[proposeFeeReliefRevocationInput, result[FeeRelief]](c, "unit", "finance.fee_relief.propose", huma.Operation{OperationID: "proposeFeeReliefRevocation", Method: "POST", Path: "/fee-reliefs/{feeReliefId}/revoke-request", Summary: "Ajukan pencabutan keringanan", Description: "Request stopping an approved relief for unbilled occurrences from a stated month. Problems: fee-state-conflict, fee-schedule-invalid, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[decideFeeReliefRevocationInput, result[FeeRelief]](c, "unit", "finance.fee_relief.decide", huma.Operation{OperationID: "decideFeeReliefRevocation", Method: "POST", Path: "/fee-reliefs/{feeReliefId}/revoke-decide", Summary: "Putuskan pencabutan keringanan", Description: "Approve or reject a pending relief revocation for unbilled occurrences. Problems: same-person-refused, fee-state-conflict, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[previewFeeBillRunInput, result[FeeBillPreview]](c, "unit", "finance.fee_bill_run.preview", huma.Operation{OperationID: "previewFeeBillRun", Method: "POST", Path: "/fee-bill-runs/preview", Summary: "Periksa calon tagihan", Description: "Preview eligible and skipped pupils across a plan, class groups or selection. Problems: fee-not-authorised, fee-state-conflict, fee-schedule-invalid, audit-unavailable, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[issueFeeBillRunInput, result[FeeBillRun]](c, "unit", "finance.fee_bill_run.issue", huma.Operation{OperationID: "issueFeeBillRun", Method: "POST", Path: "/fee-bill-runs", Summary: "Terbitkan tagihan", Description: "Issue eligible rows in one logical run executed in <= 200-pupil chunks. Problems: preview-stale, bill-run-active, fee-schedule-invalid, fee-not-authorised, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}, Responses: feeAccepted(c)})
	app.Stub[getFeeBillRunInput, result[FeeBillRun]](c, "unit", "finance.fee_bill_run.read", huma.Operation{OperationID: "getFeeBillRun", Method: "GET", Path: "/fee-bill-runs/{billRunId}", Summary: "Lihat status penerbitan", Description: "Read chunk progress, counts, totals and status of a bill run. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[resumeFeeBillRunInput, result[FeeBillRun]](c, "unit", "finance.fee_bill_run.issue", huma.Operation{OperationID: "resumeFeeBillRun", Method: "POST", Path: "/fee-bill-runs/{billRunId}/resume", Summary: "Lanjutkan penerbitan tagihan", Description: "Safely resume uncommitted chunks of a paused bill run. Problems: fee-state-conflict, preview-stale, fee-not-authorised, child-processing-refused, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}, Responses: feeAccepted(c)})
	app.Stub[issueEarlyFeeInvoicesInput, result[FeeEarlyIssueResult]](c, "unit", "finance.fee_bill_run.issue", huma.Operation{OperationID: "issueEarlyFeeInvoices", Method: "POST", Path: "/fee-invoices/early-issue", Summary: "Terbitkan tagihan di muka", Description: "Issue 1–12 future occurrences early for one currently active pupil on request. Problems: early-issue-not-allowed, fee-state-conflict, fee-schedule-invalid, fee-not-authorised, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[previewOpeningArrearsInput, result[FeeOpeningPreview]](c, "unit", "finance.fee_opening_arrear.propose", huma.Operation{OperationID: "previewOpeningArrears", Method: "POST", Path: "/fee-opening-arrears/preview", Summary: "Periksa tunggakan awal", Description: "Preview up to 200 opening arrears from a prior school book before proposal. Problems: fee-not-authorised, fee-schedule-invalid, audit-unavailable, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listOpeningArrearBatchesInput, result[FeeOpeningBatchPage]](c, "unit", "finance.fee_opening_arrear.read", huma.Operation{OperationID: "listOpeningArrearBatches", Method: "GET", Path: "/fee-opening-arrears", Summary: "Lihat daftar tunggakan awal", Description: "List proposed, approved and rejected opening-arrear onboarding batches. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[proposeOpeningArrearsInput, result[FeeOpeningBatch]](c, "unit", "finance.fee_opening_arrear.propose", huma.Operation{OperationID: "proposeOpeningArrears", Method: "POST", Path: "/fee-opening-arrears", Summary: "Ajukan tunggakan awal", Description: "Submit a reviewed opening-arrear batch with cutoff date and evidence reference. Problems: preview-stale, fee-not-authorised, fee-schedule-invalid, opening-arrear-duplicate, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[decideOpeningArrearsInput, result[FeeOpeningBatch]](c, "unit", "finance.fee_opening_arrear.decide", huma.Operation{OperationID: "decideOpeningArrears", Method: "POST", Path: "/fee-opening-arrears/{batchId}/decide", Summary: "Putuskan tunggakan awal", Description: "Approve or reject a pending opening-arrear batch and post approved receivables. Problems: same-person-refused, fee-state-conflict, fee-not-authorised, opening-arrear-duplicate, child-processing-refused, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listFeeInvoicesInput, result[FeeInvoicePage]](c, "unit", "finance.fee_invoice.read", huma.Operation{OperationID: "listFeeInvoices", Method: "GET", Path: "/fee-invoices", Summary: "Lihat tagihan murid", Description: "List scoped invoices at current or posted balances, filterable by kind and run. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[getFeeInvoiceInput, result[FeeInvoice]](c, "unit", "finance.fee_invoice.read", huma.Operation{OperationID: "getFeeInvoice", Method: "GET", Path: "/fee-invoices/{feeInvoiceId}", Summary: "Lihat rincian tagihan", Description: "Read the latest committed balance and issue details for one invoice. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listFeePaymentsInput, result[FeePaymentPage]](c, "unit", "finance.fee_payment.read", huma.Operation{OperationID: "listFeePayments", Method: "GET", Path: "/fee-payments", Summary: "Lihat pembayaran tercatat", Description: "List scoped payments and their allocation, session and reversal state. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[recordFeePaymentInput, result[FeePayment]](c, "unit", "finance.fee_payment.record", huma.Operation{OperationID: "recordFeePayment", Method: "POST", Path: "/fee-payments", Summary: "Simpan pembayaran", Description: "Apply a verified single-pupil desk collection and commit its receipt. Problems: fee-not-authorised, bank-credit-duplicate, bank-credit-unverified, allocation-invalid, custody-unavailable, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[recordFeePaymentSessionInput, result[FeePaymentSession]](c, "unit", "finance.fee_payment.record", huma.Operation{OperationID: "recordFeePaymentSession", Method: "POST", Path: "/fee-payment-sessions", Summary: "Simpan pembayaran beberapa anak", Description: "Apply one verified same-unit collection split across 2–6 pupils atomically. Problems: fee-not-authorised, bank-credit-duplicate, bank-credit-unverified, allocation-invalid, custody-unavailable, child-processing-refused, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[recordFeeContributionInput, result[FeeReceipt]](c, "unit", "finance.fee_contribution.record", huma.Operation{OperationID: "recordFeeContribution", Method: "POST", Path: "/fee-contributions", Summary: "Catat sumbangan sukarela", Description: "Record received voluntary money in its own stream. Problems: fee-not-authorised, bank-credit-duplicate, bank-credit-unverified, custody-unavailable, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[listFeeCorrectionsInput, result[FeeCorrectionPage]](c, "unit", "finance.fee_correction.read", huma.Operation{OperationID: "listFeeCorrections", Method: "GET", Path: "/fee-corrections", Summary: "Lihat usulan koreksi", Description: "List restricted correction requests and decisions. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[proposeFeeCorrectionInput, result[FeeCorrection]](c, "unit", "finance.fee_correction.propose", huma.Operation{OperationID: "proposeFeeCorrection", Method: "POST", Path: "/fee-corrections", Summary: "Ajukan koreksi", Description: "Record proposed evidence for a credit or reversal. Problems: fee-state-conflict, allocation-invalid, session-reversal-required, dependency-unavailable.", DefaultStatus: 201, Errors: []int{409, 406, 428}})
	app.Stub[decideFeeCorrectionInput, result[FeeCorrection]](c, "unit", "finance.fee_correction.decide", huma.Operation{OperationID: "decideFeeCorrection", Method: "POST", Path: "/fee-corrections/{feeCorrectionId}/decide", Summary: "Putuskan koreksi", Description: "Decide a pending correction and post the approved adjustment. Problems: same-person-refused, fee-state-conflict, allocation-invalid, session-reversal-required, custody-unavailable, dependency-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listFeeReceiptsInput, result[FeeReceiptPage]](c, "unit", "finance.fee_receipt.read", huma.Operation{OperationID: "listFeeReceipts", Method: "GET", Path: "/fee-receipts", Summary: "Lihat kuitansi tercatat", Description: "List receipts in the caller’s allowed unit and relation. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[getFeeReceiptInput, result[FeeReceipt]](c, "unit", "finance.fee_receipt.read", huma.Operation{OperationID: "getFeeReceipt", Method: "GET", Path: "/fee-receipts/{feeReceiptId}", Summary: "Lihat kuitansi", Description: "Read a numbered staff receipt as JSON or PDF. Problems: audit-unavailable, receipt-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}, Responses: feeReceiptResponse(c)})
	app.Stub[getFeeAgingInput, result[FeeAging]](c, "unit", "finance.fee_aging.read", huma.Operation{OperationID: "getFeeAging", Method: "GET", Path: "/fee-aging", Summary: "Lihat umur tunggakan", Description: "Summarise unpaid balances by aging bucket and origin at the report date. Problems: fee-schedule-invalid, audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[getFeeMonthlySummaryInput, result[FeeMonthlySummary]](c, "unit", "finance.fee_aging.read", huma.Operation{OperationID: "getFeeMonthlySummary", Method: "GET", Path: "/fee-monthly-summary", Summary: "Lihat ringkasan bulanan", Description: "Summarise monthly receivable roll-forward, collections, credits and lock state. Problems: fee-schedule-invalid, audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listGuardianFeeInvoicesInput, result[GuardianInvoicePage]](c, "unit", "finance.guardian_fee_invoice.read", huma.Operation{OperationID: "listGuardianFeeInvoices", Method: "GET", Path: "/guardian-fee-invoices", Summary: "Lihat tagihan anak", Description: "List current bills for authorised linked children. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[listGuardianFeeReceiptsInput, result[FeeReceiptPage]](c, "unit", "finance.guardian_fee_receipt.read", huma.Operation{OperationID: "listGuardianFeeReceipts", Method: "GET", Path: "/guardian-fee-receipts", Summary: "Lihat kuitansi anak", Description: "List receipts for authorised linked children. Problems: audit-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}})
	app.Stub[getGuardianFeeReceiptInput, result[FeeReceipt]](c, "unit", "finance.guardian_fee_receipt.read", huma.Operation{OperationID: "getGuardianFeeReceipt", Method: "GET", Path: "/guardian-fee-receipts/{feeReceiptId}", Summary: "Buka kuitansi anak", Description: "Read a receipt for one authorised child as JSON or PDF. Problems: audit-unavailable, receipt-unavailable.", DefaultStatus: 200, Errors: []int{409, 406, 428}, Responses: feeReceiptResponse(c)})
}
