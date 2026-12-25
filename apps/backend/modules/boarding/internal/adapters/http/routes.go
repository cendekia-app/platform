// Package http binds life in the dormitories to requests of staff and families.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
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
	LeavePath struct {
		ID value.ID `path:"leaveId" format:"uuid" maxLength:"36" doc:"Leave ID."`
	}

	createDormitoryInput struct{ Body DormitoryForm }
	updateDormitoryInput struct {
		ID value.ID `path:"dormitoryId" format:"uuid" maxLength:"36" doc:"Dormitory ID."`
		app.ReadVersion
		Body DormitoryChange
	}
	roomInput struct {
		StudentPath
		Body ResidentRoomForm
	}
	leaveInput struct {
		app.OnceKey
		Body LeaveForm
	}
	decisionInput struct {
		LeavePath
		Body LeaveDecision
	}
	departureInput struct {
		LeavePath
		Body LeaveDeparture
	}
	HolidayPath struct {
		ID value.ID `path:"holidayId" format:"uuid" maxLength:"36" doc:"Holiday ID."`
	}
	createHolidayInput struct{ Body HolidayForm }
	updateHolidayInput struct {
		HolidayPath
		app.ReadVersion
		Body HolidayChange
	}
	homewardInput struct {
		HolidayPath
		app.OnceKey
		Body HolidayDepartureForm
	}
	holidayPupilsInput struct {
		HolidayPath
		Body HolidayPupilsForm
	}
	pickupInput struct {
		HolidayPath
		Body LeaveCompanyForm
	}
	keepersInput struct{ Body HealthKeepersForm }
	noteInput    struct {
		StudentPath
		app.StartVersion
		Body HealthNoteForm
	}
	visitInput struct {
		app.OnceKey
		Body HealthVisitForm
	}
	voidInput struct {
		ID   value.ID `path:"visitId" format:"uuid" maxLength:"36" doc:"Visit ID."`
		Body HealthVoidForm
	}
	childLeaveInput struct {
		app.OnceKey
		Body LeavePlan
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "boarding", Title: "Cendekia Boarding API", Description: "Dormitories, leave and the health post.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "boarding", Description: "Life in the dormitories."}}, Contracts: h.contracts}
}

const (
	always = " Problems: boarding-off, boarding-unavailable"
	post   = always + ", health-keepers-only"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.dormitoryContracts(c)
	h.leaveContracts(c)
	h.stepContracts(c)
	h.holidayContracts(c)
	h.keeperContracts(c)
	h.healthContracts(c)
	h.familyContracts(c)
}

func (h Handler) dormitoryContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[Dormitories]](c, "unit", application.ReadDormitory, huma.Operation{
		OperationID: "listDormitories", Method: "GET", Path: "/dormitories", Summary: "List the dormitories with who is where",
		Description: "All of them for the office and the principal, their own for a caretaker. The read is audited." + always + ".",
	}, h.dormitories)
	app.Handle[createDormitoryInput, app.PrivateBody[DormitorySaved]](c, "unit", application.ManageDormitory, huma.Operation{
		OperationID: "createDormitory", Method: "POST", Path: "/dormitories", Summary: "Add a dormitory", DefaultStatus: 201, RequestBody: body("The caretaker and the rooms."),
		Description: "The name is unique, so a repeated request adds no second one." + always + ", dormitory-name-taken.", Errors: []int{409},
	}, h.createDormitory)
	app.Handle[updateDormitoryInput, app.PrivateBody[DormitorySaved]](c, "unit", application.ManageDormitory, huma.Operation{
		OperationID: "updateDormitory", Method: "PUT", Path: "/dormitories/{dormitoryId}", Summary: "Change or archive a dormitory", RequestBody: body("The whole dormitory. A room that is left out is taken away."),
		Description: "Refused when a resident would lose their bed." + always + ", dormitory-name-taken, room-occupied, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateDormitory)
	app.Handle[roomInput, noContent](c, "unit", application.MoveResident, huma.Operation{
		OperationID: "setResidentRoom", Method: "PUT", Path: "/students/{studentId}/room", Summary: "Give a pupil a bed or take it away", DefaultStatus: 204, RequestBody: body("The room, or none."),
		Description: "An earlier bed is kept with its days." + always + ", room-full, room-other-gender, not-resident, leave-open.", Errors: []int{409},
	}, h.setRoom)
}

func (h Handler) leaveContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ResidentLeaves]](c, "unit", application.ReadLeave, huma.Operation{
		OperationID: "listLeaves", Method: "GET", Path: "/leaves", Summary: "List the leaves of the residents one takes care of", Description: "The read is audited." + always + ".",
	}, h.leaves)
	app.Handle[StudentPath, app.PrivateBody[LeaveOptions]](c, "unit", application.AskLeave, huma.Operation{
		OperationID: "getLeaveOptions", Method: "GET", Path: "/students/{studentId}/leave-options", Summary: "Read which guardians may agree to a leave", Description: "The read is audited." + always + ", not-resident.", Errors: []int{409},
	}, h.leaveOptions)
	app.Handle[leaveInput, app.CreatedBody[LeaveRecord]](c, "unit", application.AskLeave, huma.Operation{
		OperationID: "createLeave", Method: "POST", Path: "/leaves", Summary: "Record a leave a guardian agreed to", DefaultStatus: 201, RequestBody: body("The leave and who agreed."),
		Description: "A trip to a health facility with staff begins at once, without an approval." + always + ", not-resident, leave-open, guardian-not-verified, idempotency-key-reused.", Errors: []int{409},
	}, h.createLeave)
}

func (h Handler) stepContracts(c app.Contracts) {
	app.Handle[decisionInput, noContent](c, "unit", application.DecideLeave, huma.Operation{
		OperationID: "decideLeave", Method: "POST", Path: "/leaves/{leaveId}/decision", Summary: "Approve or refuse a leave", DefaultStatus: 204, RequestBody: body("The decision."),
		Description: "The guardian reads the note." + always + ", leave-moved-on.", Errors: []int{409},
	}, h.decide)
	app.Handle[departureInput, noContent](c, "unit", application.PassGate, huma.Operation{
		OperationID: "recordLeaveDeparture", Method: "POST", Path: "/leaves/{leaveId}/departure", Summary: "Record that a pupil goes", DefaultStatus: 204, RequestBody: body("What staff checked."),
		Description: "Checks the leave and the guardian once more." + always + ", leave-not-allowed, leave-open, leave-moved-on, guardian-not-verified, identity-not-checked.", Errors: []int{409},
	}, h.depart)
	app.Handle[LeavePath, noContent](c, "unit", application.PassGate, huma.Operation{
		OperationID: "recordLeaveReturn", Method: "POST", Path: "/leaves/{leaveId}/return", Summary: "Record that a pupil is back", DefaultStatus: 204,
		Description: "The time of the request counts." + always + ", leave-moved-on.", Errors: []int{409},
	}, h.back)
	app.Handle[LeavePath, noContent](c, "unit", application.CancelLeave, huma.Operation{
		OperationID: "cancelLeave", Method: "POST", Path: "/leaves/{leaveId}/cancel", Summary: "Cancel a leave nobody used", DefaultStatus: 204,
		Description: "Asked and approved leaves only." + always + ", leave-moved-on.", Errors: []int{409},
	}, h.cancel)
}

func (h Handler) holidayContracts(c app.Contracts) {
	app.Handle[createHolidayInput, app.PrivateBody[HolidaySaved]](c, "unit", application.ManageDormitory, huma.Operation{
		OperationID: "createHoliday", Method: "POST", Path: "/holidays", Summary: "Let the residents of dormitories go home", DefaultStatus: 201, RequestBody: body("When and whose residents."),
		Description: "Guardians read it at once. A repeated request adds no second one." + always + ", holiday-exists.", Errors: []int{409},
	}, h.createHoliday)
	app.Handle[updateHolidayInput, app.PrivateBody[HolidaySaved]](c, "unit", application.ManageDormitory, huma.Operation{
		OperationID: "updateHoliday", Method: "PUT", Path: "/holidays/{holidayId}", Summary: "Change a holiday or call it off", RequestBody: body("The whole holiday."),
		Description: "Pupils who are away get the new moment to be back." + always + ", holiday-exists, holiday-in-use, version-conflict.", Errors: []int{409, 412, 428},
	}, h.updateHoliday)
	app.Handle[homewardInput, app.CreatedBody[LeaveRecord]](c, "unit", application.PassGate, huma.Operation{
		OperationID: "recordHolidayDeparture", Method: "POST", Path: "/holidays/{holidayId}/departures", Summary: "Record that a pupil goes home on a holiday", DefaultStatus: 201, RequestBody: body("With whom, and on whose word."),
		Description: "Takes the place of what a guardian named in the portal. To follow that instead, use recordLeaveDeparture." + always + ", not-resident, leave-not-allowed, leave-open, guardian-not-verified, identity-not-checked, idempotency-key-reused.", Errors: []int{409},
	}, h.goHome)
	app.Handle[holidayPupilsInput, noContent](c, "unit", application.PassGate, huma.Operation{
		OperationID: "recordHolidayGroup", Method: "POST", Path: "/holidays/{holidayId}/groups", Summary: "Record that pupils leave together", DefaultStatus: 204, RequestBody: body("The pupils."),
		Description: "All of them or none, and only pupils whose guardian said in the portal that nobody fetches them." + always + ", not-resident, leave-not-allowed, leave-moved-on, guardian-not-verified.", Errors: []int{409},
	}, h.travelTogether)
	app.Handle[holidayPupilsInput, noContent](c, "unit", application.PassGate, huma.Operation{
		OperationID: "recordHolidayReturns", Method: "POST", Path: "/holidays/{holidayId}/returns", Summary: "Record who is back from a holiday", DefaultStatus: 204, RequestBody: body("The pupils."),
		Description: "All of them or none. The time of the request counts." + always + ", leave-moved-on.", Errors: []int{409},
	}, h.homeAgain)
}

func (h Handler) keeperContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[HealthKeepers]](c, "unit", application.ReadKeepers, huma.Operation{
		OperationID: "listHealthKeepers", Method: "GET", Path: "/health/keepers", Summary: "Read who keeps the health post", Description: "Shows no health record." + always + ".",
	}, h.keepers)
	app.Handle[keepersInput, noContent](c, "unit", application.NameKeepers, huma.Operation{
		OperationID: "setHealthKeepers", Method: "PUT", Path: "/health/keepers", Summary: "Name who keeps the health post", DefaultStatus: 204, RequestBody: body("Everybody who keeps it from now on."),
		Description: "Somebody who is left out can open no health record any more." + always + ".",
	}, h.setKeepers)
}

func (h Handler) healthContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[HealthVisits]](c, "unit", application.ReadHealth, huma.Operation{
		OperationID: "listHealthVisits", Method: "GET", Path: "/health/visits", Summary: "List the last visits to the health post", Description: "The read is audited." + post + ".",
	}, h.visits)
	app.Handle[StudentPath, app.PrivateBody[StudentHealth]](c, "unit", application.ReadHealth, huma.Operation{
		OperationID: "getStudentHealth", Method: "GET", Path: "/health/students/{studentId}", Summary: "Read what the health post knows about a pupil", Description: "The read is audited." + post + ", not-resident.", Errors: []int{409},
	}, h.studentHealth)
	app.Handle[noteInput, noContent](c, "unit", application.WriteHealth, huma.Operation{
		OperationID: "setStudentHealthNote", Method: "PUT", Path: "/health/students/{studentId}/note", Summary: "Write down allergies and conditions", DefaultStatus: 204, RequestBody: body("The whole note."),
		Description: "Replaces the note before it." + post + ", not-resident, version-conflict.", Errors: []int{409, 412, 428},
	}, h.setNote)
	app.Handle[visitInput, app.CreatedBody[HealthVisit]](c, "unit", application.WriteHealth, huma.Operation{
		OperationID: "recordHealthVisit", Method: "POST", Path: "/health/visits", Summary: "Record a visit to the health post", DefaultStatus: 201, RequestBody: body("The complaint, the care and the outcome."),
		Description: "The child's guardians can read it." + post + ", not-resident, idempotency-key-reused.", Errors: []int{409},
	}, h.recordVisit)
	app.Handle[voidInput, noContent](c, "unit", application.WriteHealth, huma.Operation{
		OperationID: "voidHealthVisit", Method: "POST", Path: "/health/visits/{visitId}/void", Summary: "Take back a wrong visit", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "Only its writer may. It leaves the portal and stays readable to the post." + post + ", health-voided.", Errors: []int{409},
	}, h.voidVisit)
}

func (h Handler) familyContracts(c app.Contracts) {
	const child = " Problems: child-not-found, boarding-off"
	app.Handle[struct{}, app.PrivateBody[ChildBoarding]](c, app.ChildScope, application.ReadDormitory, huma.Operation{
		OperationID: "getChildBoarding", Method: "GET", Path: "/family/stay", Summary: "Read where one's own child sleeps", Description: "The read is audited." + child + ".",
	}, h.childBed)
	app.Handle[struct{}, app.PrivateBody[ChildLeaves]](c, app.ChildScope, application.ReadLeave, huma.Operation{
		OperationID: "listChildLeaves", Method: "GET", Path: "/family/leaves", Summary: "Read the leaves of one's own child", Description: "Open ones and those of the last 90 days. The read is audited." + child + ".",
	}, h.childLeaves)
	app.Handle[childLeaveInput, app.CreatedBody[ChildLeave]](c, app.ChildScope, application.AskLeave, huma.Operation{
		OperationID: "askChildLeave", Method: "POST", Path: "/family/leaves", Summary: "Ask for a leave for one's own child", DefaultStatus: 201, RequestBody: body("The leave."),
		Description: "The caretaker decides." + child + ", not-resident, leave-open, idempotency-key-reused.", Errors: []int{409},
	}, h.askChildLeave)
	app.Handle[pickupInput, noContent](c, app.ChildScope, application.AskLeave, huma.Operation{
		OperationID: "setChildPickup", Method: "PUT", Path: "/family/holidays/{holidayId}/pickup", Summary: "Say who fetches one's own child for a holiday", DefaultStatus: 204, RequestBody: body("Who goes along."),
		Description: "Replaces what was said before, by whichever guardian. Needs no approval." + child + ", leave-moved-on.", Errors: []int{409},
	}, h.setPickup)
	app.Handle[LeavePath, noContent](c, app.ChildScope, application.CancelLeave, huma.Operation{
		OperationID: "cancelChildLeave", Method: "POST", Path: "/family/leaves/{leaveId}/cancel", Summary: "Cancel a leave of one's own child", DefaultStatus: 204,
		Description: "Asked and approved leaves only, whoever asked." + child + ", leave-moved-on.", Errors: []int{409},
	}, h.cancelChildLeave)
	app.Handle[struct{}, app.PrivateBody[ChildHealthVisits]](c, app.ChildScope, application.ReadHealth, huma.Operation{
		OperationID: "listChildHealthVisits", Method: "GET", Path: "/family/health-visits", Summary: "Read the health visits of one's own child", Description: "Of the last 90 days, voided ones left out. The read is audited." + child + ".",
	}, h.childVisits)
}
