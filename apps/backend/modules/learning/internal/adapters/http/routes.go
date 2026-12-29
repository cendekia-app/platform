// Package http binds lesson plans and assignments to requests of a unit and of a family.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
)

// Handler serves lesson plans and assignments. It has no service until the module has a database.
type Handler struct {
	service *application.Service
	family  *application.Family
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family) Handler {
	return Handler{service: s, family: f}
}

type PlanPath struct {
	ID value.ID `path:"planId" format:"uuid" maxLength:"36" doc:"Lesson plan ID."`
}
type AssignmentPath struct {
	ID value.ID `path:"assignmentId" format:"uuid" maxLength:"36" doc:"Assignment ID."`
}

type (
	listPlansInput struct {
		Subject  value.ID `query:"subjectId" format:"uuid" maxLength:"36" doc:"Only this subject."`
		Search   string   `query:"q" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Words in the title."`
		Mine     bool     `query:"mine" doc:"Only the caller's own."`
		Archived bool     `query:"archived" doc:"The archived ones instead of those in use."`
		Limit    int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor   value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addPlanInput struct {
		app.OnceKey
		Body LessonPlanForm
	}
	savePlanInput struct {
		PlanPath
		app.ReadVersion
		Body LessonPlanUpdate
	}
	scheduleInput struct {
		From value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"First day."`
		To   value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Last day, at most 30 days later."`
	}
	setPlanInput struct {
		app.OnceKey
		Body LessonScheduleForm
	}
	listAssignmentsInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
		Limit    int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor   value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addAssignmentsInput struct {
		app.OnceKey
		Body AssignmentForm
	}
	saveAssignmentInput struct {
		AssignmentPath
		app.ReadVersion
		Body AssignmentText
	}
	moveAssignmentInput struct {
		AssignmentPath
		app.ReadVersion
	}
	saveWorkInput struct {
		AssignmentPath
		app.ReadVersion
		Body AssignmentWork
	}
	rubricInput struct {
		AssignmentPath
		app.ReadVersion
		Body AssignmentRubric
	}
	sendInput struct {
		AssignmentPath
		app.ReadVersion
		Body AssignmentSendForm
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "learning", Title: "Cendekia Learning API", Description: "Lesson plans with their materials, and assignments from the class to the grade book.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "learning", Description: "Lesson plans and assignments."}}, Contracts: h.contracts}
}

const (
	always = " Problems: learning-off, learning-no-staff-record, learning-unavailable"
	one    = "/assignments/{assignmentId}"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.planContracts(c)
	h.assignmentContracts(c)
	h.familyContracts(c)
}

func (h Handler) planContracts(c app.Contracts) {
	app.Handle[listPlansInput, app.PrivateBody[LessonPlanPage]](c, "unit", "learning.plan.read", huma.Operation{
		OperationID: "listLessonPlans", Method: "GET", Path: "/plans", Summary: "List lesson plans", Description: "The caller's own and those shared for a subject they teach, newest first. A principal reads all." + always + ".", Errors: []int{409},
	}, h.listPlans)
	app.Handle[addPlanInput, app.CreatedBody[LessonPlan]](c, "unit", "learning.plan.update", huma.Operation{
		OperationID: "createLessonPlan", Method: "POST", Path: "/plans", Summary: "Write a lesson plan", DefaultStatus: 201, RequestBody: body("The plan, also when parts are still empty."),
		Description: "For a subject the caller teaches." + always + ", learning-subject-invalid, idempotency-key-reused.", Errors: []int{409},
	}, h.addPlan)
	app.Handle[PlanPath, app.PrivateBody[LessonPlan]](c, "unit", "learning.plan.read", huma.Operation{
		OperationID: "getLessonPlan", Method: "GET", Path: "/plans/{planId}", Summary: "Read a lesson plan", Description: always[1:] + ".", Errors: []int{409},
	}, h.getPlan)
	app.Handle[savePlanInput, app.PrivateBody[LessonPlan]](c, "unit", "learning.plan.update", huma.Operation{
		OperationID: "updateLessonPlan", Method: "PUT", Path: "/plans/{planId}", Summary: "Change, share or archive a lesson plan", RequestBody: body("The whole plan."),
		Description: "Only the caller's own." + always + ", version-conflict, learning-subject-invalid.", Errors: []int{409, 412, 428},
	}, h.savePlan)
	app.Handle[scheduleInput, app.PrivateBody[LessonSchedule]](c, "unit", "learning.plan.read", huma.Operation{
		OperationID: "listLessonSchedule", Method: "GET", Path: "/schedule", Summary: "Read which meetings have a plan", Description: "The caller's own meetings; a principal reads everybody's." + always + ".", Errors: []int{409},
	}, h.schedule)
	app.Handle[setPlanInput, noContent](c, "unit", "learning.plan.update", huma.Operation{
		OperationID: "planLessons", Method: "POST", Path: "/schedule", Summary: "Put a plan on meetings, or take it off", DefaultStatus: 204, RequestBody: body("The plan and its meetings."),
		Description: "A meeting has one plan; the last one counts. Repeating the request changes nothing." + always + ", learning-class-invalid.", Errors: []int{409},
	}, h.setPlan)
}

func (h Handler) assignmentContracts(c app.Contracts) {
	app.Handle[listAssignmentsInput, app.PrivateBody[AssignmentPage]](c, "unit", "learning.assignment.read", huma.Operation{
		OperationID: "listAssignments", Method: "GET", Path: "/assignments", Summary: "List the assignments of a semester", Description: "Those of classes the caller teaches, newest first. A principal reads all." + always + ".", Errors: []int{409},
	}, h.listAssignments)
	app.Handle[addAssignmentsInput, app.CreatedBody[AssignmentPage]](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "createAssignments", Method: "POST", Path: "/assignments", Summary: "Give an assignment to classes", DefaultStatus: 201, RequestBody: body("The assignment and its classes."),
		Description: "Each class gets its own, so that days and scores can differ." + always + ", learning-class-invalid, idempotency-key-reused.", Errors: []int{409},
	}, h.addAssignments)
	app.Handle[AssignmentPath, app.PrivateBody[Assignment]](c, "unit", "learning.assignment.read", huma.Operation{
		OperationID: "getAssignment", Method: "GET", Path: one, Summary: "Read the work of a class", Description: "The read is audited." + always + ".", Errors: []int{409},
	}, h.getAssignment)
	app.Handle[saveAssignmentInput, app.PrivateBody[Assignment]](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "updateAssignment", Method: "PUT", Path: one, Summary: "Change an assignment", RequestBody: body("The whole text."),
		Description: "An assignment with scores stays scored, and one with work from the screen stays on screen." + always + ", version-conflict, learning-has-work.", Errors: []int{409, 412, 428},
	}, h.saveAssignment)
	app.Handle[moveAssignmentInput, noContent](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "discardAssignment", Method: "POST", Path: one + "/discard", Summary: "Take an assignment back", DefaultStatus: 204,
		Description: "Until the first record." + always + ", version-conflict, learning-has-work.", Errors: []int{409, 412, 428},
	}, h.discardAssignment)
	app.Handle[saveWorkInput, app.PrivateBody[Assignment]](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "saveAssignmentWork", Method: "PATCH", Path: one + "/work", Summary: "Record who handed in what, and scores", RequestBody: body("Only pupils whose record changes."),
		Description: "A pupil without a state loses their record." + always + ", version-conflict, learning-unscored.", Errors: []int{409, 412, 428},
	}, h.saveWork)
	app.Handle[rubricInput, app.PrivateBody[Assignment]](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "setAssignmentRubric", Method: "PUT", Path: one + "/rubric", Summary: "Score an assignment with a rubric", RequestBody: body("The rubric."),
		Description: "Before the first score; its highest total is 100." + always + ", version-conflict, learning-unscored, rubric-points, rubric-scored, rubric-retired.", Errors: []int{409, 412, 428},
	}, h.setRubric)
	app.Handle[sendInput, app.PrivateBody[AssignmentSent]](c, "unit", "learning.assignment.update", huma.Operation{
		OperationID: "sendAssignmentScores", Method: "POST", Path: one + "/send", Summary: "Send the scores to the grade book", DefaultStatus: 200, RequestBody: body("How the assessment counts there."),
		Description: "Sending again updates the name, topic and scores of the same assessment; its kind and weight in the grade book and remedial scores stay." + always + ", version-conflict, learning-incomplete, learning-unscored, gradebook-locked, report-locked, gradebook-narrative, gradebook-full.", Errors: []int{409, 412, 428},
	}, h.send)
}
