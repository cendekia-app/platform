package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func feeOperation[I, O any](h *Savings, c app.Contracts, permission string, op huma.Operation) {
	if h.Fees == nil {
		app.Stub[I, result[O]](c, "unit", permission, op)
		return
	}
	app.Handle[I, result[O]](c, "unit", permission, op, func(ctx context.Context, in *I) (*result[O], error) {
		var response result[O]
		if e := feeCall(ctx, h, permission, op, in, &response.Body); e != nil {
			return nil, e
		}
		return &response, nil
	})
}

// feeRun answers 201 or 200 when the run is finished and 202 while pupils remain.
func feeRun[I any](h *Savings, c app.Contracts, op huma.Operation) {
	const permission = "finance.fee_bill_run.issue"
	type output struct {
		Status int
		Body   FeeBillRun
	}
	if h.Fees == nil {
		app.Stub[I, output](c, "unit", permission, op)
		return
	}
	app.Handle[I, output](c, "unit", permission, op, func(ctx context.Context, in *I) (*output, error) {
		out := output{Status: op.DefaultStatus}
		if e := feeCall(ctx, h, permission, op, in, &out.Body); e != nil {
			return nil, e
		}
		if out.Body.Status != "completed" {
			out.Status = nethttp.StatusAccepted
		}
		return &out, nil
	})
}

func feeCall(ctx context.Context, h *Savings, permission string, op huma.Operation, in, out any) error {
	if err := h.Fees.Authorize(ctx, permission, op.Method != nethttp.MethodGet); err != nil {
		return feeProblem(err)
	}
	if op.OperationID == "confirmFeeStatementLine" {
		if err := h.Fees.Authorize(ctx, "finance.gateway_bank_import.create", true); err != nil {
			return feeProblem(err)
		}
	}
	var replayed bool
	cmd := application.FeeCommand{Operation: op.OperationID, Permission: permission, Read: op.Method == nethttp.MethodGet, Replayed: &replayed}
	if !bindFee(&cmd, in) {
		return feeProblem(application.FeeInvalid)
	}
	raw, e := h.Fees.Execute(ctx, cmd)
	if e != nil {
		return feeProblem(e)
	}
	switch v := in.(type) {
	case *importFeeStatementInput:
		markReplay(v.response, replayed)
	case *confirmFeeStatementLineInput:
		markReplay(v.response, replayed)
	}
	if e = json.Unmarshal(raw, out); e != nil {
		return feeProblem(e)
	}
	return nil
}

func feeProblem(err error) error {
	var code application.FeeError
	if !errors.As(err, &code) {
		code = application.FeeDependency
	}
	p, ok := feeProblems[code]
	if !ok {
		p.status = 503
		p.title = "Perubahan belum tersimpan. Coba lagi"
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(code), Status: p.status, Title: p.title}
}

var feeProblems = map[application.FeeError]struct {
	status int
	title  string
}{
	"refund-unavailable":              {409, "Jumlah yang bisa dikembalikan sudah berubah"},
	"refund-maker":                    {403, "Pengembalian dana perlu disetujui orang lain"},
	"bank-for-settlement":             {409, "Rekening ini khusus untuk dana dari penyedia pembayaran"},
	application.InvalidSignature:      {401, "Pemberitahuan pembayaran tidak sah"},
	application.GatewayUnavailable:    {503, "Petunjuk pembayaran belum tersedia. Coba lagi"},
	application.FeeAllocationInvalid:  {422, "Periksa jumlah pembayaran dan sisa tagihan"},
	"bank-statement-invalid":          {422, "Periksa rekening, tanggal, referensi, dan jumlah di berkas mutasi"},
	"bank-statement-conflict":         {409, "Tanggal atau jumlah berbeda untuk referensi yang sama. Periksa mutasi bank"},
	"bank-credit-duplicate":           {409, "Transfer ini sudah tercatat"},
	"bank-credit-unverified":          {422, "Pastikan dana sudah masuk ke rekening sekolah"},
	"session-reversal-required":       {409, "Pembayaran beberapa anak harus dibatalkan satu sesi"},
	"preview-stale":                   {409, "Data berubah sejak diperiksa. Periksa lagi sebelum melanjutkan"},
	"opening-arrear-duplicate":        {409, "Referensi tunggakan awal sudah tercatat"},
	"bill-run-active":                 {409, "Penerbitan sebelumnya untuk biaya dan periode ini belum selesai. Periksa lagi untuk melanjutkannya"},
	"bill-run-too-large":              {409, "Jumlah tagihan dalam satu penerbitan melebihi 2.000. Pilih lebih sedikit kelas lalu periksa lagi"},
	application.FeeConflict:           {409, "Data sudah berubah. Muat ulang halaman"},
	"idempotency-conflict":            {409, "Data sudah berubah. Muat ulang halaman"},
	"plan-scope-overlap":              {409, "Sudah ada biaya sejenis untuk tingkat ini"},
	application.FeeVersion:            {412, "Data sudah berubah. Muat ulang halaman"},
	application.FeeInvalid:            {422, "Periksa tahun ajaran, periode, dan tanggal"},
	application.FeeDueEarly:           {422, "Jatuh tempo terlalu awal. Buku hari itu sudah ditutup"},
	application.FeeMaker:              {422, "Persetujuan harus dilakukan petugas lain"},
	"child-processing-refused":        {422, "Dasar pencatatan data murid belum terverifikasi"},
	application.FeeNotFound:           {404, "Data tidak ditemukan"},
	"module-not-active":               {403, "Modul keuangan belum aktif"},
	"module-read-only":                {403, "Tagihan hanya dapat dilihat saat ini"},
	application.FeeReadOnly:           {403, "Tagihan hanya dapat dilihat saat ini"},
	application.FeeForbidden:          {403, "Anda tidak punya akses"},
	application.FeeUnauthorised:       {422, "Unit ini belum diizinkan memungut biaya tersebut"},
	application.FeeHandoverOpen:       {409, "Setoran sebelumnya belum selesai dihitung"},
	application.FeeCreditLeavesMoney:  {409, "Sisa tagihan murid tidak cukup untuk pembayaran yang dikoreksi. Catat ulang pembayaran itu dulu"},
	application.FeePaymentHeld:        {409, "Pembayaran yang dikoreksi pada tagihan ini belum dicatat ulang. Selesaikan dari menu Koreksi"},
	application.FeeCountPending:       {409, "Sebagian catatan baru bisa dilihat setelah uang tunai selesai dihitung"},
	application.FeeCashMoved:          {409, "Uang tunainya sudah disetor. Pembatalan hanya bisa selama uang masih di petugas penerima"},
	application.FeeCashEmpty:          {422, "Belum ada uang tunai untuk disetor"},
	application.FeeCustodyUnavailable: {409, "Kas atau rekening tujuan tidak tersedia"},
}

func bindFee(cmd *application.FeeCommand, input any) bool {
	return bindPlan(cmd, input) || bindBill(cmd, input) || bindGateway(cmd, input) || bindCollection(cmd, input) || bindReceipt(cmd, input) || bindCash(cmd, input)
}
func bindCash(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
	case *listFeeCashInput:
	case *listFeeHandoversInput:
		cmd.Input = v.FeeHandoverQuery
	case *listFeeDepositsInput:
		cmd.Input = v.FeeDepositQuery
	case *submitFeeHandoverInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	case *countFeeHandoverInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeHandoverID
		cmd.Input = v.Body
	case *resolveFeeHandoverInput:
		cmd.Key = v.IdempotencyKey
		cmd.Version = cashVersion(v.IfMatch)
		cmd.Target = v.FeeHandoverID
		cmd.Input = v.Body
	case *recordFeeDepositInput:
		cmd.Key = v.IdempotencyKey
		cmd.Input = v.Body
	default:
		return false
	}
	return true
}
func bindPlan(cmd *application.FeeCommand, input any) bool {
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
	default:
		return false
	}
	return true
}
func bindBill(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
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
	default:
		return false
	}
	return true
}
func bindGateway(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
	case *importFeeStatementInput:
		cmd.Key, cmd.Input = v.IdempotencyKey, v.Body
	case *retryGatewayReconciliationInput:
		cmd.Key, cmd.Input = v.IdempotencyKey, v.Body
	case *application.CollectionRefundQuery:
		cmd.Input = *v
	case *application.GatewayReconciliationQuery:
		cmd.Input = *v
	case *application.GatewayHistoryQuery:
		cmd.Input = *v
	case *createCollectionRefundInput:
		cmd.Key, cmd.Input = v.IdempotencyKey, v.Body
	case *decideCollectionRefundInput:
		cmd.Key, cmd.Input, cmd.Version, cmd.Target = v.IdempotencyKey, v.Body, cashVersion(v.IfMatch), v.RefundID
	case *application.GatewayQuery:
		cmd.Input = *v
	case *listFeeStatementLinesInput:
		cmd.Input = v.FeeStatementQuery
	case *confirmFeeStatementLineInput:
		cmd.Key, cmd.Target, cmd.Version, cmd.Input = v.IdempotencyKey, v.LineID, cashVersion(v.IfMatch), v.Body
	default:
		return false
	}
	return true
}
func bindCollection(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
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
	default:
		return false
	}
	return true
}
func bindReceipt(cmd *application.FeeCommand, input any) bool {
	switch v := input.(type) {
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
