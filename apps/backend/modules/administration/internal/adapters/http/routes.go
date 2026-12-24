// Package http binds the school office to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
)

// Handler serves the school office. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type LetterPath struct {
	ID value.ID `path:"letterId" format:"uuid" maxLength:"36" doc:"Letter ID."`
}
type GraduationPath struct {
	ID value.ID `path:"graduationId" format:"uuid" maxLength:"36" doc:"Graduation ID."`
}

type PupilPath struct {
	ID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Pupil ID."`
}

// Page is where a list goes on and what it searches for. Huma reads the fields of an embedded struct only when it is exported.
type Page struct {
	Search string   `query:"q" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Part of the number or a text."`
	Limit  int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
	Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
}

func (p Page) at() application.Page { return application.Page{Before: p.Cursor, Limit: p.Limit} }

type (
	listLettersInput struct {
		State string `query:"state" enum:"draft,submitted,issued,void" doc:"Only letters in this state."`
		Page
	}
	addLetterInput struct {
		app.OnceKey
		Body LetterForm
	}
	saveLetterInput struct {
		LetterPath
		app.ReadVersion
		Body LetterForm
	}
	moveLetterInput struct {
		LetterPath
		app.ReadVersion
	}
	explainLetterInput struct {
		LetterPath
		app.ReadVersion
		Body OfficeReason
	}
	listIncomingInput struct{ Page }
	addIncomingInput  struct {
		app.OnceKey
		Body IncomingLetterForm
	}
	saveIncomingInput struct {
		LetterPath
		app.ReadVersion
		Body IncomingLetterForm
	}
	addGraduationInput struct {
		app.OnceKey
		Body GraduationForm
	}
	saveGraduationInput struct {
		GraduationPath
		app.ReadVersion
		Body GraduationForm
	}
	moveGraduationInput struct {
		GraduationPath
		app.ReadVersion
	}
	explainGraduationInput struct {
		GraduationPath
		app.ReadVersion
		Body OfficeReason
	}
	saveDiplomasInput struct {
		GraduationPath
		app.ReadVersion
		Body DiplomaNumbers
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "administration", Title: "Cendekia School Office API", Description: "Outgoing and incoming letters, and the graduation of a school year with its documents.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "administration", Description: "School office."}}, Contracts: h.contracts}
}

const (
	reads   = "Problems: administration-off, administration-unavailable"
	creates = reads + ", idempotency-key-reused"
	changes = reads + ", version-conflict"
	moves   = changes + ", administration-state"

	oneLetter     = "/letters/{letterId}"
	oneGraduation = "/graduations/{graduationId}"

	readLetters        = "administration.letter.read"
	writeLetters       = "administration.letter.update"
	approveLetters     = "administration.letter.approve"
	readGraduations    = "administration.graduation.read"
	writeGraduations   = "administration.graduation.update"
	approveGraduations = "administration.graduation.approve"
)

var conflicts = []int{409, 412, 428}

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.letterContracts(c)
	h.incomingContracts(c)
	h.graduationContracts(c)
}

func (h Handler) letterContracts(c app.Contracts) {
	app.Handle[listLettersInput, app.PrivateBody[LetterList]](c, "unit", readLetters, huma.Operation{
		OperationID: "listLetters", Method: "GET", Path: "/letters", Summary: "List outgoing letters", Description: "Newest first. " + reads + ".",
	}, h.listLetters)
	app.Handle[addLetterInput, app.CreatedBody[Letter]](c, "unit", writeLetters, huma.Operation{
		OperationID: "createLetter", Method: "POST", Path: "/letters", Summary: "Draft a letter", DefaultStatus: 201, RequestBody: form("The whole letter."),
		Description: "A draft has no number. " + creates + ".",
	}, h.addLetter)
	app.Handle[LetterPath, app.PrivateBody[Letter]](c, "unit", readLetters, huma.Operation{
		OperationID: "getLetter", Method: "GET", Path: oneLetter, Summary: "Read a letter", Description: "With the letterhead it prints. A read about a pupil is audited. " + reads + ".",
	}, h.getLetter)
	app.Handle[saveLetterInput, app.PrivateBody[Letter]](c, "unit", writeLetters, huma.Operation{
		OperationID: "updateLetter", Method: "PUT", Path: oneLetter, Summary: "Change a draft", Description: moves + ".", RequestBody: form("The whole letter."), Errors: conflicts,
	}, h.saveLetter)
	app.Handle[moveLetterInput, app.PrivateBody[Letter]](c, "unit", writeLetters, huma.Operation{
		OperationID: "submitLetter", Method: "POST", Path: oneLetter + "/submission", Summary: "Ask the principal to sign", DefaultStatus: 200, Description: moves + ".", Errors: conflicts,
	}, h.submitLetter)
	app.Handle[explainLetterInput, app.PrivateBody[Letter]](c, "unit", approveLetters, huma.Operation{
		OperationID: "returnLetter", Method: "POST", Path: oneLetter + "/return", Summary: "Send a letter back to the office", DefaultStatus: 200, Description: moves + ".", RequestBody: form("What has to change."), Errors: conflicts,
	}, h.returnLetter)
	app.Handle[moveLetterInput, app.PrivateBody[Letter]](c, "unit", approveLetters, huma.Operation{
		OperationID: "issueLetter", Method: "POST", Path: oneLetter + "/issue", Summary: "Issue a letter", DefaultStatus: 200, Description: "Gives it the next number and keeps it as it is. " + moves + ", administration-no-principal.", Errors: conflicts,
	}, h.issueLetter)
	app.Handle[explainLetterInput, app.PrivateBody[Letter]](c, "unit", approveLetters, huma.Operation{
		OperationID: "voidLetter", Method: "POST", Path: oneLetter + "/void", Summary: "Void an issued letter", DefaultStatus: 200, Description: "The letter and its number stay. " + moves + ".", RequestBody: form("Why it is void."), Errors: conflicts,
	}, h.voidLetter)
	app.Handle[moveLetterInput, noContent](c, "unit", writeLetters, huma.Operation{
		OperationID: "discardLetter", Method: "POST", Path: oneLetter + "/discard", Summary: "Remove a draft", DefaultStatus: 204, Description: moves + ".", Errors: conflicts,
	}, h.discardLetter)
}

func (h Handler) incomingContracts(c app.Contracts) {
	app.Handle[listIncomingInput, app.PrivateBody[IncomingLetterList]](c, "unit", readLetters, huma.Operation{
		OperationID: "listIncomingLetters", Method: "GET", Path: "/incoming-letters", Summary: "List incoming letters", Description: "Latest entry first. " + reads + ".",
	}, h.listIncoming)
	app.Handle[addIncomingInput, app.CreatedBody[IncomingLetter]](c, "unit", writeLetters, huma.Operation{
		OperationID: "createIncomingLetter", Method: "POST", Path: "/incoming-letters", Summary: "Register an incoming letter", DefaultStatus: 201, RequestBody: form("What the register keeps."),
		Description: "It gets the next number of the incoming series. " + creates + ".",
	}, h.addIncoming)
	app.Handle[saveIncomingInput, app.PrivateBody[IncomingLetter]](c, "unit", writeLetters, huma.Operation{
		OperationID: "updateIncomingLetter", Method: "PUT", Path: "/incoming-letters/{letterId}", Summary: "Correct an incoming letter", Description: "It keeps its number. " + changes + ".", RequestBody: form("The whole entry."), Errors: conflicts,
	}, h.saveIncoming)
}

func (h Handler) graduationContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[GraduationList]](c, "unit", readGraduations, huma.Operation{
		OperationID: "listGraduations", Method: "GET", Path: "/graduations", Summary: "List graduations", Description: "One per school year, newest first. " + reads + ".",
	}, h.listGraduations)
	app.Handle[addGraduationInput, app.CreatedBody[Graduation]](c, "unit", writeGraduations, huma.Operation{
		OperationID: "createGraduation", Method: "POST", Path: "/graduations", Summary: "Start the graduation of a school year", DefaultStatus: 201, RequestBody: form("Day of the decision and classes."),
		Description: "The pupils are those of the classes on the day of the decision. " + creates + ", administration-year-taken.", Errors: []int{409},
	}, h.addGraduation)
	app.Handle[GraduationPath, app.PrivateBody[Graduation]](c, "unit", readGraduations, huma.Operation{
		OperationID: "getGraduation", Method: "GET", Path: oneGraduation, Summary: "Read a graduation", Description: "Until it is issued, its pupils follow the classes. The read is audited. " + reads + ".",
	}, h.getGraduation)
	app.Handle[PupilPath, app.PrivateBody[PupilGraduation]](c, "unit", readGraduations, huma.Operation{
		OperationID: "getPupilGraduation", Method: "GET", Path: "/pupils/{studentId}/graduation", Summary: "Read how a pupil graduated", Description: "For the master register. The read is audited. " + reads + ".",
	}, h.pupilGraduation)
	app.Handle[saveGraduationInput, app.PrivateBody[Graduation]](c, "unit", writeGraduations, huma.Operation{
		OperationID: "updateGraduation", Method: "PUT", Path: oneGraduation, Summary: "Change a draft graduation", Description: moves + ", administration-year-taken.", RequestBody: form("Everything entered."), Errors: conflicts,
	}, h.saveGraduation)
	app.Handle[GraduationPath, app.PrivateBody[ReportAverages]](c, "unit", writeGraduations, huma.Operation{
		OperationID: "averageReportCards", Method: "GET", Path: oneGraduation + "/report-averages", Summary: "Average the issued report cards", Description: "Per subject and pupil, rounded half up to two decimals. Changes nothing. The read is audited. " + reads + ".",
	}, h.averages)
	app.Handle[moveGraduationInput, app.PrivateBody[Graduation]](c, "unit", writeGraduations, huma.Operation{
		OperationID: "submitGraduation", Method: "POST", Path: oneGraduation + "/submission", Summary: "Ask the principal to decide", DefaultStatus: 200, Description: moves + ", administration-incomplete.", Errors: conflicts,
	}, h.submitGraduation)
	app.Handle[explainGraduationInput, app.PrivateBody[Graduation]](c, "unit", approveGraduations, huma.Operation{
		OperationID: "returnGraduation", Method: "POST", Path: oneGraduation + "/return", Summary: "Send a graduation back to the office", DefaultStatus: 200, Description: "Also reopens an issued one. Its numbers stay. " + moves + ".", RequestBody: form("What has to change."), Errors: conflicts,
	}, h.returnGraduation)
	app.Handle[moveGraduationInput, app.PrivateBody[Graduation]](c, "unit", approveGraduations, huma.Operation{
		OperationID: "issueGraduation", Method: "POST", Path: oneGraduation + "/issue", Summary: "Issue a graduation", DefaultStatus: 200, Description: "Numbers the decision and two documents per graduate. A document keeps the number it has. " + moves + ", administration-incomplete, administration-no-principal.", Errors: conflicts,
	}, h.issueGraduation)
	app.Handle[saveDiplomasInput, app.PrivateBody[Graduation]](c, "unit", writeGraduations, huma.Operation{
		OperationID: "saveDiplomaNumbers", Method: "PUT", Path: oneGraduation + "/diploma-numbers", Summary: "Record national diploma numbers", Description: "Of an issued graduation. Pupils left out keep theirs. " + moves + ".", RequestBody: form("Numbers by pupil."), Errors: conflicts,
	}, h.saveDiplomas)
}
