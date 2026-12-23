package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	a "github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func (v Viewer) createExport(ctx context.Context, in *createExportInput) (*result[AuditExport], error) {
	if v.Exports == nil {
		return nil, unavailable()
	}
	x := in.Body
	if x.To.Before(x.From) {
		return nil, invalidPeriod()
	}
	if x.To.After(x.From.AddDays(365)) {
		return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/period-too-long", Status: 422, Title: "Pilih rentang waktu paling lama 366 hari"}
	}
	return exportResult(v.Exports.Queue(ctx, in.Key, a.Export{From: x.From, To: x.To, Subject: x.ActorSubject, Action: x.Action}))
}
func (v Viewer) getExport(ctx context.Context, in *getExportInput) (*result[AuditExport], error) {
	if v.Exports == nil {
		return nil, unavailable()
	}
	return exportResult(v.Exports.Lookup(ctx, in.ExportID))
}
func exportResult(x a.Export, err error) (*result[AuditExport], error) {
	if errors.Is(err, a.ErrUnknownExport) {
		return nil, app.Problem(404, "Ekspor tidak ditemukan", nil)
	}
	if errors.Is(err, a.ErrExportKey) {
		return nil, app.Problem(409, "Kunci permintaan sudah dipakai", nil)
	}
	if err != nil {
		return nil, unavailable()
	}
	item := AuditExport{ID: x.ID, Status: "queued", CreatedAt: x.Created}
	if x.Done {
		item.Status = "succeeded"
		item.Progress = 100
		item.ResultURL = x.URL
	}
	return &result[AuditExport]{Body: item}, nil
}
