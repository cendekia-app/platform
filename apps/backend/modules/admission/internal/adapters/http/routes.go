package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
)

// Handler serves the intake. It has no service until the module has a database.
type Handler struct {
	service  *application.Service
	families *application.Families
	central  *application.Central
	limits   limits
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Families, c *application.Central) Handler {
	return Handler{service: s, families: f, central: c, limits: newLimits()}
}

type Key struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per submission, reused for retries."`
}
type IfMatch struct {
	Match string `header:"If-Match" pattern:"^\"[1-9][0-9]{0,9}\"$" minLength:"3" maxLength:"12" doc:"Quoted record version. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *IfMatch) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type WavePath struct {
	ID value.ID `path:"intakeId" format:"uuid" maxLength:"36" doc:"Wave ID."`
}
type ApplicationPath struct {
	ID value.ID `path:"applicationId" format:"uuid" maxLength:"36" doc:"Application ID."`
}
type (
	listIntakesInput  struct{}
	createIntakeInput struct {
		Key
		Body IntakePlan
	}
	updateIntakeInput struct {
		WavePath
		IfMatch
		Body IntakePlan
	}
	moveIntakeInput struct {
		WavePath
		IfMatch
	}
	listApplicationsInput struct {
		WavePath
		Status []string `query:"status" maxItems:"8" enum:"registered,offered,reserve,accepted,enrolled,declined,withdrawn,expired" maxLength:"10" doc:"Only these statuses."`
		Q      string   `query:"q" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"Part of the child's name, or the number."`
		Limit  int32    `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
		Cursor string   `query:"cursor" maxLength:"10" pattern:"^[0-9]*$" doc:"Opaque token from the previous page."`
	}
	createApplicationInput struct {
		WavePath
		Key
		Body NewApplication
	}
	updateApplicationInput struct {
		ApplicationPath
		IfMatch
		Body ApplicationForm
	}
	moveApplicationInput struct {
		ApplicationPath
		IfMatch
	}
	endApplicationInput struct {
		ApplicationPath
		IfMatch
		Body AdmissionReason
	}
	proposeInput struct {
		WavePath
		IfMatch
		Body SelectionPlan
	}
	rejectInput struct {
		WavePath
		IfMatch
		Body AdmissionReason
	}
	offerInput struct {
		WavePath
		IfMatch
		Body Offer
	}
	moveSeatsInput struct {
		WavePath
		IfMatch
		Body SeatMoveRequest
	}
	enrolInput struct {
		WavePath
		IfMatch
		Body AdmitRequest
	}
)

type result[T any] struct {
	Cache  string `header:"Cache-Control" enum:"private, no-store" doc:"Applicants' data cannot be cached."`
	Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
	Body   T
}

func private[T any](body T) *result[T] { return &result[T]{Cache: "private, no-store", Body: body} }

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "admission", Title: "Cendekia Admission API", Description: "Waves, applications and the decision about them, at the school's front office and online.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "admission", Description: "Waves, applications and decisions."}}, Contracts: h.contracts}
}

const (
	always  = " Problems: admission-off, admission-no-staff-record, admission-unavailable"
	changed = ", version-conflict"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.intakeContracts(c)
	h.applicationContracts(c)
	h.selectionContracts(c)
	h.submissionContracts(c)
	h.answerContracts(c)
	h.familyContracts(c)
	h.stepContracts(c)
	h.reRegistrationContracts(c)
	h.centralContracts(c)
	h.sharedFormContracts(c)
}

func (h Handler) intakeContracts(c app.Contracts) {
	app.Handle[listIntakesInput, result[Intakes]](c, "unit", "admission.intake.read", huma.Operation{
		OperationID: "listIntakes", Method: "GET", Path: "/intakes", Summary: "List the unit's waves", Description: "Newest first, each with its counts." + always + ".", Errors: []int{409},
	}, h.listIntakes)
	app.Handle[WavePath, result[Intake]](c, "unit", "admission.intake.read", huma.Operation{
		OperationID: "getIntake", Method: "GET", Path: "/intakes/{intakeId}", Summary: "Read one wave", Description: "The wave with its counts." + always + ".", Errors: []int{409},
	}, h.getIntake)
	app.Handle[createIntakeInput, result[Intake]](c, "unit", "admission.intake.create", huma.Operation{
		OperationID: "createIntake", Method: "POST", Path: "/intakes", Summary: "Prepare a wave", DefaultStatus: 201, RequestBody: body("The wave."),
		Description: "Saves a draft that a principal opens." + always + ", intake-year-ended, intake-score-forbidden, idempotency-key-reused.", Errors: []int{409},
	}, h.createIntake)
	app.Handle[updateIntakeInput, result[Intake]](c, "unit", "admission.intake.update", huma.Operation{
		OperationID: "updateIntake", Method: "PATCH", Path: "/intakes/{intakeId}", Summary: "Change a draft wave", RequestBody: body("The whole wave."),
		Description: "Replaces a draft. An open wave does not change." + always + changed + ", intake-state, intake-year-ended, intake-score-forbidden.", Errors: []int{409, 412, 428},
	}, h.updateIntake)
	app.Handle[moveIntakeInput, result[Intake]](c, "unit", "admission.intake.publish", huma.Operation{
		OperationID: "openIntake", Method: "POST", Path: "/intakes/{intakeId}/open", Summary: "Open a wave for registration",
		Description: "Fixes the seats, the order and the documents." + always + changed + ", same-person-refused, intake-state, intake-closed-day, intake-year-ended, intake-score-forbidden.", Errors: []int{409, 412, 428},
	}, h.openIntake)
	app.Handle[moveIntakeInput, result[Intake]](c, "unit", "admission.intake.publish", huma.Operation{
		OperationID: "closeIntake", Method: "POST", Path: "/intakes/{intakeId}/close", Summary: "Close registration of a wave",
		Description: "Offers and reserves carry on." + always + changed + ", intake-state.", Errors: []int{409, 412, 428},
	}, h.closeIntake)
	app.Handle[moveSeatsInput, result[Intake]](c, "unit", "admission.intake.publish", huma.Operation{
		OperationID: "moveSeats", Method: "POST", Path: "/intakes/{intakeId}/seats", Summary: "Move free seats to another track", DefaultStatus: 200, RequestBody: body("The other track, the seats and the reason."),
		Description: "Changes both tracks together. A proposal that waits for either of them is stale after it." + always + changed + ", intake-state, no-seat-to-move.", Errors: []int{409, 412, 428},
	}, h.moveSeats)
}

func (h Handler) applicationContracts(c app.Contracts) {
	app.Handle[listApplicationsInput, result[ApplicationPage]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "listApplications", Method: "GET", Path: "/intakes/{intakeId}/applications", Summary: "List the applications of a wave", Description: "By number. The read is audited." + always + ".", Errors: []int{409},
	}, h.listApplications)
	app.Handle[createApplicationInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "createApplication", Method: "POST", Path: "/intakes/{intakeId}/applications", Summary: "Register a child", DefaultStatus: 201, RequestBody: body("The child, the guardian and what the office saw."),
		Description: "Gives the next number of the wave." + always + ", intake-state, intake-closed-day, application-duplicate, idempotency-key-reused.", Errors: []int{409},
	}, h.createApplication)
	app.Handle[ApplicationPath, result[Application]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "getApplication", Method: "GET", Path: "/applications/{applicationId}", Summary: "Read one application", Description: "With the guardian's phone and every change. The read is audited." + always + ".", Errors: []int{409},
	}, h.getApplication)
	app.Handle[updateApplicationInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "updateApplication", Method: "PATCH", Path: "/applications/{applicationId}", Summary: "Correct an application", RequestBody: body("The whole form."),
		Description: "Replaces the details, the originals seen and the score before the decision." + always + changed + ", application-state, application-duplicate.", Errors: []int{409, 412, 428},
	}, h.updateApplication)
	app.Handle[moveApplicationInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "acceptApplication", Method: "POST", Path: "/applications/{applicationId}/accept", Summary: "Record that the family re-registered",
		Description: "Holds the offered seat." + always + changed + ", application-state, offer-expired.", Errors: []int{409, 412, 428},
	}, h.acceptApplication)
	app.Handle[endApplicationInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "withdrawApplication", Method: "POST", Path: "/applications/{applicationId}/withdraw", Summary: "Record that the family withdrew", RequestBody: body("Why."),
		Description: "Frees the seat." + always + changed + ", application-state.", Errors: []int{409, 412, 428},
	}, h.withdrawApplication)
	app.Handle[endApplicationInput, result[Application]](c, "unit", "admission.ranking.publish", huma.Operation{
		OperationID: "declineApplication", Method: "POST", Path: "/applications/{applicationId}/decline", Summary: "Turn down an application", RequestBody: body("Why."),
		Description: "Leaves it out of the decision." + always + changed + ", application-state.", Errors: []int{409, 412, 428},
	}, h.declineApplication)
	app.Handle[enrolInput, result[AdmittedResult]](c, "unit", "admission.application.convert", huma.Operation{
		OperationID: "enrolApplications", Method: "POST", Path: "/intakes/{intakeId}/enrolments", Summary: "Make students of accepted applications", RequestBody: body("Which applications."),
		Description: "Each application stands on its own: one that people refuses stays accepted, with the reason." + always + changed + ", application-state.", Errors: []int{409, 412, 428},
	}, h.enrolApplications)
}

func (h Handler) selectionContracts(c app.Contracts) {
	app.Handle[WavePath, result[Selection]](c, "unit", "admission.ranking.read", huma.Operation{
		OperationID: "getSelection", Method: "GET", Path: "/intakes/{intakeId}/selection", Summary: "Read the latest proposal of a wave", Description: "With every application it ranks. The read is audited." + always + ".", Errors: []int{409},
	}, h.getSelection)
	app.Handle[proposeInput, result[Intake]](c, "unit", "admission.ranking.preview", huma.Operation{
		OperationID: "proposeSelection", Method: "POST", Path: "/intakes/{intakeId}/selection", Summary: "Propose the decision of a wave", RequestBody: body("The last day to re-register, and the order of equal ranks."),
		Description: "Ranks the applications that are ready. Reserves of earlier decisions stay ahead." + always + changed + ", intake-state, selection-early, selection-waiting, selection-empty, selection-tie.", Errors: []int{409, 412, 428},
	}, h.proposeSelection)
	app.Handle[moveIntakeInput, result[Intake]](c, "unit", "admission.ranking.publish", huma.Operation{
		OperationID: "approveSelection", Method: "POST", Path: "/intakes/{intakeId}/selection/approve", Summary: "Approve the proposal of a wave",
		Description: "Offers the seats and fixes the reserve order. If-Match is the version of the proposal." + always + changed + ", same-person-refused, selection-stale, offer-expired.", Errors: []int{409, 412, 428},
	}, h.approveSelection)
	app.Handle[rejectInput, result[Intake]](c, "unit", "admission.ranking.publish", huma.Operation{
		OperationID: "rejectSelection", Method: "POST", Path: "/intakes/{intakeId}/selection/reject", Summary: "Turn down the proposal of a wave", RequestBody: body("Why."),
		Description: "The applications stay as they were. If-Match is the version of the proposal." + always + changed + ", same-person-refused, selection-stale.", Errors: []int{409, 412, 428},
	}, h.rejectSelection)
	app.Handle[offerInput, result[OfferResult]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "offerNextReserve", Method: "POST", Path: "/intakes/{intakeId}/offers", Summary: "Offer a free seat to the next reserve", RequestBody: body("The last day to re-register."),
		Description: "In the order the principal approved." + always + changed + ", no-free-seat, no-reserve.", Errors: []int{409, 412, 428},
	}, h.offerNextReserve)
}
