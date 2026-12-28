// Package http serves purchasing and inventory in the current school.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

type page struct {
	Cursor string `query:"cursor" maxLength:"36" format:"uuid" doc:"Last ID on the preceding page."`
}
type creation[T any] struct {
	app.OnceKey
	Body T
}
type change[T any] struct {
	app.OnceKey
	app.ReadVersion
	ID   value.ID `path:"id" format:"uuid" maxLength:"36" doc:"School record ID."`
	Body T
}
type rules struct {
	app.OnceKey
	app.StartVersion
	Body domain.PurchaseRules
}

func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "procurement", Title: "Cendekia School Procurement API", Description: "School purchases, equipment and supplies.", WriteConventions: true, Tags: []*huma.Tag{{Name: "procurement", Description: "School purchases and goods."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	h.purchaseContracts(c)
	h.inventoryContracts(c)
	h.repairContracts(c)
}

func (h Handler) purchaseContracts(c app.Contracts) {
	app.Handle[page, app.PrivateBody[domain.PurchaseRegister]](c, "unit", application.ListPurchases, huma.Operation{
		OperationID: "listPurchases", Errors: []int{409}, Method: "GET", Path: "/requests", Summary: "Pengajuan pembelian",
		Description: "Purchase evidence and approvals for the current school. Ordered by newest identifier first.",
	}, list(h, (*application.Service).Purchases))
	app.Handle[rules, app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.SetPurchaseRules, huma.Operation{
		OperationID: "setPurchaseRules", Method: "PUT", Path: "/rules", Summary: "Simpan aturan pembelian",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Simpan aturan pembelian."}, Errors: []int{404, 409, 412, 428},
	}, h.rules)
	app.Handle[creation[domain.PurchaseRequest], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RequestPurchase, huma.Operation{
		OperationID: "requestPurchase", Method: "POST", Path: "/requests", Summary: "Ajukan pembelian",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ajukan pembelian."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.PurchaseRequest](h, application.RequestPurchase))
	app.Handle[change[domain.PurchaseDecision], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.DecidePurchase, huma.Operation{
		OperationID: "decidePurchase", Method: "POST", Path: "/requests/{id}/decide", Summary: "Putuskan pengajuan",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Putuskan pengajuan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseDecision](h, application.DecidePurchase))
	app.Handle[change[domain.FoundationDecision], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RecordFoundationDecision, huma.Operation{
		OperationID: "recordFoundationDecision", Method: "POST", Path: "/requests/{id}/foundation", Summary: "Catat keputusan yayasan",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat keputusan yayasan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.FoundationDecision](h, application.RecordFoundationDecision))
	app.Handle[change[domain.PurchaseOrder], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.OrderPurchase, huma.Operation{
		OperationID: "orderPurchase", Method: "POST", Path: "/requests/{id}/order", Summary: "Catat pesanan",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat pesanan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseOrder](h, application.OrderPurchase))
	app.Handle[change[domain.PurchaseDelivery], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.ReceivePurchase, huma.Operation{
		OperationID: "receivePurchase", Method: "POST", Path: "/requests/{id}/receive", Summary: "Terima barang",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Terima barang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseDelivery](h, application.ReceivePurchase))
	app.Handle[change[domain.PurchaseInvoice], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.InvoicePurchase, huma.Operation{
		OperationID: "invoicePurchase", Method: "POST", Path: "/requests/{id}/invoice", Summary: "Catat tagihan",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat tagihan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseInvoice](h, application.InvoicePurchase))
	app.Handle[change[domain.PurchasePayment], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RecordPurchasePayment, huma.Operation{
		OperationID: "recordPurchasePayment", Method: "POST", Path: "/requests/{id}/pay", Summary: "Catat pembayaran",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat pembayaran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchasePayment](h, application.RecordPurchasePayment))
	app.Handle[change[domain.PurchaseCorrection], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.CorrectPurchasePayment, huma.Operation{
		OperationID: "correctPurchasePayment", Method: "POST", Path: "/requests/{id}/correct", Summary: "Ajukan koreksi pembayaran",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ajukan koreksi pembayaran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseCorrection](h, application.CorrectPurchasePayment))
	app.Handle[change[domain.PurchaseDecision], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.ReviewPurchaseCorrection, huma.Operation{
		OperationID: "reviewPurchaseCorrection", Method: "POST", Path: "/requests/{id}/review", Summary: "Putuskan koreksi pembayaran",
		Description:   "Purchase evidence and approvals for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Putuskan koreksi pembayaran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseDecision](h, application.ReviewPurchaseCorrection))
}

func (h Handler) inventoryContracts(c app.Contracts) {
	app.Handle[page, app.PrivateBody[domain.GoodsRegister]](c, "unit", application.ListSchoolGoods, huma.Operation{
		OperationID: "listSchoolGoods", Errors: []int{409}, Method: "GET", Path: "/goods", Summary: "Inventaris sekolah",
		Description: "Equipment custody and supply counts for the current school. Ordered by newest identifier first.",
	}, list(h, (*application.Service).Inventory))
	app.Handle[creation[domain.GoodsRegistration], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RegisterSchoolGoods, huma.Operation{
		OperationID: "registerSchoolGoods", Method: "POST", Path: "/goods", Summary: "Catat barang",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat barang."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.GoodsRegistration](h, application.RegisterSchoolGoods))
	app.Handle[change[domain.GoodsLocation], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.MoveSchoolGoods, huma.Operation{
		OperationID: "moveSchoolGoods", Method: "POST", Path: "/goods/{id}/move", Summary: "Pindahkan barang",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Pindahkan barang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsLocation](h, application.MoveSchoolGoods))
	app.Handle[change[domain.GoodsLoan], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.LendSchoolGoods, huma.Operation{
		OperationID: "lendSchoolGoods", Method: "POST", Path: "/goods/{id}/lend", Summary: "Pinjamkan barang",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Pinjamkan barang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsLoan](h, application.LendSchoolGoods))
	app.Handle[change[domain.GoodsReturn], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.ReturnSchoolGoods, huma.Operation{
		OperationID: "returnSchoolGoods", Method: "POST", Path: "/goods/{id}/return", Summary: "Terima pengembalian",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Terima pengembalian."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsReturn](h, application.ReturnSchoolGoods))
	app.Handle[change[domain.GoodsCount], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.CountSchoolGoods, huma.Operation{
		OperationID: "countSchoolGoods", Method: "POST", Path: "/goods/{id}/count", Summary: "Catat hasil pemeriksaan",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat hasil pemeriksaan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsCount](h, application.CountSchoolGoods))
	app.Handle[change[domain.GoodsAdjustment], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.AdjustSchoolSupply, huma.Operation{
		OperationID: "adjustSchoolSupply", Method: "POST", Path: "/goods/{id}/adjust", Summary: "Catat perubahan stok",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat perubahan stok."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsAdjustment](h, application.AdjustSchoolSupply))
	app.Handle[change[domain.GoodsRetirement], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RetireSchoolGoods, huma.Operation{
		OperationID: "retireSchoolGoods", Method: "POST", Path: "/goods/{id}/retire", Summary: "Catat penghapusan",
		Description:   "Equipment custody and supply counts for the current school. Records a revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat penghapusan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GoodsRetirement](h, application.RetireSchoolGoods))
}
