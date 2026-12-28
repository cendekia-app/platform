// Package http binds learning plans to requests of staff and guardians.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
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
	PlanPath struct {
		ID value.ID `path:"planId" format:"uuid" maxLength:"36" doc:"Plan ID."`
	}

	teachersInput struct{ Body SupportTeachersForm }
	draftInput    struct {
		StudentPath
		app.StartVersion
		Body PlanDraftForm
	}
	shareInput struct {
		PlanPath
		app.ReadVersion
	}
	answerInput struct {
		PlanPath
		Body PlanAnswerForm
	}
	endInput struct {
		PlanPath
		Body PlanReasonForm
	}
	progressInput struct {
		PlanPath
		app.OnceKey
		Body GoalProgressForm
	}
	voidInput struct {
		ID   value.ID `path:"progressId" format:"uuid" maxLength:"36" doc:"Progress note ID."`
		Body PlanReasonForm
	}
	childAnswerInput struct {
		PlanPath
		Body ChildPlanAnswer
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "inclusive", Title: "Cendekia Inclusive Education API", Description: "Individual learning plans and accommodations.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "inclusive", Description: "Help for a pupil that every teacher knows about."}}, Contracts: h.contracts}
}

const (
	always = " Problems: inclusive-off, inclusive-unavailable"
	plan   = always + ", support-teachers-only"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.teacherContracts(c)
	h.planContracts(c)
	h.stepContracts(c)
	h.progressContracts(c)
	h.familyContracts(c)
}

func (h Handler) teacherContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[SupportTeachers]](c, "unit", application.ReadTeachers, huma.Operation{
		OperationID: "listSupportTeachers", Method: "GET", Path: "/support-teachers", Summary: "Read who writes learning plans", Description: "Shows no plan." + always + ".",
	}, h.teachers)
	app.Handle[teachersInput, noContent](c, "unit", application.NameTeachers, huma.Operation{
		OperationID: "setSupportTeachers", Method: "PUT", Path: "/support-teachers", Summary: "Name who writes learning plans", DefaultStatus: 204, RequestBody: body("Every special support teacher from now on."),
		Description: "Somebody who is left out can open no plan any more." + always + ".",
	}, h.setTeachers)
	app.Handle[struct{}, app.PrivateBody[AccommodationList]](c, "unit", application.ReadAccommodations, huma.Operation{
		OperationID: "listAccommodations", Method: "GET", Path: "/accommodations", Summary: "Read what to do for the pupils one teaches",
		Description: "The whole unit for the principal. Shows nothing of the assessment. The read is audited." + always + ".",
	}, h.accommodations)
}

func (h Handler) planContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PlanPupils]](c, "unit", application.ReadPlan, huma.Operation{
		OperationID: "listPlanPupils", Method: "GET", Path: "/pupils", Summary: "List the pupils with where their plans stand", Description: "The read is audited." + plan + ".",
	}, h.pupils)
	app.Handle[StudentPath, app.PrivateBody[StudentPlans]](c, "unit", application.ReadPlan, huma.Operation{
		OperationID: "getStudentPlans", Method: "GET", Path: "/students/{studentId}/plans", Summary: "Read the learning plans of a pupil", Description: "The read is audited." + plan + ".",
	}, h.plans)
	app.Handle[draftInput, noContent](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "savePlanDraft", Method: "PUT", Path: "/students/{studentId}/draft", Summary: "Write or change the draft of a learning plan", DefaultStatus: 204, RequestBody: body("The whole draft."),
		Description: "Version 0 begins one. An edit identifies the planId and If-Match version read. A shared plan does not change." + plan + ", plan-moved-on, version-conflict.", Errors: []int{409, 412, 428},
	}, h.saveDraft)
}

func (h Handler) stepContracts(c app.Contracts) {
	app.Handle[shareInput, noContent](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "sharePlan", Method: "POST", Path: "/plans/{planId}/share", Summary: "Show a draft to the guardians", DefaultStatus: 204,
		Description: "Needs an assessment, a goal and an accommodation." + plan + ", plan-incomplete, plan-moved-on, version-conflict.", Errors: []int{409, 412, 428},
	}, h.share)
	app.Handle[answerInput, noContent](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "recordPlanAnswer", Method: "POST", Path: "/plans/{planId}/answer", Summary: "Record what a guardian answered in a talk", DefaultStatus: 204, RequestBody: body("Who answered and how."),
		Description: "Answer the version read. An agreement ends the plan before it." + plan + ", guardian-not-verified, plan-moved-on.", Errors: []int{409},
	}, h.answerPlan)
	app.Handle[endInput, noContent](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "endPlan", Method: "POST", Path: "/plans/{planId}/end", Summary: "End a learning plan", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It stays readable." + plan + ", plan-moved-on.", Errors: []int{409},
	}, h.end)
}

func (h Handler) progressContracts(c app.Contracts) {
	app.Handle[progressInput, app.CreatedBody[GoalProgress]](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "recordGoalProgress", Method: "POST", Path: "/plans/{planId}/progress", Summary: "Note how far a pupil is with a goal", DefaultStatus: 201, RequestBody: body("The goal and how far the pupil is."),
		Description: "Only for a plan in use. The child's guardians can read it." + plan + ", plan-moved-on, idempotency-key-reused.", Errors: []int{409},
	}, h.recordProgress)
	app.Handle[voidInput, noContent](c, "unit", application.WritePlan, huma.Operation{
		OperationID: "voidGoalProgress", Method: "POST", Path: "/progress/{progressId}/void", Summary: "Take back a wrong note", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "Only its writer may. It leaves the portal." + plan + ", progress-voided.", Errors: []int{409},
	}, h.voidProgress)
}

func (h Handler) familyContracts(c app.Contracts) {
	const child = " Problems: child-not-found, inclusive-off"
	app.Handle[struct{}, app.PrivateBody[ChildPlans]](c, app.ChildScope, application.ReadPlan, huma.Operation{
		OperationID: "listChildPlans", Method: "GET", Path: "/family/plans", Summary: "Read the learning plans of one's own child",
		Description: "Shared ones, the one in use and those that ended within a year. The read is audited." + child + ".",
	}, h.childPlans)
	app.Handle[childAnswerInput, noContent](c, app.ChildScope, application.AnswerPlan, huma.Operation{
		OperationID: "answerChildPlan", Method: "POST", Path: "/family/plans/{planId}/answer", Summary: "Agree to a plan or ask to talk first", DefaultStatus: 204, RequestBody: body("The answer."),
		Description: "Answer only the shared version read, once." + child + ", plan-moved-on.", Errors: []int{409},
	}, h.answerChildPlan)
}
