// Package http binds pay setup, monthly runs and payslips to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
)

// Handler serves payroll. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type StaffPath struct {
	Staff value.ID `path:"staffId" format:"uuid" maxLength:"36" doc:"Staff ID."`
}

type RunPath struct {
	Run value.ID `path:"runId" format:"uuid" maxLength:"36" doc:"Run ID."`
}

type (
	addComponentInput struct {
		app.OnceKey
		Body NewPayComponent
	}
	saveComponentInput struct {
		ID value.ID `path:"componentId" format:"uuid" maxLength:"36" doc:"Component ID."`
		app.ReadVersion
		Body PayComponentForm
	}
	saveSetupInput struct {
		StaffPath
		app.ReadVersion
		Body PaySetupForm
	}
	saveRatesInput struct {
		Month string `path:"month" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" maxLength:"7" doc:"The first month these rates count, such as 2027-01."`
		app.ReadVersion
		Body SchoolPayRatesForm
	}
	addRunInput struct {
		app.OnceKey
		Body NewPayRun
	}
	runInput struct {
		RunPath
		app.ReadVersion
	}
	saveSlipInput struct {
		RunPath
		StaffPath
		app.ReadVersion
		Body PaySlipForm
	}
	decideRunInput struct {
		RunPath
		app.ReadVersion
		Body PayRunDecision
	}
	payRunInput struct {
		RunPath
		app.ReadVersion
		Body PayRunPayment
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "payroll", Title: "Cendekia Payroll API", Description: "How staff are paid, monthly runs and payslips.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "payroll", Description: "Pay setup, runs and payslips."}}, Contracts: h.contracts}
}

const (
	reads   = "Problems: payroll-off, payroll-unavailable"
	changes = reads + ", version-conflict"
	rates   = "payroll-rate-missing"
	closed  = "payroll-run-closed"
	oneRun  = "/runs/{runId}"
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.setupContracts(c)
	h.rateContracts(c)
	h.runContracts(c)
	h.stepContracts(c)
}

func (h Handler) setupContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PayComponentList]](c, "unit", "payroll.setup.read", huma.Operation{
		OperationID: "listPayComponents", Method: "GET", Path: "/components", Summary: "List pay components", Description: "Those in use first. " + reads + ".",
	}, h.listComponents)
	app.Handle[addComponentInput, app.CreatedBody[PayComponent]](c, "unit", "payroll.setup.update", huma.Operation{
		OperationID: "createPayComponent", Method: "POST", Path: "/components", Summary: "Add a pay component", DefaultStatus: 201, RequestBody: form("The component."),
		Description: reads + ", payroll-component-exists, idempotency-key-reused.", Errors: []int{409},
	}, h.addComponent)
	app.Handle[saveComponentInput, app.PrivateBody[PayComponent]](c, "unit", "payroll.setup.update", huma.Operation{
		OperationID: "updatePayComponent", Method: "PUT", Path: "/components/{componentId}", Summary: "Rename a pay component or stop using it", RequestBody: form("The component. Its kind stays."),
		Description: "Slips that exist do not change. " + changes + ", payroll-component-exists.", Errors: []int{409, 412, 428},
	}, h.saveComponent)
	app.Handle[struct{}, app.PrivateBody[PaySetupList]](c, "unit", "payroll.setup.read", huma.Operation{
		OperationID: "listPaySetups", Method: "GET", Path: "/staff", Summary: "List staff with how they are paid", Description: "Who works here today, by name, also without a setup. The read is audited. " + reads + ".",
	}, h.listSetups)
	app.Handle[StaffPath, app.PrivateBody[PaySetup]](c, "unit", "payroll.setup.read", huma.Operation{
		OperationID: "getPaySetup", Method: "GET", Path: "/staff/{staffId}", Summary: "Read how one person is paid", Description: "The read is audited. " + reads + ".",
	}, h.getSetup)
	app.Handle[saveSetupInput, app.PrivateBody[PaySetup]](c, "unit", "payroll.setup.update", huma.Operation{
		OperationID: "savePaySetup", Method: "PUT", Path: "/staff/{staffId}", Summary: "Save how one person is paid", RequestBody: form("The whole setup."),
		Description: "A setup that nobody filled in is at version 1. Slips that exist do not change. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveSetup)
}

func (h Handler) rateContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PayRates]](c, "unit", "payroll.setup.read", huma.Operation{
		OperationID: "getPayRates", Method: "GET", Path: "/rates", Summary: "Read the rates of tax and BPJS", Description: "National rates with their legal source, and what the school entered. " + reads + ".",
	}, h.getRates)
	app.Handle[saveRatesInput, app.PrivateBody[PayRates]](c, "unit", "payroll.setup.update", huma.Operation{
		OperationID: "savePayRates", Method: "PUT", Path: "/rates/{month}", Summary: "Save the rates of the school from a month on", RequestBody: form("What BPJS and the region set."),
		Description: "A month nobody filled in is at version 1. Slips that exist do not change. " + changes + ", payroll-month-range.", Errors: []int{409, 412, 428},
	}, h.saveRates)
}

func (h Handler) runContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[PayRunList]](c, "unit", "payroll.run.read", huma.Operation{
		OperationID: "listPayRuns", Method: "GET", Path: "/runs", Summary: "List the months", Description: "The latest first, with totals. " + reads + ".",
	}, h.listRuns)
	app.Handle[addRunInput, app.CreatedBody[PayRun]](c, "unit", "payroll.run.update", huma.Operation{
		OperationID: "createPayRun", Method: "POST", Path: "/runs", Summary: "Open a month", DefaultStatus: 201, RequestBody: form("The month."),
		Description: "Makes a slip for everybody with a setup who worked here in that month. " + reads + ", payroll-month-exists, payroll-month-order, payroll-month-range, " + rates + ", idempotency-key-reused.", Errors: []int{409},
	}, h.addRun)
	app.Handle[RunPath, app.PrivateBody[PayRun]](c, "unit", "payroll.run.read", huma.Operation{
		OperationID: "getPayRun", Method: "GET", Path: oneRun, Summary: "Read a month with every slip", Description: "The read is audited. " + reads + ".",
	}, h.getRun)
	app.Handle[runInput, app.PrivateBody[PayRun]](c, "unit", "payroll.run.update", huma.Operation{
		OperationID: "rebuildPayRun", Method: "POST", Path: oneRun + "/rebuild", Summary: "Calculate a draft again from the setups",
		Description: "Changes made on slips are lost. " + changes + ", " + closed + ", " + rates + ".", Errors: []int{409, 412, 428},
	}, h.rebuildRun)
	app.Handle[saveSlipInput, app.PrivateBody[PayRun]](c, "unit", "payroll.run.update", huma.Operation{
		OperationID: "savePaySlip", Method: "PUT", Path: oneRun + "/slips/{staffId}", Summary: "Change one slip of a draft", RequestBody: form("All lines of the slip."),
		Description: "The version is that of the run. " + changes + ", " + closed + ", " + rates + ".", Errors: []int{409, 412, 428},
	}, h.saveSlip)
	app.Handle[struct{}, app.PrivateBody[OwnPayslips]](c, "unit", "payroll.payslip.read", huma.Operation{
		OperationID: "listMyPayslips", Method: "GET", Path: "/my-payslips", Summary: "Read the caller's own payslips", Description: "Of paid months, the latest first. " + reads + ", payroll-no-staff-record.", Errors: []int{409},
	}, h.myPayslips)
}

func (h Handler) stepContracts(c app.Contracts) {
	app.Handle[runInput, app.PrivateBody[PayRun]](c, "unit", "payroll.run.update", huma.Operation{
		OperationID: "submitPayRun", Method: "POST", Path: oneRun + "/submission", Summary: "Hand a draft to the approver",
		Description: changes + ", " + closed + ", payroll-net-negative, payroll-nobody.", Errors: []int{409, 412, 428},
	}, h.submitRun)
	app.Handle[decideRunInput, app.PrivateBody[PayRun]](c, "unit", "payroll.run.approve", huma.Operation{
		OperationID: "decidePayRun", Method: "POST", Path: oneRun + "/decision", Summary: "Approve, return or void a run", RequestBody: form("The decision."),
		Description: "Never by who prepared or submitted it. Void takes back an approval before payment. " + changes + ", payroll-own-run, " + closed + ", payroll-month-order.", Errors: []int{409, 412, 428},
	}, h.decideRun)
	app.Handle[payRunInput, app.PrivateBody[PayRun]](c, "unit", "payroll.run.update", huma.Operation{
		OperationID: "payPayRun", Method: "POST", Path: oneRun + "/payment", Summary: "Record that a run was paid", RequestBody: form("The day."),
		Description: "Everybody on the run can read their payslip from then on. " + changes + ", " + closed + ".", Errors: []int{409, 412, 428},
	}, h.payRun)
}
