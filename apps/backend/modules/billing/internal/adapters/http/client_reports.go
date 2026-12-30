package http

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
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
	Accept string `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Request application/pdf to download the report."`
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
	Body               application.ClientReport
}

func (h *Console) registerReports(c app.Contracts) {
	if c.Global == nil {
		return
	}
	const path = "/console/client-reports"
	app.Handle(c, "console", "billing.client_report.read", huma.Operation{OperationID: "listClientReports", Method: "GET", Path: path, Summary: "List monthly reports", Description: "Newest report first, then descending ID."}, h.listReports)
	app.Handle(c, "console", "billing.client_report.create", huma.Operation{OperationID: "createClientReport", Method: "POST", Path: path, Summary: "Freeze a monthly report", Description: "Problems: report-exists, month-not-closed, idempotency-key-reused.", DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Service figures for a closed calendar month."}}, h.createReport)
	schema := c.Global.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[application.ClientReport](), true, "")
	app.Handle(c, "console", "billing.client_report.read", huma.Operation{OperationID: "getClientReport", Method: "GET", Path: path + "/{reportId}", Summary: "Read a monthly report", Description: "Frozen figures as JSON or an Indonesian PDF.", Responses: map[string]*huma.Response{"200": {Description: "Monthly report", Content: map[string]*huma.MediaType{"application/json": {Schema: schema}, "application/pdf": {Schema: &huma.Schema{Type: "string", Format: "binary", MaxLength: new(10485760)}}}}}}, h.getReport)
	app.Handle(c, "console", "billing.client_report.update", huma.Operation{OperationID: "recordClientReportSent", Method: "POST", Path: path + "/{reportId}/sent", Summary: "Record delivery of a monthly report", Description: "Records an earlier delivery. Problems: report-already-sent, version-conflict.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "Actual delivery time and channel."}}, h.sendReport)
}
func (h *Console) listReports(ctx context.Context, in *reportQuery) (*result[application.ClientReportPage], error) {
	if !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, reportForbidden()
	}
	page, err := h.Reports.Store.List(consoleContext(ctx), in.FoundationID, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[application.ClientReportPage]{Body: page}, nil
}

func (h *Console) createReport(ctx context.Context, in *createReportInput) (*reportCreation, error) {
	sub, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(sub)
	if err != nil || !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, reportForbidden()
	}
	r, replay, err := h.Reports.Create(consoleContext(ctx), actor, in.Key, in.Body)
	if err != nil {
		return nil, reportProblem(err)
	}
	out := &reportCreation{Body: r}
	if replay {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h *Console) getReport(ctx context.Context, in *getReportInput) (*reportOutput, error) {
	if !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, reportForbidden()
	}
	pdf := in.Accept == "application/pdf"
	r, err := h.Reports.Store.Get(consoleContext(ctx), in.FoundationID, in.ReportID, pdf)
	if err != nil {
		return nil, reportProblem(err)
	}
	var body []byte
	if pdf {
		body, err = h.Reports.PDF(consoleContext(ctx), r)
	} else {
		body, err = json.Marshal(r)
	}
	if err != nil {
		return nil, reportProblem(err)
	}
	return &reportOutput{Body: func(c huma.Context) {
		if pdf {
			c.SetHeader("Content-Type", "application/pdf")
			c.SetHeader("Content-Disposition", "attachment; filename=laporan-"+r.Month+".pdf")
		} else {
			c.SetHeader("Content-Type", "application/json")
		}
		c.SetHeader("Cache-Control", "private, no-store")
		c.SetHeader("Vary", "Accept")
		_, _ = c.BodyWriter().Write(body)
	}}, nil
}

func (h *Console) sendReport(ctx context.Context, in *sendReportInput) (*result[application.ClientReport], error) {
	if !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, reportForbidden()
	}
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, reportProblem(domain.ErrInvalidReport)
	}
	r, err := h.Reports.Store.Send(consoleContext(ctx), in.FoundationID, in.ReportID, version, in.Body, h.Reports.Clock.Now())
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[application.ClientReport]{Body: r}, nil
}

func reportForbidden() error { return namedProblem(403, "forbidden", "Anda tidak punya akses", nil) }

func reportProblem(err error) error {
	var stale domain.StaleReport
	switch {
	case errors.As(err, &stale):
		return &app.VersionConflict{ProblemDetails: app.ProblemDetails{Type: problemPrefix + "version-conflict", Title: "Data sudah berubah, muat ulang halaman", Status: 412}, CurrentVersion: stale.Current}
	case errors.Is(err, domain.ErrPersonalData):
		return namedProblem(422, "validation-error", "Hapus nomor identitas, nomor HP, atau email dari catatan", nil)
	case errors.Is(err, domain.ErrReportExists):
		return namedProblem(409, "report-exists", "Laporan bulan ini sudah dibuat", nil)
	case errors.Is(err, domain.ErrMonthOpen):
		return namedProblem(422, "month-not-closed", "Bulan ini belum berakhir", nil)
	case errors.Is(err, domain.ErrReportSent):
		return namedProblem(409, "report-already-sent", "Laporan sudah dikirim", nil)
	case errors.Is(err, domain.ErrReportMissing), errors.Is(err, org.ErrNotFound):
		return namedProblem(404, "not-found", "Laporan atau yayasan tidak ditemukan", nil)
	case errors.Is(err, domain.ErrActivationKey):
		return activationProblem(err)
	case errors.Is(err, domain.ErrReportLimit):
		return namedProblem(422, "validation-error", "Yayasan ini punya terlalu banyak sekolah untuk satu laporan", nil)
	case errors.Is(err, domain.ErrInvalidReport), errors.Is(err, domain.ErrInvalidCursor):
		return namedProblem(422, "validation-error", "Periksa bulan, hari pencadangan, catatan, dan waktu pengiriman", nil)
	default:
		return namedProblem(503, "service-unavailable", "Laporan belum tersedia. Coba lagi sebentar.", nil)
	}
}
