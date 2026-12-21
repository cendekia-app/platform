package http

import (
	nethttp "net/http"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type getStudentStatementInput struct {
	AccountID value.ID   `path:"accountId" format:"uuid" maxLength:"36" doc:"Identifier of the account."`
	From      value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To        value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
}

type listAccountStatementInput struct {
	AccountID value.ID   `path:"accountId" format:"uuid" maxLength:"36" doc:"Identifier of the account."`
	From      value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To        value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	SavingsPageParams
}

type listClassGroupReportInput struct {
	ClassGroupID value.ID   `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Identifier of the class group."`
	From         value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To           value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	SavingsPageParams
}

type listUnitReportInput struct {
	From value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To   value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	SavingsPageParams
}

type listFoundationReportInput struct {
	Accept       string     `header:"Accept" enum:"application/json,application/pdf,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,*/*" default:"application/json" doc:"Requested representation."`
	FoundationID string     `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are reported."`
	From         value.Date `query:"from" format:"date" maxLength:"10" doc:"Inclusive start date."`
	To           value.Date `query:"to" format:"date" maxLength:"10" doc:"Inclusive end date."`
	AsOfDate     value.Date `query:"asOfDate" format:"date" maxLength:"10" doc:"Filter by as of date."`
	SavingsPageParams
}

type listDormantAccountsInput struct {
	InactiveDays int32  `query:"inactiveDays" format:"int32" minimum:"30" maximum:"730" doc:"Filter by inactive days."`
	ClassGroupID string `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter by class group ID."`
	SavingsPageParams
}

type getReconciliationSummaryInput struct {
	Date value.Date `query:"date" format:"date" maxLength:"10" doc:"Filter by date."`
}

type listWeeklyReportsInput struct {
	WeekStartFrom value.Date `query:"weekStartFrom" format:"date" maxLength:"10" doc:"Filter by week start from."`
	WeekStartTo   value.Date `query:"weekStartTo" format:"date" maxLength:"10" doc:"Filter by week start to."`
	SavingsPageParams
}

type getWeeklyReportInput struct {
	Accept         string   `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Requested representation."`
	WeeklyReportID value.ID `path:"weeklyReportId" format:"uuid" maxLength:"36" doc:"Identifier of the weekly report."`
}

type createReportExportInput struct {
	response huma.Context
	SubmissionKey
	Body CreateReportExportRequest
}

type getFinanceJobInput struct {
	JobID value.ID `path:"jobId" format:"uuid" maxLength:"36" doc:"Identifier of the job."`
}

func foundationReportResponses() map[string]*huma.Response {
	responses := documentResponses()
	responses["200"].Content["application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"] = &huma.MediaType{Schema: &huma.Schema{Type: "string", Format: "binary", MaxLength: new(10485760)}}
	return responses
}
func (h *Savings) registerReportContracts(c app.Contracts) {
	app.Handle[getStudentStatementInput, result[StudentStatement]](c, "unit", "finance.report.read", huma.Operation{
		OperationID: "getStudentStatement", Method: nethttp.MethodGet, Path: "/savings/reports/accounts/{accountId}",
		Tags: []string{"savings"}, Summary: "Ringkasan tabungan murid",
		Description: "Get student statement. Problems: period-invalid.",
	}, h.getStudentStatement)
	app.Handle[listAccountStatementInput, result[StatementLinePage]](c, "unit", "finance.report.read", huma.Operation{
		OperationID: "listAccountStatement", Method: nethttp.MethodGet, Path: "/savings/reports/accounts/{accountId}/lines",
		Tags: []string{"savings"}, Summary: "Mutasi tabungan murid",
		Description: "List account statement. Problems: period-invalid.",
	}, h.listAccountStatement)
	app.Handle[listClassGroupReportInput, result[ClassGroupReportPage]](c, "unit", "finance.report.read", huma.Operation{
		OperationID: "listClassGroupReport", Method: nethttp.MethodGet, Path: "/savings/reports/class-groups/{classGroupId}",
		Tags: []string{"savings"}, Summary: "Laporan tabungan kelas",
		Description: "List class group report. Problems: period-invalid.",
	}, h.listClassGroupReport)
	app.Handle[listUnitReportInput, result[UnitReportPage]](c, "unit", "finance.report.read", huma.Operation{
		OperationID: "listUnitReport", Method: nethttp.MethodGet, Path: "/savings/reports/unit",
		Tags: []string{"savings"}, Summary: "Laporan tabungan unit",
		Description: "List unit report. Problems: period-invalid.",
	}, h.listUnitReport)
	listFoundationReportResponses := foundationReportResponses()
	listFoundationReportResponses["200"].Content["application/json"].Schema = c.Global.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[FoundationReportPage](), true, "")
	app.Handle[listFoundationReportInput, pdfOutput](c, "foundation", "finance.foundation_report.read", huma.Operation{
		OperationID: "listFoundationReport", Method: nethttp.MethodGet, Path: "/foundation/savings/reports",
		Tags: []string{"savings"}, Summary: "Laporan tabungan yayasan",
		Description: "List foundation report. Problems: period-invalid.",
		Responses:   listFoundationReportResponses,
	}, h.listFoundationReport)
	app.Handle[listDormantAccountsInput, result[DormantAccountPage]](c, "unit", "finance.report.read", huma.Operation{
		OperationID: "listDormantAccounts", Method: nethttp.MethodGet, Path: "/savings/reports/dormant-accounts",
		Tags: []string{"savings"}, Summary: "Rekening tanpa transaksi",
		Description: "List dormant accounts.",
	}, h.listDormantAccounts)
	app.Handle[getReconciliationSummaryInput, result[ReconciliationSummary]](c, "unit", "finance.reconciliation.read", huma.Operation{
		OperationID: "getReconciliationSummary", Method: nethttp.MethodGet, Path: "/savings/reports/reconciliation",
		Tags: []string{"savings"}, Summary: "Ringkasan rekonsiliasi",
		Description: "Get reconciliation summary. Problems: no-closed-day.",
		Errors:      []int{nethttp.StatusConflict},
	}, h.getReconciliationSummary)
	app.Handle[listWeeklyReportsInput, result[WeeklyReportSummaryPage]](c, "unit", "finance.weekly_report.read", huma.Operation{
		OperationID: "listWeeklyReports", Method: nethttp.MethodGet, Path: "/savings/reports/weekly",
		Tags: []string{"savings"}, Summary: "Daftar laporan mingguan",
		Description: "List weekly reports.",
	}, h.listWeeklyReports)
	getWeeklyReportResponses := documentResponses()
	getWeeklyReportResponses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[WeeklyReport](), true, "")
	app.Handle[getWeeklyReportInput, pdfOutput](c, "unit", "finance.weekly_report.read", huma.Operation{
		OperationID: "getWeeklyReport", Method: nethttp.MethodGet, Path: "/savings/reports/weekly/{weeklyReportId}",
		Tags: []string{"savings"}, Summary: "Laporan mingguan",
		Description: "Get weekly report.",
		Responses:   getWeeklyReportResponses,
	}, h.getWeeklyReport)
	app.Handle[createReportExportInput, result[Job]](c, "unit", "finance.report.export", huma.Operation{
		OperationID: "createReportExport", Method: nethttp.MethodPost, Path: "/savings/report-exports",
		Tags: []string{"savings"}, Summary: "Ekspor laporan tabungan",
		Description:   "Create report export. Problems: period-invalid, export-parameters-invalid.",
		DefaultStatus: nethttp.StatusAccepted,
		RequestBody:   &huma.RequestBody{Description: "Create report export request."},
	}, h.createReportExport)
	app.Handle[getFinanceJobInput, result[Job]](c, "unit", "finance.report.export", huma.Operation{
		OperationID: "getFinanceJob", Method: nethttp.MethodGet, Path: "/jobs/{jobId}",
		Tags: []string{"savings"}, Summary: "Status ekspor laporan",
		Description: "Get finance job.",
	}, h.getFinanceJob)
	download := foundationReportResponses()
	delete(download["200"].Content, "application/json")
	app.Handle[getFinanceJobInput, pdfOutput](c, "unit", "finance.report.export", huma.Operation{
		OperationID: "downloadReport", Method: nethttp.MethodGet, Path: "/jobs/{jobId}/download", Tags: []string{"savings"}, Summary: "Unduh laporan tabungan", Description: "Download an unexpired report after rechecking its owner and scope.", Responses: download,
	}, h.downloadReport)
}
