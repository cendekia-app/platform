// Package http binds the cooperative and its shop to requests of staff and guardians.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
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
	MemberPath struct {
		ID value.ID `path:"memberId" format:"uuid" maxLength:"36" doc:"Member ID."`
	}
	YearPath struct {
		Year int32 `path:"year" minimum:"2020" maximum:"2200" example:"2026" doc:"Year."`
	}
	rulesInput struct {
		app.StartVersion
		Body CoopRulesForm
	}
	joinInput    struct{ Body CoopMemberForm }
	leavingInput struct {
		MemberPath
		app.OnceKey
		Body CoopLeavingForm
	}
	savingsInput struct {
		app.OnceKey
		Body CoopSavingsForm
	}
	moneyInput struct {
		app.OnceKey
		Body CoopMoneyForm
	}
	askInput struct {
		ID   value.ID `path:"movementId" format:"uuid" maxLength:"36" doc:"Movement ID."`
		Body CoopCorrectionForm
	}
	decideInput struct {
		ID   value.ID `path:"correctionId" format:"uuid" maxLength:"36" doc:"Correction ID."`
		Body CoopCorrectionDecision
	}
	createProductInput struct{ Body CoopProductForm }
	updateProductInput struct {
		ID value.ID `path:"productId" format:"uuid" maxLength:"36" doc:"Product ID."`
		app.ReadVersion
		Body CoopProductChange
	}
	goodsInput struct {
		app.OnceKey
		Body CoopGoodsForm
	}
	countInput struct {
		app.OnceKey
		Body CoopCountForm
	}
	saleInput struct {
		app.OnceKey
		Body CoopSaleForm
	}
	returnInput struct {
		ID value.ID `path:"saleId" format:"uuid" maxLength:"36" doc:"Sale ID."`
		app.OnceKey
		Body CoopReturnForm
	}
	orderInput struct {
		ID   value.ID `path:"orderId" format:"uuid" maxLength:"36" doc:"Order ID."`
		Body CoopOrderChange
	}
	prepareInput struct {
		YearPath
		Body CoopProfitForm
	}
	approveInput struct {
		YearPath
		Body CoopProfitApproval
	}
	placeInput struct {
		app.OnceKey
		Body ChildOrderForm
	}
	cancelInput struct {
		ID value.ID `path:"orderId" format:"uuid" maxLength:"36" doc:"Order ID."`
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "coop", Title: "Cendekia Cooperative API", Description: "Members of a school's cooperative with their savings, its shop and its profit.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "coop", Description: "Cooperative and shop."}}, Contracts: h.contracts}
}

const (
	always = " Problems: coop-off, coop-unavailable"
	books  = always + ", coop-task-only"
	writes = books + ", officer-only, coop-no-staff-record"
	moves  = writes + ", idempotency-key-reused, cash-short"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.memberContracts(c)
	h.moneyContracts(c)
	h.stockContracts(c)
	h.saleContracts(c)
	h.profitContracts(c)
	h.familyContracts(c)
}

func (h Handler) memberContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CoopRules]](c, "unit", application.ReadRules, huma.Operation{
		OperationID: "getCoopRules", Method: "GET", Path: "/rules", Summary: "Read the rules of the cooperative", Description: "The usual savings, and who runs it and who watches over them." + always + ".",
	}, h.rules)
	app.Handle[rulesInput, noContent](c, "unit", application.SetRules, huma.Operation{
		OperationID: "setCoopRules", Method: "PUT", Path: "/rules", Summary: "Save the rules of the cooperative", DefaultStatus: 204, RequestBody: body("All rules."),
		Description: "An officer who still holds cash cannot be left out." + always + ", officer-holds-money, version-conflict.", Errors: []int{409, 412, 428},
	}, h.setRules)
	app.Handle[struct{}, app.PrivateBody[CoopStaffList]](c, "unit", application.SetRules, huma.Operation{
		OperationID: "listCoopStaff", Method: "GET", Path: "/staff", Summary: "List who can get a task in the cooperative", Description: "Names only." + always + ".",
	}, h.colleagues)
	app.Handle[struct{}, app.PrivateBody[CoopMine]](c, "unit", application.ReadMine, huma.Operation{
		OperationID: "getMyCoop", Method: "GET", Path: "/me", Summary: "Read one's own membership", Description: "Also says which task the caller has." + always + ".",
	}, h.mine)
	app.Handle[struct{}, app.PrivateBody[CoopMembers]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "listCoopMembers", Method: "GET", Path: "/members", Summary: "List the members with their savings", Description: "The read is audited." + books + ".",
	}, h.members)
	app.Handle[MemberPath, app.PrivateBody[CoopMemberAccount]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "getCoopMember", Method: "GET", Path: "/members/{memberId}", Summary: "Read one member", Description: "Also one who left. The read is audited." + books + ".",
	}, h.member)
	app.Handle[struct{}, app.PrivateBody[CoopPeople]](c, "unit", application.SellGoods, huma.Operation{
		OperationID: "listCoopPeople", Method: "GET", Path: "/people", Summary: "List who can join or buy", Description: "The read is audited." + writes + ".",
	}, h.people)
	app.Handle[joinInput, app.PrivateBody[CoopJoined]](c, "unit", application.ManageMembers, huma.Operation{
		OperationID: "addCoopMember", Method: "POST", Path: "/members", Summary: "Make somebody a member", RequestBody: body("Who joins."),
		Description: "Gives the next number. A pupil needs the agreement of the guardian." + writes + ", already-member.", Errors: []int{409},
	}, h.join)
	app.Handle[leavingInput, app.CreatedBody[CoopRecorded]](c, "unit", application.ManageMembers, huma.Operation{
		OperationID: "endCoopMembership", Method: "POST", Path: "/members/{memberId}/leaving", Summary: "Pay a member back and end the membership", DefaultStatus: 201, RequestBody: body("From where the money comes."),
		Description: "All savings are paid back at once." + moves + ".", Errors: []int{409},
	}, h.leave)
}

func (h Handler) moneyContracts(c app.Contracts) {
	app.Handle[savingsInput, app.CreatedBody[CoopRecorded]](c, "unit", application.MoveMoney, huma.Operation{
		OperationID: "recordCoopSavings", Method: "POST", Path: "/savings", Summary: "Record savings of members", DefaultStatus: 201, RequestBody: body("Which saving, and how much for each member."),
		Description: "All of them are recorded or none. A refusal names the entry." + moves + ", savings-short.", Errors: []int{409},
	}, h.save)
	app.Handle[struct{}, app.PrivateBody[CoopCash]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "getCoopCash", Method: "GET", Path: "/cash", Summary: "Read where the money of the cooperative is", Description: "Cash by officer, the bank account, the shelf and the funds." + books + ".",
	}, h.till)
	app.Handle[moneyInput, app.CreatedBody[CoopRecorded]](c, "unit", application.MoveMoney, huma.Operation{
		OperationID: "recordCoopMoney", Method: "POST", Path: "/money", Summary: "Record an expense, income or a move of money", DefaultStatus: 201, RequestBody: body("What happened."),
		Description: "Cash that is taken over ends up with the caller." + moves + ".", Errors: []int{409},
	}, h.pay)
	app.Handle[struct{}, app.PrivateBody[CoopCorrections]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "listCoopCorrections", Method: "GET", Path: "/corrections", Summary: "List the requests to correct a record", Description: "The read is audited." + books + ".",
	}, h.corrections)
	app.Handle[askInput, noContent](c, "unit", application.AskCorrection, huma.Operation{
		OperationID: "askCoopCorrection", Method: "POST", Path: "/movements/{movementId}/corrections", Summary: "Ask to correct a record", DefaultStatus: 204, RequestBody: body("What is wrong."),
		Description: "A supervisor or the principal decides. A sale is returned instead, and a shelf is counted again." + writes + ", correction-open, correction-not-possible.", Errors: []int{409},
	}, h.ask)
	app.Handle[decideInput, noContent](c, "unit", application.DecideCorrections, huma.Operation{
		OperationID: "decideCoopCorrection", Method: "POST", Path: "/corrections/{correctionId}/decision", Summary: "Decide about a correction", DefaultStatus: 204, RequestBody: body("The decision."),
		Description: "Approving reverses the record." + books + ", coop-no-staff-record, own-request, correction-decided, correction-not-possible, savings-short, cash-short.", Errors: []int{409},
	}, h.decide)
}

func (h Handler) stockContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CoopProducts]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "listCoopProducts", Method: "GET", Path: "/products", Summary: "List the products with what is on the shelf", Description: "Archived ones are left out." + books + ".",
	}, h.products)
	app.Handle[createProductInput, app.PrivateBody[CoopProductSaved]](c, "unit", application.ManageStock, huma.Operation{
		OperationID: "createCoopProduct", Method: "POST", Path: "/products", Summary: "Add a product", RequestBody: body("The product with its sizes and prices."),
		Description: "Uniforms and textbooks need a flag of their own." + writes + ", product-name-taken, school-goods-off.", Errors: []int{409},
	}, h.createProduct)
	app.Handle[updateProductInput, noContent](c, "unit", application.ManageStock, huma.Operation{
		OperationID: "updateCoopProduct", Method: "PUT", Path: "/products/{productId}", Summary: "Change a product", DefaultStatus: 204, RequestBody: body("The whole product."),
		Description: "A size with pieces on the shelf cannot be left out." + writes + ", product-name-taken, school-goods-off, stock-left, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateProduct)
	app.Handle[goodsInput, app.CreatedBody[CoopRecorded]](c, "unit", application.ManageStock, huma.Operation{
		OperationID: "receiveCoopGoods", Method: "POST", Path: "/goods", Summary: "Record goods that came in", DefaultStatus: 201, RequestBody: body("How many of each size, and what they cost."),
		Description: "Gifts are recorded by counting the shelf." + moves + ".", Errors: []int{409},
	}, h.receive)
	app.Handle[countInput, app.CreatedBody[CoopRecorded]](c, "unit", application.ManageStock, huma.Operation{
		OperationID: "countCoopGoods", Method: "POST", Path: "/counts", Summary: "Record how much lies on the shelf", DefaultStatus: 201, RequestBody: body("What was counted, and why."),
		Description: "The difference is booked at cost. Nothing is recorded when there is none." + writes + ", idempotency-key-reused.", Errors: []int{409},
	}, h.count)
}

func (h Handler) saleContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CoopSales]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "listCoopSales", Method: "GET", Path: "/sales", Summary: "List sales and returns", Description: "The read is audited." + books + ".",
	}, h.sales)
	app.Handle[saleInput, app.CreatedBody[CoopRecorded]](c, "unit", application.SellGoods, huma.Operation{
		OperationID: "recordCoopSale", Method: "POST", Path: "/sales", Summary: "Record a sale", DefaultStatus: 201, RequestBody: body("What was sold, and to whom."),
		Description: "With an order the sale ends it." + moves + ", stock-short, price-changed, school-goods-off, order-changed.", Errors: []int{409},
	}, h.sell)
	app.Handle[returnInput, app.CreatedBody[CoopRecorded]](c, "unit", application.SellGoods, huma.Operation{
		OperationID: "returnCoopSale", Method: "POST", Path: "/sales/{saleId}/return", Summary: "Take goods back or exchange them", DefaultStatus: 201, RequestBody: body("What comes back, and what goes out for it."),
		Description: "The money of the sale goes back, and the exchange is paid, in one step." + moves + ", already-returned, stock-short, price-changed, school-goods-off.", Errors: []int{409},
	}, h.takeBack)
	app.Handle[struct{}, app.PrivateBody[CoopOrders]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "listCoopOrders", Method: "GET", Path: "/orders", Summary: "List the orders of guardians", Description: "With what is ordered and on the shelf for each size. The read is audited." + books + ".",
	}, h.orders)
	app.Handle[orderInput, noContent](c, "unit", application.ChangeOrders, huma.Operation{
		OperationID: "changeCoopOrder", Method: "POST", Path: "/orders/{orderId}/status", Summary: "Mark an order as ready or cancel it", DefaultStatus: 204, RequestBody: body("The new status."),
		Description: "The guardian reads it at once." + writes + ", order-changed.", Errors: []int{409},
	}, h.changeOrder)
}

func (h Handler) profitContracts(c app.Contracts) {
	app.Handle[YearPath, app.PrivateBody[CoopYear]](c, "unit", application.ReadBook, huma.Operation{
		OperationID: "getCoopYear", Method: "GET", Path: "/years/{year}", Summary: "Read the result of a year", Description: "With what the cooperative has and owes, and the division of the profit. The read is audited." + books + ".",
	}, h.year)
	app.Handle[prepareInput, noContent](c, "unit", application.PrepareProfit, huma.Operation{
		OperationID: "prepareCoopProfit", Method: "PUT", Path: "/years/{year}/profit", Summary: "Prepare the division of last year's profit", DefaultStatus: 204, RequestBody: body("The parts the members' meeting decided."),
		Description: "Replaces what was prepared before." + writes + ", year-open, nothing-to-divide, nobody-to-share, profit-divided.", Errors: []int{409},
	}, h.prepare)
	app.Handle[approveInput, noContent](c, "unit", application.ApproveProfit, huma.Operation{
		OperationID: "approveCoopProfit", Method: "POST", Path: "/years/{year}/profit/approval", Summary: "Approve the division and give the shares out", DefaultStatus: 204, RequestBody: body("The day of the meeting."),
		Description: "Approve the version read. Shares go to the voluntary savings. This cannot be undone." + books + ", coop-no-staff-record, own-request, year-open, nothing-to-divide, nobody-to-share, profit-divided, profit-changed.", Errors: []int{409},
	}, h.approve)
}

func (h Handler) familyContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ChildCoop]](c, "child", application.ReadShop, huma.Operation{
		OperationID: "getChildCoop", Method: "GET", Path: "/family", Summary: "Read what the cooperative has for a child", Description: "Savings, purchases, orders and what can be ordered. The read is audited." + always + ".",
	}, h.childCoop)
	app.Handle[placeInput, app.CreatedBody[ChildOrderPlaced]](c, "child", application.OrderForChild, huma.Operation{
		OperationID: "orderForChild", Method: "POST", Path: "/family/orders", Summary: "Order something for a child", RequestBody: body("How many of each size."),
		Description: "The prices of now are kept. It is paid when it is collected." + always + ", idempotency-key-reused, too-many-orders.", Errors: []int{409},
	}, h.place)
	app.Handle[cancelInput, noContent](c, "child", application.OrderForChild, huma.Operation{
		OperationID: "cancelChildOrder", Method: "DELETE", Path: "/family/orders/{orderId}", Summary: "Cancel an order", DefaultStatus: 204,
		Description: "Until the shop marked it as ready." + always + ", order-changed.", Errors: []int{409},
	}, h.cancel)
}
