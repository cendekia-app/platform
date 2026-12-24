package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type (
	FeeCashList        = application.FeeCashList
	FeeCashPocket      = application.FeeCashPocket
	FeeHandoverQuery   = application.FeeHandoverQuery
	FeeHandoverCreate  = application.FeeHandoverCreate
	FeeHandoverCount   = application.FeeHandoverCount
	FeeHandoverResolve = application.FeeHandoverResolve
	FeeHandover        = application.FeeHandover
	FeeHandoverPage    = application.FeeHandoverPage
	FeeDepositQuery    = application.FeeDepositQuery
	FeeDepositCreate   = application.FeeDepositCreate
	FeeDeposit         = application.FeeDeposit
	FeeDepositPage     = application.FeeDepositPage
)

type listFeeCashInput struct{}
type listFeeHandoversInput struct {
	FeeHandoverQuery
}
type listFeeDepositsInput struct {
	FeeDepositQuery
}
type submitFeeHandoverInput struct {
	SubmissionKey
	Body FeeHandoverCreate
}
type countFeeHandoverInput struct {
	SubmissionKey
	ExpectedVersion
	FeeHandoverID value.ID `path:"feeHandoverId" format:"uuid" maxLength:"36"`
	Body          FeeHandoverCount
}
type resolveFeeHandoverInput struct {
	SubmissionKey
	ExpectedVersion
	FeeHandoverID value.ID `path:"feeHandoverId" format:"uuid" maxLength:"36"`
	Body          FeeHandoverResolve
}
type recordFeeDepositInput struct {
	SubmissionKey
	Body FeeDepositCreate
}

func (h *Savings) registerFeeCash(c app.Contracts) {
	errs := []int{409, 406, 428}
	feeOperation[listFeeCashInput, FeeCashList](h, c, "finance.fee_cash.read", huma.Operation{OperationID: "listFeeCash", Method: "GET", Path: "/fee-cash", Summary: "Lihat kas iuran", Description: "Where fee and contribution money is held. A teller sees only their own cash. Problems: custody-unavailable, audit-unavailable.", DefaultStatus: 200, Errors: errs})
	feeOperation[listFeeHandoversInput, FeeHandoverPage](h, c, "finance.fee_cash.read", huma.Operation{OperationID: "listFeeHandovers", Method: "GET", Path: "/fee-handovers", Summary: "Lihat setoran kas iuran", Description: "Newest first. A teller sees only their own. The recorded amount is left out while the reader may still count it. Problems: custody-unavailable, audit-unavailable.", DefaultStatus: 200, Errors: errs})
	feeOperation[submitFeeHandoverInput, FeeHandover](h, c, "finance.fee_handover.submit", huma.Operation{OperationID: "submitFeeHandover", Method: "POST", Path: "/fee-handovers", Summary: "Setor kas iuran", Description: "Offer all of the caller's cash in one stream for counting. Problems: fee-cash-empty, fee-handover-open, custody-unavailable.", DefaultStatus: 201, Errors: errs})
	feeOperation[countFeeHandoverInput, FeeHandover](h, c, "finance.fee_handover.count", huma.Operation{OperationID: "countFeeHandover", Method: "POST", Path: "/fee-handovers/{feeHandoverId}/count", Summary: "Hitung setoran kas iuran", Description: "Record a blind count by someone other than the holder. A match moves the cash to the safe; a difference moves nothing. Problems: same-person-refused, fee-state-conflict, version-conflict, custody-unavailable.", DefaultStatus: 200, Errors: errs})
	feeOperation[resolveFeeHandoverInput, FeeHandover](h, c, "finance.fee_handover.resolve", huma.Operation{OperationID: "resolveFeeHandover", Method: "POST", Path: "/fee-handovers/{feeHandoverId}/resolve", Summary: "Putuskan selisih setoran", Description: "Accept a short count, leaving the rest on the holder, or return the cash to the holder. Problems: same-person-refused, fee-state-conflict, version-conflict, custody-unavailable.", DefaultStatus: 200, Errors: errs})
	feeOperation[listFeeDepositsInput, FeeDepositPage](h, c, "finance.fee_deposit.read", huma.Operation{OperationID: "listFeeDeposits", Method: "GET", Path: "/fee-deposits", Summary: "Lihat setoran ke bank", Description: "Safe cash paid into the bank, newest first. Problems: custody-unavailable, audit-unavailable.", DefaultStatus: 200, Errors: errs})
	feeOperation[recordFeeDepositInput, FeeDeposit](h, c, "finance.fee_deposit.record", huma.Operation{OperationID: "recordFeeDeposit", Method: "POST", Path: "/fee-deposits", Summary: "Setor kas iuran ke bank", Description: "Move safe cash of one stream to a school bank account. Problems: custody-unavailable, bank-credit-duplicate.", DefaultStatus: 201, Errors: errs})
}
