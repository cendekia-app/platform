package http

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/danielgtaylor/huma/v2"
	"strings"
)

func feeOperation[I, O any](h *Savings, c app.Contracts, permission string, op huma.Operation) {
	if h.Fees == nil {
		app.Stub[I, result[O]](c, "unit", permission, op)
		return
	}
	app.Handle[I, result[O]](c, "unit", permission, op, func(ctx context.Context, in *I) (*result[O], error) {
		if err := h.Fees.Authorize(ctx, permission, op.Method != "GET"); err != nil {
			return nil, feeProblem(err)
		}
		if permission == "finance.fee_invoice.read" || strings.HasPrefix(permission, "finance.fee_bill_run.") || permission == "finance.fee_payment.record" || permission == "finance.fee_receipt.read" || permission == "finance.fee_payment.read" || strings.HasPrefix(permission, "finance.fee_correction.") || permission == "finance.fee_aging.read" || strings.HasPrefix(permission, "finance.guardian_fee_") || strings.HasPrefix(permission, "finance.fee_plan.") || strings.HasPrefix(permission, "finance.fee_relief.") {
			cmd := application.FeeCommand{Operation: op.OperationID, Permission: permission, Read: op.Method == "GET"}
			if !bindFee(&cmd, in) {
				return nil, feeProblem(application.FeeInvalid)
			}
			raw, e := h.Fees.Execute(ctx, cmd)
			if e != nil {
				return nil, feeProblem(e)
			}
			var response result[O]
			if e = json.Unmarshal(raw, &response.Body); e != nil {
				return nil, feeProblem(e)
			}
			return &response, nil
		}
		if strings.HasPrefix(permission, "finance.fee_opening_arrear.") || permission == "finance.fee_payment.record" || permission == "finance.fee_contribution.record" {
			return nil, feeProblem(application.FeeCustodyUnavailable)
		}
		return nil, feeProblem(application.FeeUnauthorised)
	})
}

func feeProblem(err error) error {
	var code application.FeeError
	if !errors.As(err, &code) {
		code = application.FeeDependency
	}
	status, title := 503, "Perubahan belum tersimpan. Coba lagi"
	switch code {
	case application.FeeAllocationInvalid:
		status, title = 422, "Periksa jumlah pembayaran dan sisa tagihan"
	case "bank-credit-duplicate":
		status, title = 409, "Transfer ini sudah tercatat"
	case "bank-credit-unverified":
		status, title = 422, "Pastikan dana sudah masuk ke rekening sekolah"
	case "session-reversal-required":
		status, title = 409, "Pembayaran beberapa anak harus dibatalkan satu sesi"
	case "preview-stale", application.FeeConflict, "idempotency-conflict", "plan-scope-overlap":
		status, title = 409, "Data sudah berubah. Muat ulang halaman"
	case application.FeeVersion:
		status, title = 412, "Data sudah berubah. Muat ulang halaman"
	case application.FeeInvalid:
		status, title = 422, "Periksa tahun ajaran, periode, dan tanggal"
	case application.FeeMaker:
		status, title = 422, "Persetujuan harus dilakukan petugas lain"
	case "child-processing-refused":
		status, title = 422, "Dasar pencatatan data murid belum terverifikasi"
	case application.FeeNotFound:
		status, title = 404, "Data tidak ditemukan"
	case "module-not-active":
		status, title = 403, "Modul keuangan belum aktif"
	case "module-read-only", application.FeeReadOnly:
		status, title = 403, "Tagihan hanya dapat dilihat saat ini"
	case application.FeeForbidden:
		status, title = 403, "Anda tidak punya akses"
	case application.FeeUnauthorised:
		status, title = 422, "Unit ini belum diizinkan memungut biaya tersebut"
	case application.FeeCustodyUnavailable:
		status, title = 409, "Kas atau rekening tujuan tidak tersedia"
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(code), Status: status, Title: title}
}
func bindFee(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
	case *listFeePlansInput:
		cmd.Input = v.FeePlanQuery
	case *createFeePlanInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *updateFeePlanInput:
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeePlanID
		cmd.Input = v.Body
	case *publishFeePlanInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeePlanID
		cmd.Input = v.Body
	case *archiveFeePlanInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeePlanID
		cmd.Input = v.Body
	case *listFeeReliefsInput:
		cmd.Input = v.FeeReliefQuery
	case *proposeFeeReliefInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *decideFeeReliefInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeReliefID
		cmd.Input = v.Body
	case *proposeFeeReliefRevocationInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeReliefID
		cmd.Input = v.Body
	case *decideFeeReliefRevocationInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeReliefID
		cmd.Input = v.Body
	case *previewFeeBillRunInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *issueFeeBillRunInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *getFeeBillRunInput:
		cmd.Target = v.BillRunID
	case *resumeFeeBillRunInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.BillRunID
		cmd.Input = v.Body
	case *issueEarlyFeeInvoicesInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *previewOpeningArrearsInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *listOpeningArrearBatchesInput:
		cmd.Input = v.FeeOpeningBatchQuery
	case *proposeOpeningArrearsInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *decideOpeningArrearsInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.BatchID
		cmd.Input = v.Body
	case *listFeeInvoicesInput:
		cmd.Input = v.FeeInvoiceQuery
	case *getFeeInvoiceInput:
		cmd.Target = v.FeeInvoiceID
	case *listFeePaymentsInput:
		cmd.Input = v.FeePaymentQuery
	case *recordFeePaymentInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *recordFeePaymentSessionInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *recordFeeContributionInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *listFeeCorrectionsInput:
		cmd.Input = v.FeeCorrectionQuery
	case *proposeFeeCorrectionInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *decideFeeCorrectionInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeCorrectionID
		cmd.Input = v.Body
	case *listFeeReceiptsInput:
		cmd.Input = v.FeeReceiptQuery
	case *getFeeReceiptInput:
		cmd.Target = v.FeeReceiptID
	case *getFeeAgingInput:
		cmd.Input = v.FeeAgingQuery
	case *getFeeMonthlySummaryInput:
		cmd.Input = v.FeeMonthlySummaryQuery
	case *listGuardianFeeInvoicesInput:
		cmd.Input = v.GuardianFeeQuery
	case *listGuardianFeeReceiptsInput:
		cmd.Input = v.GuardianFeeQuery
	case *getGuardianFeeReceiptInput:
		cmd.Target = v.FeeReceiptID
	default:
		return false
	}
	return true
}

func registerFeeReceipt(h *Savings, c app.Contracts, permission string, op huma.Operation) {
	if h.Fees == nil {
		app.Stub[getFeeReceiptInput, result[FeeReceipt]](c, "unit", permission, op)
		return
	}
	app.Handle[getFeeReceiptInput, pdfOutput](c, "unit", permission, op, func(ctx context.Context, in *getFeeReceiptInput) (*pdfOutput, error) {
		if e := h.Fees.Authorize(ctx, permission, false); e != nil {
			return nil, feeProblem(e)
		}
		raw, e := h.Fees.Execute(ctx, application.FeeCommand{Operation: op.OperationID, Permission: permission, Read: true, Target: in.FeeReceiptID})
		if e != nil {
			return nil, feeProblem(e)
		}
		if in.Accept == pdfType {
			var r FeeReceipt
			if e = json.Unmarshal(raw, &r); e != nil {
				return nil, feeProblem(e)
			}
			return reportDocument(pdfType, application.FeePDF(r)), nil
		}
		return reportDocument("application/json", raw), nil
	})
}
