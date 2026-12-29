// Package http binds the question bank and exams, on paper and on screen, to requests of a unit and of a pupil.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
)

// Handler serves questions, papers and answers. It has no service until the module has a database.
type Handler struct {
	service *application.Service
	room    *application.Room
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, room *application.Room) Handler {
	return Handler{service: s, room: room}
}

type QuestionPath struct {
	ID value.ID `path:"questionId" format:"uuid" maxLength:"36" doc:"Question ID."`
}
type PaperPath struct {
	ID value.ID `path:"paperId" format:"uuid" maxLength:"36" doc:"Exam ID."`
}
type SittingPath struct {
	ID value.ID `path:"sittingId" format:"uuid" maxLength:"36" doc:"Sitting ID: an exam given to a class."`
}

type (
	listQuestionsInput struct {
		Subject  value.ID `query:"subjectId" format:"uuid" maxLength:"36" doc:"Only this subject."`
		Grade    string   `query:"grade" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Only this grade level."`
		Kind     string   `query:"kind" enum:"choice,multiple,statement,match,short,essay" maxLength:"9" doc:"Only this kind."`
		Search   string   `query:"q" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Words in the topic or the question."`
		Mine     bool     `query:"mine" doc:"Only the caller's own."`
		Archived bool     `query:"archived" doc:"The archived ones instead of those in use."`
		Limit    int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor   value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addQuestionsInput struct {
		app.OnceKey
		Body ExamQuestionBatch
	}
	addFileInput struct {
		Body ExamFileUpload
	}
	filePath struct {
		File value.ID `path:"fileId" format:"uuid" maxLength:"36" doc:"File ID."`
	}
	saveQuestionInput struct {
		QuestionPath
		app.ReadVersion
		Body ExamQuestionUpdate
	}
	listPapersInput struct {
		Limit  int      `query:"limit" minimum:"1" maximum:"50" default:"30" doc:"Maximum records per page."`
		Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addPaperInput struct {
		app.OnceKey
		Body ExamPaperForm
	}
	savePaperInput struct {
		PaperPath
		app.ReadVersion
		Body ExamPaperUpdate
	}
	movePaperInput struct {
		PaperPath
		app.ReadVersion
	}
	addSittingInput struct {
		PaperPath
		app.OnceKey
		Body ExamSittingForm
	}
	moveSittingInput struct {
		SittingPath
		app.ReadVersion
	}
	arrangeInput struct {
		SittingPath
		app.ReadVersion
		Body ExamArrangement
	}
	extendInput struct {
		SittingPath
		app.ReadVersion
		Body ExamExtraTime
	}
	answersInput struct {
		SittingPath
		app.ReadVersion
		Body ExamAnswerChanges
	}
	rubricInput struct {
		SittingPath
		Number int `path:"number" minimum:"1" maximum:"100" doc:"Place of the essay on the paper."`
		app.ReadVersion
		Body ExamItemRubric
	}
	sendInput struct {
		SittingPath
		app.ReadVersion
		Body ExamResultForm
	}
	analysisInput struct {
		PaperPath
		Sitting value.ID `query:"sittingId" format:"uuid" maxLength:"36" doc:"Only this class. Without it, every class the caller may read."`
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "exam", Title: "Cendekia Exam API", Description: "Questions, exams on paper and on screen, answers and what they say about the questions.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "exam", Description: "Question bank and exams."}}, Contracts: h.contracts}
}

const (
	always   = " Problems: exam-off, exam-no-staff-record, exam-unavailable"
	changed  = ", version-conflict"
	paperAt  = "/papers/{paperId}"
	sittedAt = "/sittings/{sittingId}"

	mostUpload = 6 << 20
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.questionContracts(c)
	h.fileContracts(c)
	h.paperContracts(c)
	h.sittingContracts(c)
	h.screenContracts(c)
	h.pupilContracts(c)
}

func (h Handler) questionContracts(c app.Contracts) {
	app.Handle[listQuestionsInput, app.PrivateBody[ExamQuestionPage]](c, "unit", "exam.question.read", huma.Operation{
		OperationID: "listExamQuestions", Method: "GET", Path: "/questions", Summary: "List the question bank", Description: "The caller's own questions and those shared for a subject they teach, newest first. A principal reads all." + always + ".", Errors: []int{409},
	}, h.listQuestions)
	app.Handle[addQuestionsInput, app.CreatedBody[ExamQuestionPage]](c, "unit", "exam.question.update", huma.Operation{
		OperationID: "createExamQuestions", Method: "POST", Path: "/questions", Summary: "Add questions", DefaultStatus: 201, RequestBody: body("One or more questions of subjects the caller teaches."),
		Description: "One wrong question refuses the batch and names its place." + always + ", exam-subject-invalid, idempotency-key-reused.", Errors: []int{409},
	}, h.addQuestions)
	app.Handle[saveQuestionInput, app.PrivateBody[ExamQuestion]](c, "unit", "exam.question.update", huma.Operation{
		OperationID: "updateExamQuestion", Method: "PUT", Path: "/questions/{questionId}", Summary: "Change, share or archive a question", RequestBody: body("The whole question."),
		Description: "Final exams keep the question they were printed with." + always + changed + ", exam-subject-invalid.", Errors: []int{409, 412, 428},
	}, h.saveQuestion)
}

func (h Handler) fileContracts(c app.Contracts) {
	app.Handle[addFileInput, app.CreatedBody[ExamFileLine]](c, "unit", "exam.question.update", huma.Operation{
		OperationID: "createExamFile", Method: "POST", Path: "/files", Summary: "Add a picture or a sound for questions", DefaultStatus: 201, RequestBody: body("The file."), MaxBodyBytes: mostUpload,
		Description: "Sending the same file again returns the first one." + always + ".", Errors: []int{409, 413},
	}, h.addFile)
	app.Handle[filePath, app.PrivateBody[ExamFile]](c, "unit", "exam.question.read", huma.Operation{
		OperationID: "getExamFile", Method: "GET", Path: "/files/{fileId}", Summary: "Get a picture or a sound of a question", Description: "It never changes." + always + ".", Errors: []int{409},
	}, h.getFile)
}

func (h Handler) paperContracts(c app.Contracts) {
	app.Handle[listPapersInput, app.PrivateBody[ExamPaperPage]](c, "unit", "exam.paper.read", huma.Operation{
		OperationID: "listExamPapers", Method: "GET", Path: "/papers", Summary: "List exams", Description: "The caller's own and the final ones shared for a subject they teach, newest first. A principal reads all." + always + ".", Errors: []int{409},
	}, h.listPapers)
	app.Handle[addPaperInput, app.CreatedBody[ExamPaper]](c, "unit", "exam.paper.update", huma.Operation{
		OperationID: "createExamPaper", Method: "POST", Path: "/papers", Summary: "Start an exam", DefaultStatus: 201, RequestBody: body("What the exam is."),
		Description: "A draft without questions." + always + ", exam-subject-invalid, idempotency-key-reused.", Errors: []int{409},
	}, h.addPaper)
	app.Handle[PaperPath, app.PrivateBody[ExamPaper]](c, "unit", "exam.paper.read", huma.Operation{
		OperationID: "getExamPaper", Method: "GET", Path: paperAt, Summary: "Read an exam with its questions and key", Description: always[1:] + ".", Errors: []int{409},
	}, h.getPaper)
	app.Handle[savePaperInput, app.PrivateBody[ExamPaper]](c, "unit", "exam.paper.update", huma.Operation{
		OperationID: "saveExamPaper", Method: "PUT", Path: paperAt, Summary: "Save a draft with its questions", RequestBody: body("The whole exam."),
		Description: "The subject stays. An exam that was given to a class stays shared." + always + changed + ", exam-state, exam-question-invalid.", Errors: []int{409, 412, 428},
	}, h.savePaper)
	app.Handle[movePaperInput, app.PrivateBody[ExamPaper]](c, "unit", "exam.paper.update", huma.Operation{
		OperationID: "finalizeExamPaper", Method: "POST", Path: paperAt + "/finalize", Summary: "Finalise an exam", DefaultStatus: 200,
		Description: "The questions are copied, so that paper and key stay the same." + always + changed + ", exam-state, exam-empty.", Errors: []int{409, 412, 428},
	}, h.finalize)
	app.Handle[movePaperInput, app.PrivateBody[ExamPaper]](c, "unit", "exam.paper.update", huma.Operation{
		OperationID: "reopenExamPaper", Method: "POST", Path: paperAt + "/reopen", Summary: "Make a final exam a draft again", DefaultStatus: 200,
		Description: "Until the first answer is recorded." + always + changed + ", exam-state, exam-has-answers.", Errors: []int{409, 412, 428},
	}, h.reopen)
	app.Handle[movePaperInput, noContent](c, "unit", "exam.paper.update", huma.Operation{
		OperationID: "discardExamPaper", Method: "POST", Path: paperAt + "/discard", Summary: "Throw a draft away", DefaultStatus: 204,
		Description: "Its questions stay in the bank." + always + changed + ", exam-state.", Errors: []int{409, 412, 428},
	}, h.discardPaper)
	app.Handle[analysisInput, app.PrivateBody[ExamAnalysis]](c, "unit", "exam.result.read", huma.Operation{
		OperationID: "getExamAnalysis", Method: "GET", Path: paperAt + "/analysis", Summary: "Read how the questions did", Description: "Over pupils with every answer recorded. The read is audited." + always + ".", Errors: []int{409},
	}, h.analysis)
}

func (h Handler) sittingContracts(c app.Contracts) {
	app.Handle[addSittingInput, app.CreatedBody[ExamSitting]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "createExamSitting", Method: "POST", Path: paperAt + "/sittings", Summary: "Give an exam to a class", DefaultStatus: 201, RequestBody: body("The class, the day, and the hours when it is on screen."),
		Description: "A class gets an exam once; asking again returns it." + always + ", exam-state, exam-class-invalid.", Errors: []int{409},
	}, h.addSitting)
	app.Handle[SittingPath, app.PrivateBody[ExamSitting]](c, "unit", "exam.result.read", huma.Operation{
		OperationID: "getExamSitting", Method: "GET", Path: sittedAt, Summary: "Read the answers of a class", Description: "The read is audited." + always + ".", Errors: []int{409},
	}, h.getSitting)
	app.Handle[moveSittingInput, noContent](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "discardExamSitting", Method: "POST", Path: sittedAt + "/discard", Summary: "Take an exam back from a class", DefaultStatus: 204,
		Description: "Until the first answer is recorded." + always + changed + ", exam-has-answers.", Errors: []int{409, 412, 428},
	}, h.discardSitting)
	app.Handle[answersInput, app.PrivateBody[ExamSitting]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "saveExamAnswers", Method: "PATCH", Path: sittedAt + "/answers", Summary: "Record answers and points", RequestBody: body("Only what changed."),
		Description: "What has a key is marked at once." + always + changed + ", exam-state.", Errors: []int{409, 412, 428},
	}, h.saveAnswers)
	app.Handle[rubricInput, app.PrivateBody[ExamSitting]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "setExamItemRubric", Method: "PUT", Path: sittedAt + "/items/{number}/rubric", Summary: "Score an essay question with a rubric", RequestBody: body("The rubric."),
		Description: "For this class, before the first points; its highest total is the points of the question." + always + changed + ", exam-state, rubric-points, rubric-scored, rubric-retired.", Errors: []int{409, 412, 428},
	}, h.setRubric)
	app.Handle[sendInput, app.PrivateBody[ExamResultsSent]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "sendExamResults", Method: "POST", Path: sittedAt + "/send", Summary: "Send the marks to the grade book", DefaultStatus: 200, RequestBody: body("How the assessment appears there."),
		Description: "Sending again updates the scores of the same assessment; what is set for it in the grade book and remedial scores stay." + always + changed + ", exam-incomplete, gradebook-locked, report-locked, gradebook-narrative, gradebook-full.", Errors: []int{409, 412, 428},
	}, h.send)
}
