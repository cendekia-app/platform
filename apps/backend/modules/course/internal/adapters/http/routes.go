// Package http binds courses to requests of staff, guardians and learners.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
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
	CohortPath struct {
		ID value.ID `path:"cohortId" format:"uuid" maxLength:"36" doc:"Group ID."`
	}
	LearnerPath struct {
		ID value.ID `path:"learnerId" format:"uuid" maxLength:"36" doc:"ID of a learner's time in a group."`
	}
	SessionPath struct {
		ID value.ID `path:"sessionId" format:"uuid" maxLength:"36" doc:"Session ID."`
	}

	createProgrammeInput struct{ Body CourseProgrammeForm }
	updateProgrammeInput struct {
		ID value.ID `path:"programmeId" format:"uuid" maxLength:"36" doc:"Programme ID."`
		app.ReadVersion
		Body CourseProgrammeForm
	}
	accreditationInput struct {
		app.StartVersion
		Body CourseAccreditationForm
	}
	createCohortInput struct{ Body CourseCohortForm }
	updateCohortInput struct {
		CohortPath
		app.ReadVersion
		Body CourseCohortChange
	}
	addLearnerInput struct {
		CohortPath
		Body CourseLearnerForm
	}
	endLearnerInput struct {
		LearnerPath
		Body CourseLeaveForm
	}
	planInput struct {
		CohortPath
		Body CourseSessionsForm
	}
	cancelSessionInput struct {
		SessionPath
		Body CourseReasonForm
	}
	attendanceInput struct {
		SessionPath
		app.StartVersion
		Body CourseAttendanceForm
	}
	scoresInput struct {
		LearnerPath
		app.ReadVersion
		Body CourseScoresForm
	}
	cancelCertificateInput struct {
		ID   value.ID `path:"certificateId" format:"uuid" maxLength:"36" doc:"Certificate ID."`
		Body CourseReasonForm
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "course", Title: "Cendekia Course API", Description: "Courses and equivalency programmes: groups, sessions and certificates.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "course", Description: "Learners who join all year, and what they finish."}}, Contracts: h.contracts}
}

const always = " Problems: course-off, course-unavailable"

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.programmeContracts(c)
	h.cohortContracts(c)
	h.learnerContracts(c)
	h.sessionContracts(c)
	h.certificateContracts(c)
	app.Handle[struct{}, app.PrivateBody[ChildCourses]](c, app.ChildScope, application.ReadFamilyProgress, huma.Operation{
		OperationID: "listChildCourses", Method: "GET", Path: "/family/courses", Summary: "Read the courses of one's own child, or one's own",
		Description: "Sessions, attendance, scores and the certificate in force. The read is audited. Problems: child-not-found, course-off.",
	}, h.childCourses)
}

func (h Handler) programmeContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CourseProgrammes]](c, "unit", application.ReadCohort, huma.Operation{
		OperationID: "listProgrammes", Method: "GET", Path: "/programmes", Summary: "List the programmes and the accreditation", Description: "Archived programmes too." + always + ".",
	}, h.programmes)
	app.Handle[createProgrammeInput, app.PrivateBody[CourseProgramme]](c, "unit", application.ManageProgramme, huma.Operation{
		OperationID: "createProgramme", Method: "POST", Path: "/programmes", Summary: "Add a programme", DefaultStatus: 201, RequestBody: body("The programme with its materials."),
		Description: "The name is unique, so a repeated request makes no second one." + always + ", course-name-taken.", Errors: []int{409},
	}, h.createProgramme)
	app.Handle[updateProgrammeInput, app.PrivateBody[CourseProgramme]](c, "unit", application.ManageProgramme, huma.Operation{
		OperationID: "updateProgramme", Method: "PUT", Path: "/programmes/{programmeId}", Summary: "Change or archive a programme", RequestBody: body("The whole programme."),
		Description: "Certificates that were issued stay as they are. The kind does not change." + always + ", course-name-taken, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateProgramme)
	app.Handle[accreditationInput, noContent](c, "unit", application.ManageAccreditation, huma.Operation{
		OperationID: "setAccreditation", Method: "PUT", Path: "/accreditation", Summary: "Record the accreditation of the provider", DefaultStatus: 204, RequestBody: body("The number and the last day."),
		Description: "Version 0 records the first one." + always + ", version-conflict.", Errors: []int{412, 428},
	}, h.setAccreditation)
}

func (h Handler) cohortContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CourseCohorts]](c, "unit", application.ReadCohort, huma.Operation{
		OperationID: "listCohorts", Method: "GET", Path: "/cohorts", Summary: "List the groups", Description: "Every group for the office and the principal; those with an own session for a tutor." + always + ".",
	}, h.cohorts)
	app.Handle[createCohortInput, app.PrivateBody[CourseCohortRef]](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "createCohort", Method: "POST", Path: "/cohorts", Summary: "Open a group", DefaultStatus: 201, RequestBody: body("The programme, the name and the days."),
		Description: "The name is unique in its programme, so a repeated request opens no second one." + always + ", course-name-taken.", Errors: []int{409},
	}, h.createCohort)
	app.Handle[updateCohortInput, noContent](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "updateCohort", Method: "PUT", Path: "/cohorts/{cohortId}", Summary: "Change or close a group", DefaultStatus: 204, RequestBody: body("The name, the days and the places."),
		Description: "A last day closes it. Learners and sessions stay within its days." + always + ", course-name-taken, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateCohort)
	app.Handle[CohortPath, app.PrivateBody[CourseCohortPage]](c, "unit", application.ReadCohort, huma.Operation{
		OperationID: "getCohort", Method: "GET", Path: "/cohorts/{cohortId}", Summary: "Read a group with its learners and sessions", Description: "The read is audited." + always + ".",
	}, h.cohort)
}

func (h Handler) learnerContracts(c app.Contracts) {
	app.Handle[addLearnerInput, app.PrivateBody[CourseLearnerRef]](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "addLearner", Method: "POST", Path: "/cohorts/{cohortId}/learners", Summary: "Take somebody into a group", DefaultStatus: 201, RequestBody: body("The student and the first day."),
		Description: "On any day while the group is open. A repeated request adds nobody twice." + always + ", already-learning, cohort-closed, cohort-full.", Errors: []int{409},
	}, h.addLearner)
	app.Handle[endLearnerInput, noContent](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "endLearner", Method: "POST", Path: "/learners/{learnerId}/end", Summary: "Record that a learner leaves", DefaultStatus: 204, RequestBody: body("The day and the reason."),
		Description: "Their record stays." + always + ", learner-left.", Errors: []int{409},
	}, h.endLearner)
	app.Handle[scoresInput, noContent](c, "unit", application.RecordScores, huma.Operation{
		OperationID: "setLearnerScores", Method: "PUT", Path: "/learners/{learnerId}/scores", Summary: "Record final scores of a learner", DefaultStatus: 204, RequestBody: body("One score per material."),
		Description: "Tutors of the group and the office." + always + ", version-conflict.", Errors: []int{412, 428},
	}, h.setScores)
}

func (h Handler) sessionContracts(c app.Contracts) {
	app.Handle[planInput, noContent](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "planSessions", Method: "POST", Path: "/cohorts/{cohortId}/sessions", Summary: "Plan sessions", DefaultStatus: 204, RequestBody: body("The first session and for how many weeks."),
		Description: "All of them or none. A repeated request is refused, because the tutor is busy by then." + always + ", tutor-busy.", Errors: []int{409},
	}, h.planSessions)
	app.Handle[cancelSessionInput, noContent](c, "unit", application.ManageCohort, huma.Operation{
		OperationID: "cancelCourseSession", Method: "POST", Path: "/sessions/{sessionId}/cancel", Summary: "Cancel a session", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It counts for nobody and stays readable." + always + ", session-cancelled.", Errors: []int{409},
	}, h.cancelSession)
	app.Handle[struct{}, app.PrivateBody[CourseAgenda]](c, "unit", application.ReadCohort, huma.Operation{
		OperationID: "listCourseSessions", Method: "GET", Path: "/sessions", Summary: "Read the sessions of the next four weeks",
		Description: "And earlier ones that lack attendance. Every session for the office and the principal, their own for a tutor." + always + ".",
	}, h.agenda)
	app.Handle[SessionPath, app.PrivateBody[CourseSessionPage]](c, "unit", application.ReadCohort, huma.Operation{
		OperationID: "getCourseSession", Method: "GET", Path: "/sessions/{sessionId}", Summary: "Read a session with the learners of that day", Description: "The read is audited." + always + ".",
	}, h.session)
	app.Handle[attendanceInput, noContent](c, "unit", application.RecordAttendance, huma.Operation{
		OperationID: "recordCourseAttendance", Method: "PUT", Path: "/sessions/{sessionId}/attendance", Summary: "Record who came", DefaultStatus: 204, RequestBody: body("Every learner of that day."),
		Description: "The tutor of the session or the office. Version 0 records it first." + always + ", learners-changed, session-cancelled, session-not-begun, version-conflict.", Errors: []int{409, 412, 428},
	}, h.recordAttendance)
}

func (h Handler) certificateContracts(c app.Contracts) {
	app.Handle[LearnerPath, app.PrivateBody[CourseCertificate]](c, "unit", application.CreateCertificate, huma.Operation{
		OperationID: "issueCertificate", Method: "POST", Path: "/learners/{learnerId}/certificate", Summary: "Issue a certificate", DefaultStatus: 201,
		Description: "Once per learner while none was cancelled." + always + ", certificate-issued, learner-not-ready, no-certificate.", Errors: []int{409},
	}, h.issueCertificate)
	app.Handle[cancelCertificateInput, noContent](c, "unit", application.WithdrawCertificate, huma.Operation{
		OperationID: "cancelCertificate", Method: "POST", Path: "/certificates/{certificateId}/cancel", Summary: "Cancel a certificate", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "It stays with the reason, and the office can issue another." + always + ", certificate-cancelled.", Errors: []int{409},
	}, h.cancelCertificate)
}
