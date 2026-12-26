// Package application coordinates purchasing and inventory within one school.
package application

const (
	ListPurchases            = "procurement.request.read"
	SetPurchaseRules         = "procurement.rules.update"
	RequestPurchase          = "procurement.request.create"
	DecidePurchase           = "procurement.request.approve"
	RecordFoundationDecision = "procurement.foundation.record"
	OrderPurchase            = "procurement.order.create"
	ReceivePurchase          = "procurement.delivery.create"
	InvoicePurchase          = "procurement.invoice.create"
	RecordPurchasePayment    = "procurement.payment.create"
	CorrectPurchasePayment   = "procurement.payment.correct"
	ReviewPurchaseCorrection = "procurement.payment.approve"
	ListSchoolGoods          = "procurement.goods.read"
	RegisterSchoolGoods      = "procurement.goods.create"
	MoveSchoolGoods          = "procurement.goods.update"
	LendSchoolGoods          = "procurement.loan.create"
	ReturnSchoolGoods        = "procurement.loan.return"
	CountSchoolGoods         = "procurement.count.create"
	AdjustSchoolSupply       = "procurement.supply.update"
	RetireSchoolGoods        = "procurement.goods.retire"
)
