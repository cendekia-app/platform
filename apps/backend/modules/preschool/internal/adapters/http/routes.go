// Package http binds a kindergarten's day to requests of staff and guardians.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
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
	ClassPath struct {
		ID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
	}
	StudentPath struct {
		ID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Student ID."`
	}
	PermitPath struct {
		ID value.ID `path:"permitId" format:"uuid" maxLength:"36" doc:"Permit ID."`
	}
	ObservationPath struct {
		ID value.ID `path:"observationId" format:"uuid" maxLength:"36" doc:"Observation ID."`
	}
	Semester struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
	}

	gateInput struct {
		ClassPath
		Day value.Date `query:"day" format:"date" maxLength:"10" doc:"Default today."`
	}
	arrivalInput struct {
		app.OnceKey
		Body ArrivalForm
	}
	pickupInput struct {
		app.OnceKey
		Body PickupForm
	}
	voidInput struct {
		ID   value.ID `path:"recordId" format:"uuid" maxLength:"36" doc:"Gate record ID."`
		Body GateVoidForm
	}
	permitInput struct {
		StudentPath
		app.OnceKey
		Body CollectorPermitForm
	}
	childPermitInput struct {
		app.OnceKey
		Body PermitDays
	}
	diaryInput struct {
		ClassPath
		Day value.Date `query:"day" required:"true" format:"date" maxLength:"10" doc:"Up to 7 days back."`
		app.StartVersion
		Body ClassDiaryForm
	}
	classObservationsInput struct {
		ClassPath
		Semester
	}
	studentObservationsInput struct {
		StudentPath
		Semester
	}
	observeInput struct {
		app.OnceKey
		Body ObservationForm
	}
	reviseInput struct {
		ObservationPath
		app.ReadVersion
		Body ObservationText
	}
	discardInput struct {
		ObservationPath
		app.ReadVersion
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "preschool", Title: "Cendekia Preschool API", Description: "Pickup, daily notes and observations of a kindergarten.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "preschool", Description: "A kindergarten's day."}}, Contracts: h.contracts}
}

const (
	always = " Problems: preschool-off, preschool-unavailable"
	stale  = ", version-conflict"
)

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.gateContracts(c)
	h.collectorContracts(c)
	h.diaryContracts(c)
	h.observationContracts(c)
	h.familyContracts(c)
}

func (h Handler) gateContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PreschoolClasses]](c, "unit", application.ReadGate, huma.Operation{
		OperationID: "listPreschoolClasses", Method: "GET", Path: "/classes", Summary: "List the classes the caller may open", Description: "None between school years." + always + ".",
	}, h.classes)
	app.Handle[gateInput, app.PrivateBody[ClassGate]](c, "unit", application.ReadGate, huma.Operation{
		OperationID: "getClassGate", Method: "GET", Path: "/class-groups/{classGroupId}/gate", Summary: "Read who arrived and who left", Description: "The read is audited." + always + ".",
	}, h.gate)
	app.Handle[arrivalInput, noContent](c, "unit", application.RecordGate, huma.Operation{
		OperationID: "recordArrivals", Method: "POST", Path: "/arrivals", Summary: "Record that children arrived", DefaultStatus: 204, RequestBody: body("The children."),
		Description: "A child who already has an arrival today keeps it, so repeating the request changes nothing." + always + ".",
	}, h.arrive)
	app.Handle[pickupInput, app.CreatedBody[GateRecord]](c, "unit", application.RecordGate, huma.Operation{
		OperationID: "recordPickup", Method: "POST", Path: "/pickups", Summary: "Hand a child to somebody who may collect them", DefaultStatus: 201, RequestBody: body("The child and one collector."),
		Description: "Checked again at this moment; anybody who is not on the list is refused." + always + ", collector-not-allowed, identity-not-checked, gate-already-recorded, idempotency-key-reused.", Errors: []int{409},
	}, h.pickup)
	app.Handle[voidInput, noContent](c, "unit", application.VoidGate, huma.Operation{
		OperationID: "voidGateRecord", Method: "POST", Path: "/gate-records/{recordId}/void", Summary: "Take back a wrong record of today", DefaultStatus: 204, RequestBody: body("The reason."),
		Description: "The record stays readable." + always + ", gate-record-closed.", Errors: []int{409},
	}, h.void)
}

func (h Handler) collectorContracts(c app.Contracts) {
	app.Handle[StudentPath, app.PrivateBody[StudentCollectors]](c, "unit", application.ReadCollectors, huma.Operation{
		OperationID: "listCollectors", Method: "GET", Path: "/students/{studentId}/collectors", Summary: "Read who may collect a child today", Description: "The read is audited." + always + ".",
	}, h.collectors)
	app.Handle[permitInput, app.CreatedBody[CollectorPermit]](c, "unit", application.GivePermit, huma.Operation{
		OperationID: "createCollectorPermit", Method: "POST", Path: "/students/{studentId}/collector-permits", Summary: "Name a collector on a guardian's word", DefaultStatus: 201, RequestBody: body("The collector and who said so."),
		Description: "Only on the word of a guardian the school verified." + always + ", collector-limit, idempotency-key-reused.", Errors: []int{409},
	}, h.givePermit)
	app.Handle[PermitPath, noContent](c, "unit", application.WithdrawPermit, huma.Operation{
		OperationID: "withdrawCollectorPermit", Method: "POST", Path: "/collector-permits/{permitId}/withdraw", Summary: "Stop a collector", DefaultStatus: 204,
		Description: "From this moment on. Repeating it changes nothing." + always + ".", Errors: []int{409},
	}, h.withdrawPermit)
}

func (h Handler) diaryContracts(c app.Contracts) {
	const path = "/class-groups/{classGroupId}/diary"
	app.Handle[gateInput, app.PrivateBody[ClassDiary]](c, "unit", application.ReadDiary, huma.Operation{
		OperationID: "getClassDiary", Method: "GET", Path: path, Summary: "Read the day of a class", Description: "Version 0 when nobody has written it. The read is audited." + always + ".",
	}, h.diary)
	app.Handle[diaryInput, app.PrivateBody[ClassDiary]](c, "unit", application.WriteDiary, huma.Operation{
		OperationID: "saveClassDiary", Method: "PUT", Path: path, Summary: "Write the day of a class", RequestBody: body("The whole day; a child without a note loses the one they had."),
		Description: "A draft until it is sent; after that guardians see each change at once." + always + ", preschool-day-closed" + stale + ".", Errors: []int{409, 412, 428},
	}, h.saveDiary)
}

func (h Handler) observationContracts(c app.Contracts) {
	const one = "/observations/{observationId}"
	app.Handle[classObservationsInput, app.PrivateBody[ClassObservations]](c, "unit", application.ReadObservations, huma.Operation{
		OperationID: "getClassObservations", Method: "GET", Path: "/class-groups/{classGroupId}/observations", Summary: "Read how often each child was observed", Description: "Per aspect, in one semester. The read is audited." + always + ".",
	}, h.classObservations)
	app.Handle[studentObservationsInput, app.PrivateBody[StudentObservations]](c, "unit", application.ReadObservations, huma.Operation{
		OperationID: "listStudentObservations", Method: "GET", Path: "/students/{studentId}/observations", Summary: "Read the observations of a child", Description: "Of one semester. The read is audited." + always + ".",
	}, h.studentObservations)
	app.Handle[observeInput, app.CreatedBody[Observation]](c, "unit", application.WriteObservation, huma.Operation{
		OperationID: "createObservation", Method: "POST", Path: "/observations", Summary: "Record an observation", DefaultStatus: 201, RequestBody: body("What was seen."),
		Description: "By the homeroom teacher of the child." + always + ", preschool-no-staff-record, idempotency-key-reused.", Errors: []int{409},
	}, h.observe)
	app.Handle[reviseInput, app.PrivateBody[Observation]](c, "unit", application.WriteObservation, huma.Operation{
		OperationID: "updateObservation", Method: "PUT", Path: one, Summary: "Change an observation", RequestBody: body("The whole text."),
		Description: "Only the caller's own." + always + ", preschool-no-staff-record" + stale + ".", Errors: []int{409, 412, 428},
	}, h.revise)
	app.Handle[discardInput, noContent](c, "unit", application.WriteObservation, huma.Operation{
		OperationID: "discardObservation", Method: "POST", Path: one + "/discard", Summary: "Discard an observation", DefaultStatus: 204,
		Description: "Only the caller's own. It leaves every list." + always + ", preschool-no-staff-record" + stale + ".", Errors: []int{409, 412, 428},
	}, h.discard)
}

func (h Handler) familyContracts(c app.Contracts) {
	const child = " Problems: child-not-found, preschool-off"
	app.Handle[struct{}, app.PrivateBody[ChildPickup]](c, app.ChildScope, application.ReadCollectors, huma.Operation{
		OperationID: "getChildPickup", Method: "GET", Path: "/family/pickup", Summary: "Read who collected one's own child and who may", Description: "The read is audited." + child + ".",
	}, h.childPickup)
	app.Handle[childPermitInput, app.CreatedBody[ChildCollector]](c, app.ChildScope, application.GivePermit, huma.Operation{
		OperationID: "createChildCollector", Method: "POST", Path: "/family/collector-permits", Summary: "Let somebody collect one's own child", DefaultStatus: 201, RequestBody: body("The collector and the days."),
		Description: "The school compares them with an identity card." + child + ", collector-limit, idempotency-key-reused.", Errors: []int{409},
	}, h.giveChildPermit)
	app.Handle[PermitPath, noContent](c, app.ChildScope, application.WithdrawPermit, huma.Operation{
		OperationID: "withdrawChildCollector", Method: "POST", Path: "/family/collector-permits/{permitId}/withdraw", Summary: "Stop somebody from collecting one's own child", DefaultStatus: 204,
		Description: "Whoever named them. Repeating it changes nothing." + child + ".", Errors: []int{404, 409},
	}, h.withdrawChildPermit)
	app.Handle[struct{}, app.PrivateBody[ChildDiary]](c, app.ChildScope, application.ReadDiary, huma.Operation{
		OperationID: "listChildDiary", Method: "GET", Path: "/family/diary", Summary: "Read the days of one's own child", Description: "Only days the teacher sent, from the last 30 days. The read is audited." + child + ".",
	}, h.childDiary)
}
