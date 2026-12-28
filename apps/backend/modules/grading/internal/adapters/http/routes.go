// Package http binds scores and report cards to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
)

// Handler serves scores and report cards. It has no service until the module has a database.
type Handler struct {
	service *application.Service
	family  *application.Family
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family) Handler {
	return Handler{service: s, family: f}
}

// StartMatch accepts "0" for a record nobody has written yet.
type StartMatch struct {
	Match string `header:"If-Match" pattern:"^\"(0|[1-9][0-9]{0,9})\"$" minLength:"3" maxLength:"12" doc:"Quoted record version, \"0\" for the first write. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *StartMatch) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type BookPath struct {
	Teaching value.ID `path:"teachingId" format:"uuid" maxLength:"36" doc:"Teaching ID: a subject of a class."`
	Semester value.ID `path:"semesterId" format:"uuid" maxLength:"36" doc:"Semester ID."`
}

type ClassPath struct {
	Class    value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
	Semester value.ID `path:"semesterId" format:"uuid" maxLength:"36" doc:"Semester ID."`
}

type (
	listBooksInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
		Class    value.ID `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Every subject of this class. Without it, the caller's own subjects."`
	}
	planInput struct {
		BookPath
		StartMatch
		Body GradebookPlan
	}
	scoresInput struct {
		BookPath
		StartMatch
		Body ScoreChanges
	}
	moveBookInput struct {
		BookPath
		StartMatch
	}
	returnBookInput struct {
		BookPath
		StartMatch
		Body GradingReason
	}
	listReportsInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
	}
	entriesInput struct {
		ClassPath
		StartMatch
		Body ReportEntries
	}
	moveReportInput struct {
		ClassPath
		StartMatch
	}
	returnReportInput struct {
		ClassPath
		StartMatch
		Body GradingReason
	}
	pupilCardsInput struct {
		Student  value.ID `query:"studentId" required:"true" format:"uuid" maxLength:"36" doc:"Student ID."`
		Semester value.ID `query:"semesterId" format:"uuid" maxLength:"36" doc:"One semester with every revision that was issued. Without it, the latest card of each semester."`
	}
)

type result[T any] struct {
	Cache string `header:"Cache-Control" enum:"private, no-store" doc:"Pupils' results cannot be cached."`
	Body  T
}

func private[T any](body T) *result[T] { return &result[T]{Cache: "private, no-store", Body: body} }

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "grading", Title: "Cendekia Grading API", Description: "Scores of each subject and the report cards made from them.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "grading", Description: "Scores and report cards."}}, Contracts: h.contracts}
}

const (
	always  = " Problems: grading-off, grading-no-staff-record, grading-unavailable"
	changed = ", version-conflict"
	books   = "/gradebooks/{teachingId}/{semesterId}"
	reports = "/class-reports/{classGroupId}/{semesterId}"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.familyContracts(c)
	h.bookContracts(c)
	h.reportContracts(c)
}

func (h Handler) bookContracts(c app.Contracts) {
	app.Handle[listBooksInput, result[GradebookList]](c, "unit", "grading.gradebook.read", huma.Operation{
		OperationID: "listGradebooks", Method: "GET", Path: "/gradebooks", Summary: "List subjects with how far their scores are", Description: "The caller's own subjects, or those of one class." + always + ".", Errors: []int{409},
	}, h.listBooks)
	app.Handle[BookPath, result[Gradebook]](c, "unit", "grading.gradebook.read", huma.Operation{
		OperationID: "getGradebook", Method: "GET", Path: books, Summary: "Read the scores of a subject", Description: "Every pupil with scores, final score and description. The read is audited." + always + ".", Errors: []int{409},
	}, h.getBook)
	app.Handle[planInput, result[Gradebook]](c, "unit", "grading.gradebook.update", huma.Operation{
		OperationID: "saveGradebookPlan", Method: "PUT", Path: books + "/plan", Summary: "Save the assessments of a subject", RequestBody: body("The whole plan."),
		Description: "An assessment left out goes with its scores." + always + changed + ", gradebook-locked, report-locked.", Errors: []int{409, 412, 428},
	}, h.savePlan)
	app.Handle[scoresInput, result[Gradebook]](c, "unit", "grading.gradebook.update", huma.Operation{
		OperationID: "saveScores", Method: "PATCH", Path: books + "/scores", Summary: "Save scores and descriptions", RequestBody: body("Only what changed."),
		Description: "The rest stays as it is." + always + changed + ", gradebook-locked, report-locked.", Errors: []int{409, 412, 428},
	}, h.saveScores)
	app.Handle[moveBookInput, result[Gradebook]](c, "unit", "grading.gradebook.submit", huma.Operation{
		OperationID: "submitGradebook", Method: "POST", Path: books + "/submit", Summary: "Hand in a subject",
		Description: "The scores stop changing." + always + changed + ", gradebook-incomplete, gradebook-locked, report-locked.", Errors: []int{409, 412, 428},
	}, h.submitBook)
	app.Handle[returnBookInput, result[Gradebook]](c, "unit", "grading.gradebook.return", huma.Operation{
		OperationID: "returnGradebook", Method: "POST", Path: books + "/return", Summary: "Return a subject to its teacher", RequestBody: body("Why it comes back."),
		Description: "Until the class goes to the principal." + always + changed + ", gradebook-not-handed-in, report-locked.", Errors: []int{409, 412, 428},
	}, h.returnBook)
}

func (h Handler) reportContracts(c app.Contracts) {
	app.Handle[listReportsInput, result[ClassReportList]](c, "unit", "grading.report_card.read", huma.Operation{
		OperationID: "listClassReports", Method: "GET", Path: "/class-reports", Summary: "List classes with the state of their report cards", Description: "The classes the caller may read." + always + ".", Errors: []int{409},
	}, h.listReports)
	app.Handle[ClassPath, result[ClassReport]](c, "unit", "grading.report_card.read", huma.Operation{
		OperationID: "getClassReport", Method: "GET", Path: reports, Summary: "Read the report work of a class", Description: "Subjects handed in and what is filled in per pupil. The read is audited." + always + ".", Errors: []int{409},
	}, h.getReport)
	app.Handle[entriesInput, result[ClassReport]](c, "unit", "grading.report_card.update", huma.Operation{
		OperationID: "saveClassReport", Method: "PATCH", Path: reports, Summary: "Save absences, notes and activities", RequestBody: body("The pupils that changed."),
		Description: "Each pupil sent is replaced whole." + always + changed + ", report-locked.", Errors: []int{409, 412, 428},
	}, h.saveReport)
	app.Handle[moveReportInput, result[ClassReport]](c, "unit", "grading.report_card.submit", huma.Operation{
		OperationID: "submitClassReport", Method: "POST", Path: reports + "/submit", Summary: "Send a class to the principal",
		Description: "Every subject has to be handed in." + always + changed + ", report-incomplete, report-state.", Errors: []int{409, 412, 428},
	}, h.submitReport)
	app.Handle[moveReportInput, result[ClassReport]](c, "unit", "grading.report_card.publish", huma.Operation{
		OperationID: "publishClassReport", Method: "POST", Path: reports + "/publish", Summary: "Issue the report cards of a class",
		Description: "Each pupil gets a numbered card that never changes. After a reopening only changed cards get a next revision. Refused when a subject or a pupil came to the class after it was handed in." + always + changed + ", report-incomplete, report-state.", Errors: []int{409, 412, 428},
	}, h.publishReport)
	app.Handle[returnReportInput, result[ClassReport]](c, "unit", "grading.report_card.return", huma.Operation{
		OperationID: "returnClassReport", Method: "POST", Path: reports + "/return", Summary: "Send a class back or reopen it", RequestBody: body("Why it comes back."),
		Description: "Issued cards stay readable." + always + changed + ", report-state.", Errors: []int{409, 412, 428},
	}, h.returnReport)
	app.Handle[ClassPath, result[ReportCards]](c, "unit", "grading.report_card.read", huma.Operation{
		OperationID: "listClassCards", Method: "GET", Path: reports + "/cards", Summary: "Read the report cards of a class", Description: "As they are printed: issued ones once published, drafts before. The read is audited." + always + ".", Errors: []int{409},
	}, h.classCards)
	app.Handle[pupilCardsInput, result[ReportCards]](c, "unit", "grading.report_card.read", huma.Operation{
		OperationID: "listPupilCards", Method: "GET", Path: "/report-cards", Summary: "Read the issued report cards of a pupil", Description: "The latest revision of each semester, or every revision of one semester, newest first. The read is audited." + always + ".", Errors: []int{409},
	}, h.pupilCards)
}
