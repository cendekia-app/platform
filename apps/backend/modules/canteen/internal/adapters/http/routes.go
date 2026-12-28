// Package http binds pocket money and the stalls to requests of staff and guardians.
package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
)

// Handler has no services until the module has a database.
type Handler struct {
	service *application.Service
	family  *application.Family
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family) Handler {
	return Handler{service: s, family: f}
}

type (
	StudentPath struct {
		ID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Student ID."`
	}
	StallPath struct {
		ID value.ID `path:"stallId" format:"uuid" maxLength:"36" doc:"Stall ID."`
	}
	rulesInput struct {
		app.StartVersion
		Body PocketRulesForm
	}
	batchInput struct {
		app.OnceKey
		Body PocketBatchForm
	}
	transferInput struct {
		app.OnceKey
		Body PocketTransferForm
	}
	limitInput struct {
		StudentPath
		Body PocketLimitForm
	}
	askInput struct {
		ID   value.ID `path:"movementId" format:"uuid" maxLength:"36" doc:"Movement ID."`
		Body PocketCorrectionForm
	}
	decideInput struct {
		ID   value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Correction ID."`
		Body PocketCorrectionDecision
	}
	monthInput struct {
		Month string `path:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" minLength:"7" maxLength:"7" example:"2026-12" doc:"Year and month."`
	}
	createStallInput struct{ Body StallForm }
	updateStallInput struct {
		StallPath
		app.ReadVersion
		Body StallChange
	}
	menuInput struct {
		StallPath
		app.ReadVersion
		Body StallMenuForm
	}
	paymentInput struct {
		StallPath
		app.OnceKey
		Body StallPaymentForm
	}
	cardInput struct {
		StallPath
		Body StallBuyerCard
	}
	saleInput struct {
		StallPath
		app.OnceKey
		Body StallSaleForm
	}
	refundInput struct {
		ID value.ID `path:"saleId" format:"uuid" maxLength:"36" doc:"Purchase ID."`
	}
	childLimitInput struct{ Body PocketLimitForm }
)

func (in monthInput) first() value.Date {
	t, _ := time.Parse("2006-01", in.Month)
	return value.DateFromUTC(t)
}

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "canteen", Title: "Cendekia Canteen API", Description: "Pocket money that the school keeps, and the stalls where pupils use it.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "canteen", Description: "Pocket money and stalls."}}, Contracts: h.contracts}
}

const (
	always = " Problems: canteen-off, canteen-unavailable"
	kept   = always + ", keeper-only"
	moves  = kept + ", canteen-no-staff-record, idempotency-key-reused, bank-treasurer-only, balance-short, cash-short"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.ruleContracts(c)
	h.pocketContracts(c)
	h.correctionContracts(c)
	h.stallContracts(c)
	h.saleContracts(c)
	h.familyContracts(c)
}

func (h Handler) ruleContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PocketRules]](c, "unit", application.ReadRules, huma.Operation{
		OperationID: "getPocketRules", Method: "GET", Path: "/rules", Summary: "Read the rules for pocket money", Description: "The limit of the school and who keeps the money." + always + ".",
	}, h.rules)
	app.Handle[rulesInput, noContent](c, "unit", application.SetRules, huma.Operation{
		OperationID: "setPocketRules", Method: "PUT", Path: "/rules", Summary: "Save the rules for pocket money", DefaultStatus: 204, RequestBody: body("All rules."),
		Description: "Somebody who still holds money cannot be left out." + always + ", keeper-holds-money, version-conflict.", Errors: []int{409, 412, 428},
	}, h.setRules)
	app.Handle[monthInput, app.PrivateBody[PocketMonth]](c, "unit", application.ReadReport, huma.Operation{
		OperationID: "getPocketMonth", Method: "GET", Path: "/months/{month}", Summary: "Read what happened to pocket money in a month", Description: "Names no pupil." + always + ".",
	}, h.month)
}

func (h Handler) pocketContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PocketMoney]](c, "unit", application.ReadPocket, huma.Operation{
		OperationID: "listPocketMoney", Method: "GET", Path: "/pupils", Summary: "List the pocket money of the pupils", Description: "Everybody with a class, and who left with money. The read is audited." + kept + ".",
	}, h.pocket)
	app.Handle[StudentPath, app.PrivateBody[PupilPocketMoney]](c, "unit", application.ReadPocket, huma.Operation{
		OperationID: "getPupilPocketMoney", Method: "GET", Path: "/pupils/{studentId}", Summary: "Read one pupil's pocket money", Description: "The read is audited." + kept + ".",
	}, h.pupil)
	app.Handle[limitInput, noContent](c, "unit", application.SetLimit, huma.Operation{
		OperationID: "setPupilLimit", Method: "PUT", Path: "/pupils/{studentId}/limit", Summary: "Set a pupil's limit on the guardian's word", DefaultStatus: 204, RequestBody: body("The limit, or none."),
		Description: "The guardian reads that the school set it." + kept + ", canteen-no-staff-record.", Errors: []int{409},
	}, h.setLimit)
	app.Handle[batchInput, app.CreatedBody[PocketRecorded]](c, "unit", application.MovePocket, huma.Operation{
		OperationID: "recordPocketMoney", Method: "POST", Path: "/movements", Summary: "Record money for or from pupils", DefaultStatus: 201, RequestBody: body("What for, and how much for each pupil."),
		Description: "All of them are recorded or none. A refusal names the entry." + moves + ", limit-reached, balance-too-high, pocket-total-too-high.", Errors: []int{409},
	}, h.give)
	app.Handle[transferInput, app.CreatedBody[PocketRecorded]](c, "unit", application.MovePocket, huma.Operation{
		OperationID: "moveKeeperCash", Method: "POST", Path: "/transfers", Summary: "Take cash over, or move it from or to the bank", DefaultStatus: 201, RequestBody: body("From where and how much."),
		Description: "Cash always ends up with the caller or in the bank." + moves + ".", Errors: []int{409},
	}, h.transfer)
}

func (h Handler) correctionContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PocketCorrections]](c, "unit", application.ReadCorrections, huma.Operation{
		OperationID: "listPocketCorrections", Method: "GET", Path: "/corrections", Summary: "List the requests to correct a record", Description: "All of them for who decides, a keeper's own. The read is audited." + kept + ".",
	}, h.corrections)
	app.Handle[askInput, noContent](c, "unit", application.AskCorrection, huma.Operation{
		OperationID: "askPocketCorrection", Method: "POST", Path: "/movements/{movementId}/corrections", Summary: "Ask to correct a record", DefaultStatus: 204, RequestBody: body("What is wrong."),
		Description: "Somebody else decides. A purchase is returned at the stall instead." + kept + ", canteen-no-staff-record, correction-open, correction-not-possible.", Errors: []int{409},
	}, h.ask)
	app.Handle[decideInput, noContent](c, "unit", application.DecideCorrections, huma.Operation{
		OperationID: "decidePocketCorrection", Method: "POST", Path: "/corrections/{correctionId}/decision", Summary: "Decide about a correction", DefaultStatus: 204, RequestBody: body("The decision."),
		Description: "Approving reverses the record." + always + ", canteen-no-staff-record, correction-own, correction-decided, balance-short, cash-short.", Errors: []int{409},
	}, h.decide)
}

func (h Handler) stallContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CanteenStalls]](c, "unit", application.ReadStalls, huma.Operation{
		OperationID: "listStalls", Method: "GET", Path: "/stalls", Summary: "List the stalls with their menu", Description: "Archived ones are left out." + always + ".",
	}, h.stalls)
	app.Handle[struct{}, app.PrivateBody[CanteenStaff]](c, "unit", application.ManageStalls, huma.Operation{
		OperationID: "listCanteenStaff", Method: "GET", Path: "/staff", Summary: "List who can keep pocket money or sell", Description: "Only their names." + always + ".",
	}, h.colleagues)
	app.Handle[createStallInput, app.PrivateBody[StallSaved]](c, "unit", application.ManageStalls, huma.Operation{
		OperationID: "createStall", Method: "POST", Path: "/stalls", Summary: "Add a stall", DefaultStatus: 201, RequestBody: body("Its name and cashiers."),
		Description: "The name is unique, so a repeated request adds no second one." + always + ", stall-name-taken, stall-outside.", Errors: []int{409},
	}, h.createStall)
	app.Handle[updateStallInput, noContent](c, "unit", application.ManageStalls, huma.Operation{
		OperationID: "updateStall", Method: "PUT", Path: "/stalls/{stallId}", Summary: "Change or archive a stall", DefaultStatus: 204, RequestBody: body("The whole stall without its menu."),
		Description: "Its sales stay on record." + always + ", stall-name-taken, stall-outside, stall-owed-money, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateStall)
	app.Handle[menuInput, noContent](c, "unit", application.SetMenu, huma.Operation{
		OperationID: "setStallMenu", Method: "PUT", Path: "/stalls/{stallId}/menu", Summary: "Save the menu of a stall", DefaultStatus: 204, RequestBody: body("The whole menu. An item that is left out is taken off."),
		Description: "Earlier purchases keep their name and price." + always + ", version-conflict.", Errors: []int{412, 428},
	}, h.setMenu)
	app.Handle[paymentInput, app.CreatedBody[PocketRecorded]](c, "unit", application.PayStalls, huma.Operation{
		OperationID: "payStall", Method: "POST", Path: "/stalls/{stallId}/payments", Summary: "Record that a stall was paid", DefaultStatus: 201, RequestBody: body("How much and from where."),
		Description: "At most what it is owed." + always + ", canteen-no-staff-record, idempotency-key-reused, cash-short.", Errors: []int{409},
	}, h.pay)
}

func (h Handler) saleContracts(c app.Contracts) {
	const sells = always + ", canteen-no-staff-record"
	app.Handle[StallPath, app.PrivateBody[StallBuyers]](c, "unit", application.SellAtStall, huma.Operation{
		OperationID: "listStallBuyers", Method: "GET", Path: "/stalls/{stallId}/buyers", Summary: "List who can buy and for how much", Description: "Never the balance. The read is audited." + sells + ".", Errors: []int{409},
	}, h.buyers)
	app.Handle[cardInput, app.PrivateBody[StallBuyer]](c, "unit", application.SellAtStall, huma.Operation{
		OperationID: "findStallBuyer", Method: "POST", Path: "/stalls/{stallId}/buyers/lookup", Summary: "Find the pupil of a card", RequestBody: body("The code on the card."), Description: "Never the balance." + sells + ", card-unknown, card-blocked.", Errors: []int{409},
	}, h.scan)
	app.Handle[saleInput, app.CreatedBody[StallSale]](c, "unit", application.SellAtStall, huma.Operation{
		OperationID: "recordSale", Method: "POST", Path: "/stalls/{stallId}/sales", Summary: "Record a purchase", DefaultStatus: 201, RequestBody: body("Who buys what."),
		Description: "With soldAt it may pass the limit, never the balance." + sells + ", idempotency-key-reused, menu-changed, balance-short, limit-reached, sale-too-old, stall-outside.", Errors: []int{409},
	}, h.sell)
	app.Handle[StallPath, app.PrivateBody[StallSales]](c, "unit", application.ReadSales, huma.Operation{
		OperationID: "listStallSales", Method: "GET", Path: "/stalls/{stallId}/sales", Summary: "List what a stall sold", Description: "The read is audited." + always + ".",
	}, h.sales)
	app.Handle[refundInput, noContent](c, "unit", application.SellAtStall, huma.Operation{
		OperationID: "refundSale", Method: "POST", Path: "/sales/{saleId}/refund", Summary: "Take a purchase back", DefaultStatus: 204,
		Description: "On the day it was recorded, once." + sells + ", sale-returned, sale-not-today, cash-short.", Errors: []int{409},
	}, h.refund)
}

func (h Handler) familyContracts(c app.Contracts) {
	const child = " Problems: child-not-found, canteen-off"
	app.Handle[struct{}, app.PrivateBody[ChildPocketMoney]](c, app.ChildScope, application.ReadPocket, huma.Operation{
		OperationID: "getChildPocketMoney", Method: "GET", Path: "/family/pocket", Summary: "Read the pocket money of one's own child", Description: "For guardians. The read is audited." + child + ".",
	}, h.childPocket)
	app.Handle[childLimitInput, noContent](c, app.ChildScope, application.SetLimit, huma.Operation{
		OperationID: "setChildLimit", Method: "PUT", Path: "/family/limit", Summary: "Set the limit of one's own child", DefaultStatus: 204, RequestBody: body("The limit, or none."),
		Description: "The lower of this and the school's limit counts." + child + ".",
	}, h.setChildLimit)
}
