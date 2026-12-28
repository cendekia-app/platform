// Package http binds internships and competency tests to requests of staff, guardians and pupils.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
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
	PlacementPath struct {
		ID value.ID `path:"placementId" format:"uuid" maxLength:"36" doc:"Placement ID."`
	}
	TestPath struct {
		ID value.ID `path:"testId" format:"uuid" maxLength:"36" doc:"Test ID."`
	}

	createPartnerInput struct{ Body PartnerForm }
	updatePartnerInput struct {
		ID value.ID `path:"partnerId" format:"uuid" maxLength:"36" doc:"Partner ID."`
		app.ReadVersion
		Body PartnerForm
	}
	createVacancyInput struct{ Body VacancyForm }
	updateVacancyInput struct {
		ID value.ID `path:"vacancyId" format:"uuid" maxLength:"36" doc:"Vacancy ID."`
		app.ReadVersion
		Body VacancyChange
	}
	createPlacementsInput struct{ Body PlacementForm }
	updatePlacementInput  struct {
		PlacementPath
		app.ReadVersion
		Body PlacementChange
	}
	cancelPlacementInput struct {
		PlacementPath
		Body VocationalReason
	}
	readEntriesInput struct {
		PlacementPath
		Body InternshipReadings
	}
	visitInput struct {
		PlacementPath
		Day  value.Date `path:"day" format:"date" maxLength:"10" doc:"Day of the visit."`
		Body VisitForm
	}
	assessmentInput struct {
		PlacementPath
		app.StartVersion
		Body InternshipAssessmentForm
	}
	createTestInput struct{ Body CompetencyTestForm }
	updateTestInput struct {
		TestPath
		app.ReadVersion
		Body CompetencyTestForm
	}
	cancelTestInput struct {
		TestPath
		Body VocationalReason
	}
	resultsInput struct {
		TestPath
		app.ReadVersion
		Body CompetencyResults
	}
	journalInput struct {
		Day value.Date `path:"day" format:"date" maxLength:"10" doc:"The day the entry is about."`
		app.StartVersion
		Body InternshipEntryForm
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "vocational", Title: "Cendekia Vocational API", Description: "Vocational schools: internships, competency tests and vacancies.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "vocational", Description: "Pupils at work, and what they can do."}}, Contracts: h.contracts}
}

const always = " Problems: vocational-off, vocational-unavailable"

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.partnerContracts(c)
	h.placementContracts(c)
	h.supervisionContracts(c)
	h.testContracts(c)
	h.familyContracts(c)
}

func (h Handler) partnerContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[VocationalPartners]](c, "unit", application.ReadPartner, huma.Operation{
		OperationID: "listPartners", Method: "GET", Path: "/partners", Summary: "List the partners and their vacancies", Description: "Archived and closed ones too." + always + ".",
	}, h.partners)
	app.Handle[createPartnerInput, app.PrivateBody[VocationalPartner]](c, "unit", application.ManagePartner, huma.Operation{
		OperationID: "createPartner", Method: "POST", Path: "/partners", Summary: "Add a partner", DefaultStatus: 201, RequestBody: body("The partner and its agreement."),
		Description: "The name is unique, so a repeated request makes no second one." + always + ", vocational-name-taken.", Errors: []int{409},
	}, h.createPartner)
	app.Handle[updatePartnerInput, app.PrivateBody[VocationalPartner]](c, "unit", application.ManagePartner, huma.Operation{
		OperationID: "updatePartner", Method: "PUT", Path: "/partners/{partnerId}", Summary: "Change or archive a partner", RequestBody: body("The whole partner."),
		Description: "Placements stay as they are." + always + ", version-conflict, vocational-name-taken.", Errors: []int{409, 412, 428},
	}, h.updatePartner)
	app.Handle[createVacancyInput, app.PrivateBody[VocationalVacancy]](c, "unit", application.ManagePartner, huma.Operation{
		OperationID: "createVacancy", Method: "POST", Path: "/vacancies", Summary: "Publish a vacancy", DefaultStatus: 201, RequestBody: body("The partner and the job."),
		Description: "Pupils and guardians see it until its last day. A repeated request publishes no second one." + always + ", vocational-name-taken.", Errors: []int{409},
	}, h.createVacancy)
	app.Handle[updateVacancyInput, app.PrivateBody[VocationalVacancy]](c, "unit", application.ManagePartner, huma.Operation{
		OperationID: "updateVacancy", Method: "PUT", Path: "/vacancies/{vacancyId}", Summary: "Change or close a vacancy", RequestBody: body("The whole vacancy."),
		Description: "The partner does not change." + always + ", version-conflict, vocational-name-taken.", Errors: []int{409, 412, 428},
	}, h.updateVacancy)
}

func (h Handler) placementContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[VocationalPlacements]](c, "unit", application.ReadPlacement, huma.Operation{
		OperationID: "listPlacements", Method: "GET", Path: "/placements", Summary: "List the internships",
		Description: "Every one for the office and the principal, their own pupils for a supervisor. The read is audited." + always + ".",
	}, h.placements)
	app.Handle[createPlacementsInput, noContent](c, "unit", application.ManagePlacement, huma.Operation{
		OperationID: "createPlacements", Method: "POST", Path: "/placements", Summary: "Place pupils at a partner", DefaultStatus: 204, RequestBody: body("The pupils, the partner and the days."),
		Description: "All of them or none. A repeated request is refused, because the pupils have a place by then." + always + ", agreement-missing.", Errors: []int{409},
	}, h.place)
	app.Handle[PlacementPath, app.PrivateBody[VocationalPlacementPage]](c, "unit", application.ReadPlacement, huma.Operation{
		OperationID: "getPlacement", Method: "GET", Path: "/placements/{placementId}", Summary: "Read an internship with its journal", Description: "The read is audited." + always + ".",
	}, h.placement)
	app.Handle[updatePlacementInput, noContent](c, "unit", application.ManagePlacement, huma.Operation{
		OperationID: "updatePlacement", Method: "PUT", Path: "/placements/{placementId}", Summary: "Change an internship", DefaultStatus: 204, RequestBody: body("The supervisor, the mentor, the last day and the way of working."),
		Description: "Until it is assessed." + always + ", placement-closed, version-conflict.", Errors: []int{409, 412, 428},
	}, h.changePlacement)
	app.Handle[cancelPlacementInput, noContent](c, "unit", application.ManagePlacement, huma.Operation{
		OperationID: "cancelPlacement", Method: "POST", Path: "/placements/{placementId}/cancel", Summary: "Cancel an internship", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It stays readable for the school, and the pupil can get another place." + always + ", placement-closed.", Errors: []int{409},
	}, h.cancelPlacement)
}

func (h Handler) supervisionContracts(c app.Contracts) {
	app.Handle[readEntriesInput, noContent](c, "unit", application.Supervise, huma.Operation{
		OperationID: "readJournalEntries", Method: "POST", Path: "/placements/{placementId}/readings", Summary: "Mark journal entries as read", DefaultStatus: 204, RequestBody: body("The entries as the supervisor saw them."),
		Description: "All of them or none. The pupil can no longer change them. Marking again does nothing." + always + ", journal-changed.", Errors: []int{409},
	}, h.readEntries)
	app.Handle[visitInput, noContent](c, "unit", application.Supervise, huma.Operation{
		OperationID: "recordVisit", Method: "PUT", Path: "/placements/{placementId}/visits/{day}", Summary: "Record how the school followed a pupil", DefaultStatus: 204, RequestBody: body("The way and what the supervisor found."),
		Description: "One per day; a second one replaces it." + always + ", placement-closed.", Errors: []int{409},
	}, h.recordVisit)
	app.Handle[assessmentInput, noContent](c, "unit", application.Supervise, huma.Operation{
		OperationID: "setAssessment", Method: "PUT", Path: "/placements/{placementId}/assessment", Summary: "Record the mentor's assessment", DefaultStatus: 204, RequestBody: body("The scores the mentor signed."),
		Description: "From the last day on. Version 0 records it first and closes the internship." + always + ", placement-closed, placement-running, version-conflict.", Errors: []int{409, 412, 428},
	}, h.setAssessment)
}

func (h Handler) testContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CompetencyTests]](c, "unit", application.ReadCompetency, huma.Operation{
		OperationID: "listCompetencyTests", Method: "GET", Path: "/tests", Summary: "List the competency tests", Description: "Without names." + always + ".",
	}, h.tests)
	app.Handle[createTestInput, app.PrivateBody[CompetencyTestRef]](c, "unit", application.ManageCompetency, huma.Operation{
		OperationID: "createCompetencyTest", Method: "POST", Path: "/tests", Summary: "Plan a competency test", DefaultStatus: 201, RequestBody: body("The scheme, the examiner, the day and the pupils."),
		Description: "The scheme, day and examiner are unique, so a repeated request plans no second one." + always + ", test-exists.", Errors: []int{409},
	}, h.createTest)
	app.Handle[TestPath, app.PrivateBody[CompetencyTestPage]](c, "unit", application.ReadCompetency, huma.Operation{
		OperationID: "getCompetencyTest", Method: "GET", Path: "/tests/{testId}", Summary: "Read a competency test with its results", Description: "The read is audited." + always + ".",
	}, h.test)
	app.Handle[updateTestInput, noContent](c, "unit", application.ManageCompetency, huma.Operation{
		OperationID: "updateCompetencyTest", Method: "PUT", Path: "/tests/{testId}", Summary: "Change a competency test", DefaultStatus: 204, RequestBody: body("The whole test with its pupils."),
		Description: "Until it has results." + always + ", test-closed, test-exists, version-conflict.", Errors: []int{409, 412, 428},
	}, h.changeTest)
	app.Handle[cancelTestInput, noContent](c, "unit", application.ManageCompetency, huma.Operation{
		OperationID: "cancelCompetencyTest", Method: "POST", Path: "/tests/{testId}/cancel", Summary: "Cancel a competency test", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "Until it has results." + always + ", test-closed.", Errors: []int{409},
	}, h.cancelTest)
	app.Handle[resultsInput, noContent](c, "unit", application.ManageCompetency, huma.Operation{
		OperationID: "setCompetencyResults", Method: "PUT", Path: "/tests/{testId}/results", Summary: "Record the results of a competency test", DefaultStatus: 204, RequestBody: body("One result for everybody in the test."),
		Description: "From its day on. Sending them again corrects them." + always + ", test-closed, test-not-begun, version-conflict.", Errors: []int{409, 412, 428},
	}, h.setResults)
}

func (h Handler) familyContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ChildVocational]](c, app.ChildScope, application.ReadProgress, huma.Operation{
		OperationID: "getChildVocational", Method: "GET", Path: "/family/overview", Summary: "Read the internships and tests of one's own child, or one's own",
		Description: "With the journal, the visits, the assessment and open vacancies. The read is audited. Problems: child-not-found, vocational-off.",
	}, h.overview)
	app.Handle[journalInput, noContent](c, app.ChildScope, application.WriteJournal, huma.Operation{
		OperationID: "writeJournalEntry", Method: "PUT", Path: "/family/journal/{day}", Summary: "Write one's own internship journal", DefaultStatus: 204, RequestBody: body("What the pupil did that day."),
		Description: "Only the pupil, for today and the 7 days before, until the supervisor read it. Version 0 writes it first. Problems: child-not-found, journal-closed, version-conflict, vocational-off.", Errors: []int{409, 412, 428},
	}, h.writeEntry)
}
