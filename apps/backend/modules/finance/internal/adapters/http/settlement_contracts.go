package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type createCollectionRefundInput struct {
	SubmissionKey
	Body a.CollectionRefundCreate
}
type decideCollectionRefundInput struct {
	SubmissionKey
	ExpectedVersion
	RefundID value.ID `path:"collectionRefundId" format:"uuid" maxLength:"36"`
	Body     a.FeeDecision
}
type retryGatewayReconciliationInput struct {
	SubmissionKey
	Body a.GatewayReportRequest
}

func (h *Savings) registerSettlements(c app.Contracts) {
	feeOperation[a.CollectionRefundQuery, a.CollectionRefundPage](h, c, "finance.collection_refund.read", huma.Operation{
		OperationID: "listCollectionRefunds", Method: "GET", Path: "/collection-refunds", Summary: "Periksa pengembalian dana", Description: "Read original payments, reservations and verified outcomes at this school.", DefaultStatus: 200})
	feeOperation[createCollectionRefundInput, a.CollectionRefund](h, c, "finance.collection_refund.create", huma.Operation{
		OperationID: "createCollectionRefund", Method: "POST", Path: "/collection-refunds", Summary: "Ajukan pengembalian dana", Description: "Reserve available excess for a return through the original channel. Problems: refund-unavailable, idempotency-conflict.", DefaultStatus: 201, Errors: []int{409}})
	feeOperation[decideCollectionRefundInput, a.CollectionRefund](h, c, "finance.collection_refund.decide", huma.Operation{
		OperationID: "decideCollectionRefund", Method: "POST", Path: "/collection-refunds/{collectionRefundId}/decide", Summary: "Putuskan pengembalian dana", Description: "Approve or reject the version shown. Approval never sends funds. Problems: refund-maker, idempotency-conflict.", DefaultStatus: 200, Errors: []int{409, 412}})
	feeOperation[a.GatewayHistoryQuery, a.GatewaySettlementPage](h, c, "finance.gateway_settlement.read", huma.Operation{
		OperationID: "listGatewaySettlements", Method: "GET", Path: "/gateway-settlements", Summary: "Periksa dana masuk dari penyedia pembayaran", Description: "List gross amounts, costs, withheld returns and matching bank credits.", DefaultStatus: 200})
	feeOperation[a.GatewayReconciliationQuery, a.GatewayReconciliationPage](h, c, "finance.gateway_reconciliation.read", huma.Operation{
		OperationID: "listGatewayReconciliations", Method: "GET", Path: "/gateway-reconciliations", Summary: "Periksa selisih pembayaran daring", Description: "Read dated comparisons of merchant evidence, school receipts, journal entries and statement credits.", DefaultStatus: 200})
	feeOperation[retryGatewayReconciliationInput, a.GatewayReportResult](h, c, "finance.gateway_reconciliation.retry", huma.Operation{
		OperationID: "retryGatewayReconciliation", Method: "POST", Path: "/gateway-reconciliations/retry", Summary: "Periksa ulang laporan penyedia pembayaran", Description: "Read a verified merchant report and compare with school records. Problems: gateway-unavailable, idempotency-conflict.", DefaultStatus: 200, Errors: []int{409, 503}})
}
