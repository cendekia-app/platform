// Package http binds memorisation circles to requests of staff and families.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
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

	createHalaqahInput struct{ Body HalaqahForm }
	updateHalaqahInput struct {
		ID value.ID `path:"halaqahId" format:"uuid" maxLength:"36" doc:"Halaqah ID."`
		app.ReadVersion
		Body HalaqahChange
	}
	progressInput struct {
		Halaqah value.ID `query:"halaqahId" format:"uuid" maxLength:"36" doc:"A circle the caller teaches."`
		Class   value.ID `query:"classGroupId" format:"uuid" maxLength:"36" doc:"A class the caller leads. Used when halaqahId is absent."`
	}
	depositInput struct {
		app.OnceKey
		Body DepositForm
	}
	examInput struct {
		app.OnceKey
		Body TahfizhExamForm
	}
	voidDepositInput struct {
		ID   value.ID `path:"depositId" format:"uuid" maxLength:"36" doc:"Deposit ID."`
		Body TahfizhVoidForm
	}
	voidExamInput struct {
		ID   value.ID `path:"examId" format:"uuid" maxLength:"36" doc:"Exam ID."`
		Body TahfizhVoidForm
	}
	goalsInput struct{ Body GoalForm }
	booksInput struct{ Body ReadingBooksForm }
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "tahfizh", Title: "Cendekia Tahfizh API", Description: "Memorisation circles, deposits, reading, revision and exams.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "tahfizh", Description: "Memorisation of the Quran."}}, Contracts: h.contracts}
}

const always = " Problems: tahfizh-off, tahfizh-unavailable"

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.halaqahContracts(c)
	h.progressContracts(c)
	h.recordContracts(c)
	h.syahadahContracts(c)
	app.Handle[struct{}, app.PrivateBody[ChildTahfizh]](c, app.ChildScope, application.ReadProgress, huma.Operation{
		OperationID: "getChildTahfizh", Method: "GET", Path: "/family/progress", Summary: "Read how far one's own child is", Description: "Voided records are left out. The read is audited. Problems: child-not-found, tahfizh-off.",
	}, h.childProgress)
}

func (h Handler) halaqahContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[Halaqahs]](c, "unit", application.ReadHalaqah, huma.Operation{
		OperationID: "listHalaqahs", Method: "GET", Path: "/halaqahs", Summary: "List the circles and classes the caller may open", Description: "Every circle for the office and the principal, their own for a teacher." + always + ".",
	}, h.halaqahs)
	app.Handle[createHalaqahInput, app.PrivateBody[Halaqah]](c, "unit", application.ManageHalaqah, huma.Operation{
		OperationID: "createHalaqah", Method: "POST", Path: "/halaqahs", Summary: "Make a circle", DefaultStatus: 201, RequestBody: body("The teacher and the pupils."),
		Description: "A pupil of another circle moves to this one. The name is unique, so a repeated request makes no second circle." + always + ", halaqah-name-taken.", Errors: []int{409},
	}, h.createHalaqah)
	app.Handle[updateHalaqahInput, app.PrivateBody[Halaqah]](c, "unit", application.ManageHalaqah, huma.Operation{
		OperationID: "updateHalaqah", Method: "PUT", Path: "/halaqahs/{halaqahId}", Summary: "Change or archive a circle", RequestBody: body("The whole circle. A pupil who is left out has no circle any more."),
		Description: "Archiving lets every pupil go and cannot be undone." + always + ", halaqah-name-taken, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateHalaqah)
	app.Handle[booksInput, noContent](c, "unit", application.ManageHalaqah, huma.Operation{
		OperationID: "setReadingBooks", Method: "PUT", Path: "/books", Summary: "Set the books pupils learn to read from", DefaultStatus: 204, RequestBody: body("The whole list, in order."),
		Description: "A book that is left out is archived; older records still name it. The last list counts." + always + ".",
	}, h.setBooks)
}

func (h Handler) progressContracts(c app.Contracts) {
	app.Handle[progressInput, app.PrivateBody[TahfizhProgress]](c, "unit", application.ReadProgress, huma.Operation{
		OperationID: "listTahfizhProgress", Method: "GET", Path: "/progress", Summary: "Read how far the pupils of a circle or class are", Description: "Name one circle or one class. The read is audited." + always + ".",
	}, h.progress)
	app.Handle[StudentPath, app.PrivateBody[StudentTahfizh]](c, "unit", application.ReadProgress, huma.Operation{
		OperationID: "getStudentTahfizh", Method: "GET", Path: "/students/{studentId}/progress", Summary: "Read the memorisation of a pupil", Description: "With the last 100 deposits; the sums cover all of them. The read is audited." + always + ".",
	}, h.student)
	app.Handle[goalsInput, noContent](c, "unit", application.UpdateProgress, huma.Operation{
		OperationID: "setTahfizhGoals", Method: "PUT", Path: "/goals", Summary: "Set or remove what pupils aim for", DefaultStatus: 204, RequestBody: body("The pupils and their goal, or none."),
		Description: "Each pupil has one goal; the last one counts." + always + ", tahfizh-no-circle.", Errors: []int{409},
	}, h.goals)
}

func (h Handler) recordContracts(c app.Contracts) {
	const records = always + ", tahfizh-no-circle, tahfizh-closed-day, idempotency-key-reused."
	app.Handle[depositInput, app.CreatedBody[Deposit]](c, "unit", application.UpdateProgress, huma.Operation{
		OperationID: "recordDeposit", Method: "POST", Path: "/deposits", Summary: "Record what a pupil recited", DefaultStatus: 201, RequestBody: body("What was heard and how it went."),
		Description: "Name verses, or pages of a book for reading. Only new and earlier verses count as memorised, unless marked repeat." + records, Errors: []int{409},
	}, h.recordDeposit)
	app.Handle[voidDepositInput, noContent](c, "unit", application.UpdateProgress, huma.Operation{
		OperationID: "voidDeposit", Method: "POST", Path: "/deposits/{depositId}/void", Summary: "Take back a wrong deposit", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It stops counting and stays readable to staff." + always + ", tahfizh-no-circle, tahfizh-voided.", Errors: []int{409},
	}, h.voidDeposit)
	app.Handle[examInput, app.CreatedBody[TahfizhExam]](c, "unit", application.UpdateProgress, huma.Operation{
		OperationID: "recordTahfizhExam", Method: "POST", Path: "/exams", Summary: "Record an exam of juz or of a book", DefaultStatus: 201, RequestBody: body("What was tested and the result."),
		Description: "An exam of juz never changes what counts as memorised. A passed test of a book lets the pupil go on to the next one." + records, Errors: []int{409},
	}, h.recordExam)
	app.Handle[voidExamInput, noContent](c, "unit", application.UpdateProgress, huma.Operation{
		OperationID: "voidTahfizhExam", Method: "POST", Path: "/exams/{examId}/void", Summary: "Take back a wrong exam", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It stays readable to staff." + always + ", tahfizh-no-circle, tahfizh-voided.", Errors: []int{409},
	}, h.voidExam)
}
