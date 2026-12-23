package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func (h viewHandlers) createExport(ctx context.Context, in *createExportInput) (*result[AuditExport], error) {
	x := in.Body
	switch {
	case h.archive == nil:
		return nil, problem(501, "not-implemented", "Fitur ini belum tersedia")
	case x.To.Before(x.From):
		return nil, viewProblem(application.ErrPeriod)
	case x.To.After(x.From.AddDays(365)):
		const title = "Pilih rentang waktu paling lama 366 hari"
		return nil, problem(422, "period-too-long", title, app.ProblemDetail{Location: "body.to", Message: title})
	}
	return exportResult(h.archive.Queue(ctx, in.Key, application.Export{From: x.From, To: x.To, Subject: x.ActorSubject, Action: x.Action}))
}

func (h viewHandlers) export(ctx context.Context, in *getExportInput) (*result[AuditExport], error) {
	if h.archive == nil {
		return nil, problem(501, "not-implemented", "Fitur ini belum tersedia")
	}
	return exportResult(h.archive.Lookup(ctx, in.ExportID))
}

func exportResult(x application.Export, err error) (*result[AuditExport], error) {
	switch {
	case errors.Is(err, application.ErrUnknownExport):
		return nil, problem(404, "not-found", "Ekspor tidak ditemukan")
	case errors.Is(err, application.ErrExportKey):
		return nil, problem(422, "idempotency-key-reused", "Kunci sudah dipakai untuk data lain")
	case err != nil:
		return nil, errors.Join(viewProblem(application.ErrUnlogged), err)
	}
	item := AuditExport{ID: x.ID, Status: "queued", CreatedAt: x.Created}
	if x.Done {
		item.Status, item.Progress, item.ResultURL = "succeeded", 100, x.URL
	}
	return &result[AuditExport]{Body: item}, nil
}
