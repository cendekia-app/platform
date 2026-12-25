// Package http binds evaluations and grants to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
)

// Handler has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type YearPath struct {
	Year int32 `path:"year" minimum:"2000" maximum:"9998" doc:"Calendar year."`
}
type GrantPath struct {
	ID value.ID `path:"grantId" format:"uuid" maxLength:"36" doc:"Grant ID."`
}

type (
	saveItemInput struct {
		YearPath
		Number int32 `path:"number" minimum:"1" maximum:"50" doc:"Number of the item in the decree."`
		app.ReadVersion
		Body EvaluationItemForm
	}
	moveEvaluationInput struct {
		YearPath
		app.ReadVersion
	}
	addImprovementInput struct {
		YearPath
		app.OnceKey
		Body ImprovementForm
	}
	saveImprovementInput struct {
		ID value.ID `path:"improvementId" format:"uuid" maxLength:"36" doc:"Improvement ID."`
		app.ReadVersion
		Body ImprovementForm
	}
	addGrantInput struct {
		app.OnceKey
		Body GrantForm
	}
	saveGrantInput struct {
		GrantPath
		app.ReadVersion
		Body GrantAmounts
	}
	planGrantInput struct {
		GrantPath
		app.ReadVersion
		Body GrantItemsForm
	}
	approveGrantInput struct {
		GrantPath
		app.ReadVersion
		Body GrantApproval
	}
	reopenGrantInput struct {
		GrantPath
		app.ReadVersion
	}
	reportGrantInput struct {
		GrantPath
		app.ReadVersion
		Body GrantReportForm
	}
	addRecordInput struct {
		GrantPath
		app.OnceKey
		Body GrantRecordForm
	}
	reverseRecordInput struct {
		GrantPath
		Record value.ID `path:"recordId" format:"uuid" maxLength:"36" doc:"Record ID."`
		app.OnceKey
		Body GrantReason
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "quality", Title: "Cendekia Quality API", Description: "How a school judges itself, and the plan and cash book of its operational grant.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "quality", Description: "Self-evaluation and grants."}}, Contracts: h.contracts}
}

const (
	off     = "Problems: quality-off, quality-unavailable"
	creates = off + ", idempotency-key-reused"
	changes = off + ", version-conflict"

	readEvaluation   = "quality.evaluation.read"
	updateEvaluation = "quality.evaluation.update"
	finishEvaluation = "quality.evaluation.finish"
	readGrant        = "quality.grant.read"
	updateGrant      = "quality.grant.update"
	approveGrant     = "quality.grant.approve"
	recordGrant      = "quality.grant.record"

	oneYear  = "/evaluations/{year}"
	oneGrant = "/grants/{grantId}"
)

var (
	conflict  = []int{409}
	conflicts = []int{409, 412, 428}
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.evaluationContracts(c)
	h.planContracts(c)
	h.recordContracts(c)
}

func (h Handler) evaluationContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[EvaluationYearList]](c, "unit", readEvaluation, huma.Operation{
		OperationID: "listEvaluations", Method: "GET", Path: "/evaluations", Summary: "List the years the school judged itself", Description: off + ".",
	}, h.evaluations)
	app.Handle[YearPath, app.PrivateBody[Evaluation]](c, "unit", readEvaluation, huma.Operation{
		OperationID: "getEvaluation", Method: "GET", Path: oneYear, Summary: "Read the evaluation of a year", Description: "A year nobody judged has every item without a level. " + off + ".",
	}, h.evaluation)
	app.Handle[saveItemInput, app.PrivateBody[EvaluationItem]](c, "unit", updateEvaluation, huma.Operation{
		OperationID: "saveEvaluationItem", Method: "PUT", Path: oneYear + "/items/{number}", Summary: "Judge one item", RequestBody: form("The level and what shows it."), Errors: conflicts,
		Description: changes + ", evaluation-finished.",
	}, h.judge)
	app.Handle[addImprovementInput, app.CreatedBody[Improvement]](c, "unit", updateEvaluation, huma.Operation{
		OperationID: "createImprovement", Method: "POST", Path: oneYear + "/improvements", Summary: "Add an improvement", DefaultStatus: 201, RequestBody: form("What will be done, by whom and until when."), Errors: conflict,
		Description: creates + ".",
	}, h.addImprovement)
	app.Handle[saveImprovementInput, app.PrivateBody[Improvement]](c, "unit", updateEvaluation, huma.Operation{
		OperationID: "updateImprovement", Method: "PUT", Path: "/improvements/{improvementId}", Summary: "Change an improvement or mark it done", RequestBody: form("The whole improvement."), Errors: conflicts,
		Description: changes + ".",
	}, h.saveImprovement)
	app.Handle[moveEvaluationInput, app.PrivateBody[Evaluation]](c, "unit", finishEvaluation, huma.Operation{
		OperationID: "finishEvaluation", Method: "POST", Path: oneYear + "/finish", Summary: "Finish the evaluation of a year", DefaultStatus: 200, Errors: conflicts,
		Description: "Levels and evidence stay as they are, improvements go on. " + changes + ", evaluation-finished, evaluation-incomplete.",
	}, h.finish)
	app.Handle[moveEvaluationInput, app.PrivateBody[Evaluation]](c, "unit", finishEvaluation, huma.Operation{
		OperationID: "reopenEvaluation", Method: "POST", Path: oneYear + "/reopen", Summary: "Open a finished evaluation again", DefaultStatus: 200, Errors: conflicts,
		Description: changes + ", evaluation-open.",
	}, h.reopen)
}

func (h Handler) planContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[GrantList]](c, "unit", readGrant, huma.Operation{
		OperationID: "listGrants", Method: "GET", Path: "/grants", Summary: "List the grants of the school", Description: off + ".",
	}, h.grants)
	app.Handle[GrantPath, app.PrivateBody[Grant]](c, "unit", readGrant, huma.Operation{
		OperationID: "getGrant", Method: "GET", Path: oneGrant, Summary: "Read a plan with its limits and cash book", Description: off + ".",
	}, h.grant)
	app.Handle[addGrantInput, app.CreatedBody[Grant]](c, "unit", updateGrant, huma.Operation{
		OperationID: "createGrant", Method: "POST", Path: "/grants", Summary: "Add the grant of a year", DefaultStatus: 201, RequestBody: form("The programme and its money."), Errors: conflict,
		Description: creates + ", grant-exists.",
	}, h.addGrant)
	app.Handle[saveGrantInput, app.PrivateBody[Grant]](c, "unit", updateGrant, huma.Operation{
		OperationID: "updateGrant", Method: "PUT", Path: oneGrant, Summary: "Change the money of a draft", RequestBody: form("The amounts."), Errors: conflicts,
		Description: changes + ", grant-approved, grant-short.",
	}, h.saveGrant)
	app.Handle[planGrantInput, app.PrivateBody[Grant]](c, "unit", updateGrant, huma.Operation{
		OperationID: "saveGrantItems", Method: "PUT", Path: oneGrant + "/items", Summary: "Replace the items of a draft", RequestBody: form("Every item in order."), Errors: conflicts,
		Description: "An item with a record stays and keeps enough for what was spent. " + changes + ", grant-approved, item-spent.",
	}, h.planGrant)
	app.Handle[approveGrantInput, app.PrivateBody[Grant]](c, "unit", approveGrant, huma.Operation{
		OperationID: "approveGrant", Method: "POST", Path: oneGrant + "/approve", Summary: "Approve a plan", DefaultStatus: 200, RequestBody: form("When the committee agreed, and why a limit is broken."), Errors: conflicts,
		Description: changes + ", grant-approved, grant-over-money, grant-breaks-limit.",
	}, h.approveGrant)
	app.Handle[reopenGrantInput, app.PrivateBody[Grant]](c, "unit", approveGrant, huma.Operation{
		OperationID: "reopenGrant", Method: "POST", Path: oneGrant + "/reopen", Summary: "Open an approved plan to revise it", DefaultStatus: 200, Errors: conflicts,
		Description: "Spending waits until the plan is approved again. " + changes + ", grant-draft.",
	}, h.reopenGrant)
}

func (h Handler) recordContracts(c app.Contracts) {
	app.Handle[reportGrantInput, app.PrivateBody[Grant]](c, "unit", recordGrant, huma.Operation{
		OperationID: "recordGrantReport", Method: "POST", Path: oneGrant + "/reports", Summary: "Note when a report was sent", DefaultStatus: 200, RequestBody: form("The report and its day."), Errors: conflicts,
		Description: changes + ".",
	}, h.reportSent)
	app.Handle[addRecordInput, app.CreatedBody[Grant]](c, "unit", recordGrant, huma.Operation{
		OperationID: "createGrantRecord", Method: "POST", Path: oneGrant + "/records", Summary: "Record money that came in or was spent", DefaultStatus: 201, RequestBody: form("One line of the cash book."), Errors: conflict,
		Description: creates + ", grant-draft, grant-short, item-over-plan.",
	}, h.addRecord)
	app.Handle[reverseRecordInput, app.CreatedBody[Grant]](c, "unit", recordGrant, huma.Operation{
		OperationID: "reverseGrantRecord", Method: "POST", Path: oneGrant + "/records/{recordId}/reverse", Summary: "Cancel a record with its mirror", DefaultStatus: 201, RequestBody: form("Why it is cancelled."), Errors: conflict,
		Description: creates + ", record-reversed, grant-short.",
	}, h.reverseRecord)
}
