package http

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type metricsInput struct {
	FoundationID value.ID `query:"foundationId" required:"true" format:"uuid" maxLength:"36" doc:"Foundation to measure."`
	From         string   `query:"from" required:"true" format:"date" maxLength:"10" doc:"First Monday, inclusive."`
	To           string   `query:"to" required:"true" format:"date" maxLength:"10" doc:"Following Monday, exclusive."`
}

func (h *Savings) registerMetrics(c app.Contracts) {
	app.Handle(c, "console", "finance.pilot_metrics.read", huma.Operation{
		OperationID: "getPilotMetrics", Method: "GET", Path: "/console/pilot-metrics",
		Summary:     "Penggunaan tabungan per minggu",
		Description: "Weekly savings use and monthly critical incidents for one foundation, up to 26 weeks. Problems: range-too-long.",
	}, h.pilotMetrics)
}

func (h *Savings) pilotMetrics(ctx context.Context, in *metricsInput) (*result[application.PilotMetrics], error) {
	if tenancy.HasTenantOrigin(ctx) {
		return nil, cashError(403, "forbidden", "Anda tidak punya akses")
	}
	from, e1 := value.ParseDate(in.From)
	to, e2 := value.ParseDate(in.To)
	if e1 != nil || e2 != nil || in.FoundationID == (value.ID{}) || from.Weekday() != time.Monday || to.Weekday() != time.Monday || !from.Before(to) {
		return nil, cashError(422, "validation-failed", "Pilih yayasan dan dua hari Senin yang berurutan sesuai rentang")
	}
	if to.After(from.AddDays(26 * 7)) {
		return nil, cashError(422, "range-too-long", "Rentang maksimal 26 minggu")
	}
	out, err := h.Metrics.Read(tenancy.WithConsole(ctx), in.FoundationID, from, to)
	if errors.Is(err, org.ErrNotFound) {
		return nil, cashError(404, "not-found", "Yayasan tidak ditemukan")
	}
	if unsafeAmount(err) {
		return nil, cashError(422, "amount-out-of-range", "Nilai rupiah melebihi batas")
	}
	if err != nil {
		return nil, cashError(503, "unavailable", "Laporan mingguan belum tersedia")
	}
	return &result[application.PilotMetrics]{Body: out}, nil
}
