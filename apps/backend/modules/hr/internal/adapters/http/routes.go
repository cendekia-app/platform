// Package http binds staff records and leave to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
)

// Handler serves staff records and leave. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type StaffPath struct {
	ID value.ID `path:"staffId" format:"uuid" maxLength:"36" doc:"Staff ID."`
}

type ContractPath struct {
	ID value.ID `path:"contractId" format:"uuid" maxLength:"36" doc:"Contract ID."`
}

type LeavePath struct {
	ID value.ID `path:"leaveId" format:"uuid" maxLength:"36" doc:"Leave ID."`
}

type (
	saveEmploymentInput struct {
		StaffPath
		app.ReadVersion
		Body EmploymentForm
	}
	addContractInput struct {
		app.OnceKey
		Body NewStaffContract
	}
	saveContractInput struct {
		ContractPath
		app.ReadVersion
		Body StaffContractForm
	}
	endContractInput struct {
		ContractPath
		app.ReadVersion
		Body StaffContractEnd
	}
	listLeavesInput struct {
		State  string   `query:"state" enum:"requested,approved,declined,revoked,withdrawn" doc:"Absent for all."`
		Limit  int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
		Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	measureInput struct {
		StartsOn value.Date `query:"startsOn" required:"true" format:"date" maxLength:"10" doc:"First day away."`
		EndsOn   value.Date `query:"endsOn" required:"true" format:"date" maxLength:"10" doc:"Last day away."`
	}
	askLeaveInput struct {
		app.OnceKey
		Body StaffLeaveForm
	}
	decideLeaveInput struct {
		LeavePath
		app.ReadVersion
		Body StaffLeaveDecision
	}
	withdrawLeaveInput struct {
		LeavePath
		app.ReadVersion
	}
	saveLeaveRulesInput struct {
		app.ReadVersion
		Body StaffLeaveRulesForm
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "hr", Title: "Cendekia HR API", Description: "Staff records, contracts and leave.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "hr", Description: "Staff records and leave."}}, Contracts: h.contracts}
}

const (
	reads       = "Problems: hr-off, hr-unavailable"
	changes     = reads + ", version-conflict"
	paperRules  = "hr-contract-too-long, hr-contract-overlap"
	oneEmployee = "/employees/{staffId}"
	oneContract = "/contracts/{contractId}"
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.employeeContracts(c)
	h.credentialContracts(c)
	h.leaveContracts(c)
	h.leaveRuleContracts(c)
}

func (h Handler) employeeContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[EmployeeList]](c, "unit", "hr.employee.read", huma.Operation{
		OperationID: "listEmployees", Method: "GET", Path: "/employees", Summary: "List staff with their terms of employment", Description: "Who has a position today, by name, also without a record. " + reads + ".",
	}, h.listEmployees)
	app.Handle[StaffPath, app.PrivateBody[Employee]](c, "unit", "hr.employee.read", huma.Operation{
		OperationID: "getEmployee", Method: "GET", Path: oneEmployee, Summary: "Read one person's record and contracts", Description: "The read is audited. " + reads + ".",
	}, h.getEmployee)
	app.Handle[saveEmploymentInput, app.PrivateBody[Employee]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "saveEmployment", Method: "PUT", Path: oneEmployee, Summary: "Save the terms of employment", RequestBody: form("The whole record."),
		Description: "A record that nobody filled in is at version 1. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveEmployment)
	app.Handle[addContractInput, app.CreatedBody[Employee]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "createStaffContract", Method: "POST", Path: "/contracts", Summary: "Record a contract or a decree", DefaultStatus: 201, RequestBody: form("The paper."),
		Description: reads + ", " + paperRules + ", idempotency-key-reused.", Errors: []int{404, 409},
	}, h.addContract)
	app.Handle[saveContractInput, app.PrivateBody[Employee]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "updateStaffContract", Method: "PUT", Path: oneContract, Summary: "Correct a contract or a decree", RequestBody: form("The whole paper."),
		Description: "Whose it is stays. " + changes + ", hr-contract-ended, " + paperRules + ".", Errors: []int{409, 412, 428},
	}, h.saveContract)
	app.Handle[endContractInput, app.PrivateBody[Employee]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "endStaffContract", Method: "POST", Path: oneContract + "/end", Summary: "End a contract early", RequestBody: form("The last day and why."),
		Description: "The access of the person does not change. " + changes + ", hr-contract-ended.", Errors: []int{409, 412, 428},
	}, h.endContract)
}

func (h Handler) leaveContracts(c app.Contracts) {
	app.Handle[listLeavesInput, app.PrivateBody[StaffLeavePage]](c, "unit", "hr.leave.read", huma.Operation{
		OperationID: "listStaffLeaves", Method: "GET", Path: "/leaves", Summary: "List leave", Description: "The latest request first: everybody's for the office and the principal, else the caller's own. The read is audited. " + reads + ", hr-no-staff-record.", Errors: []int{409},
	}, h.listLeaves)
	app.Handle[struct{}, app.PrivateBody[OwnStaffLeave]](c, "unit", "hr.leave.read", huma.Operation{
		OperationID: "getMyLeave", Method: "GET", Path: "/my-leave", Summary: "Read the caller's own leave", Description: "Their requests of this year and last year, and what is left. " + reads + ", hr-no-staff-record.", Errors: []int{409},
	}, h.myLeave)
	app.Handle[measureInput, app.PrivateBody[StaffLeaveDays]](c, "unit", "hr.leave.read", huma.Operation{
		OperationID: "measureLeave", Method: "GET", Path: "/leave-days", Summary: "Count the days of a leave", Description: "The days on which the school is open. " + reads + ".",
	}, h.measureLeave)
	app.Handle[askLeaveInput, app.CreatedBody[StaffLeave]](c, "unit", "hr.leave.create", huma.Operation{
		OperationID: "createStaffLeave", Method: "POST", Path: "/leaves", Summary: "Ask for leave", DefaultStatus: 201, RequestBody: form("The leave, for the caller or for somebody the office names."),
		Description: reads + ", hr-no-staff-record, hr-not-yours, hr-leave-overlap, hr-allowance, hr-no-open-day, idempotency-key-reused.", Errors: []int{404, 409},
	}, h.askLeave)
	app.Handle[decideLeaveInput, app.PrivateBody[StaffLeave]](c, "unit", "hr.leave.approve", huma.Operation{
		OperationID: "decideStaffLeave", Method: "POST", Path: "/leaves/{leaveId}/decision", Summary: "Approve, decline or revoke leave", RequestBody: form("The decision."),
		Description: "Never on one's own leave. The operator records what the foundation decided on leave of the principal. " + changes + ", hr-own-leave, hr-not-yours, hr-decided.", Errors: []int{409, 412, 428},
	}, h.decideLeave)
	app.Handle[withdrawLeaveInput, app.PrivateBody[StaffLeave]](c, "unit", "hr.leave.create", huma.Operation{
		OperationID: "withdrawStaffLeave", Method: "POST", Path: "/leaves/{leaveId}/withdrawal", Summary: "Take a request back",
		Description: "By the person or who recorded it, before a decision. " + changes + ", hr-decided.", Errors: []int{409, 412, 428},
	}, h.withdrawLeave)
}

func (h Handler) leaveRuleContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[StaffLeaveRules]](c, "unit", "hr.leave.read", huma.Operation{
		OperationID: "getLeaveRules", Method: "GET", Path: "/leave-rules", Summary: "Read the leave rules", Description: reads + ".",
	}, h.getLeaveRules)
	app.Handle[saveLeaveRulesInput, app.PrivateBody[StaffLeaveRules]](c, "unit", "hr.leave_rule.update", huma.Operation{
		OperationID: "saveLeaveRules", Method: "PUT", Path: "/leave-rules", Summary: "Save the leave rules", RequestBody: form("How much annual leave there is."),
		Description: "Never less than the law. Leave that stands keeps its days. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveLeaveRules)
}
