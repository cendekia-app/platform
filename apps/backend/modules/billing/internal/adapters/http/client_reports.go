package http

import (
	"context"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type ReportScope struct {
	FoundationID value.ID `query:"foundationId" required:"true" format:"uuid" maxLength:"36" doc:"Foundation selected in the console."`
}
type reportQuery struct {
	ReportScope
	PageParams
}
type ReportPath struct {
	ReportScope
	ReportID value.ID `path:"reportId" format:"uuid" maxLength:"36" doc:"Monthly report ID."`
}
type getReportInput struct {
	ReportPath
	Accept string `header:"Accept" maxLength:"256" doc:"Request application/pdf to download the report."`
}
type createReportInput struct {
	CreationHeaders
	Body domain.CreateClientReportRequest
}
type sendReportInput struct {
	ReportPath
	VersionHeaders
	Body domain.RecordClientReportSentRequest
}
type reportOutput struct{ Body func(huma.Context) }
type reportCreation struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"True for a retry."`
	Body               domain.ClientReport
}

func (h *Console) registerReports(c app.Contracts) {
	const path = "/console/client-reports"
	app.Handle(c, "console", "billing.client_report.read", huma.Operation{OperationID: "listClientReports", Method: "GET", Path: path, Summary: "List monthly reports", Description: "Newest report first, then descending ID."}, h.listReports)
	app.Handle(c, "console", "billing.client_report.create", huma.Operation{OperationID: "createClientReport", Method: "POST", Path: path, Summary: "Freeze a monthly report", Description: "Problems: report-exists, month-not-closed, idempotency-key-reused.", DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Service figures for a closed calendar month."}}, h.createReport)
	schema := c.Global.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[domain.ClientReport](), true, "")
	app.Handle(c, "console", "billing.client_report.read", huma.Operation{OperationID: "getClientReport", Method: "GET", Path: path + "/{reportId}", Summary: "Read a monthly report", Description: "Frozen figures as JSON or an Indonesian PDF.", Responses: map[string]*huma.Response{"200": {Description: "Monthly report", Content: map[string]*huma.MediaType{"application/json": {Schema: schema}, "application/pdf": {Schema: &huma.Schema{Type: "string", Format: "binary", MaxLength: new(10485760)}}}}}}, h.getReport)
	app.Handle(c, "console", "billing.client_report.update", huma.Operation{OperationID: "recordClientReportSent", Method: "POST", Path: path + "/{reportId}/sent", Summary: "Record delivery of a monthly report", Description: "Records an earlier delivery. Problems: report-already-sent, version-conflict.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Actual delivery time and channel."}}, h.sendReport)
}
func (h *Console) listReports(ctx context.Context, in *reportQuery) (*result[domain.ClientReportPage], error) {
	return nil, app.Problem(501, "Fitur ini belum tersedia", nil)
}
func (h *Console) createReport(ctx context.Context, in *createReportInput) (*reportCreation, error) {
	return nil, app.Problem(501, "Fitur ini belum tersedia", nil)
}
func (h *Console) getReport(ctx context.Context, in *getReportInput) (*reportOutput, error) {
	return nil, app.Problem(501, "Fitur ini belum tersedia", nil)
}
func (h *Console) sendReport(ctx context.Context, in *sendReportInput) (*result[domain.ClientReport], error) {
	return nil, app.Problem(501, "Fitur ini belum tersedia", nil)
}
