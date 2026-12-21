package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (in *createReportExportInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func exportType(format string) string {
	if format == "pdf" {
		return pdfType
	}
	return sheetType
}

func (p CreateReportExportRequest) valid() bool {
	period := p.Report == "student_statement" || p.Report == "unit" || p.Report == "class_group"
	if period != (p.From != nil) || period != (p.To != nil) || (p.Report == "reconciliation") != (p.Date != nil) || (p.InactiveDays != nil && p.Report != "dormant_accounts") {
		return false
	}
	return p.validIDs() && (p.Format == "xlsx" || p.Format == "pdf") && (period || p.Report == "reconciliation" || p.Report == "weekly" || p.Report == "dormant_accounts")
}
func (p CreateReportExportRequest) validIDs() bool {
	for kind, id := range map[string]*value.ID{"student_statement": p.AccountID, "class_group": p.ClassGroupID, "weekly": p.WeeklyReportID} {
		if (kind == p.Report) != (id != nil) || (id != nil && *id == (value.ID{})) {
			return false
		}
	}
	return true
}

func (h *Savings) checkExportScope(ctx context.Context, p CreateReportExportRequest) error {
	// Statement and Summary check the export scope against the student or class.
	if p.Report == "student_statement" || p.Report == "class_group" {
		return nil
	}
	filter, err := h.Reports.Scope(ctx, "finance.report.export")
	if err != nil {
		return err
	}
	if !filter.All {
		return application.ErrReportDenied
	}
	return nil
}

func (h *Savings) exportTable(ctx context.Context, p CreateReportExportRequest) (reportTable, error) {
	if !p.valid() {
		return nil, application.ErrExportParameters
	}
	if err := h.checkExportScope(ctx, p); err != nil {
		return nil, err
	}
	r := h.Reports
	q := application.ReportQuery{Operation: "createReportExport", Purpose: "export"}
	if p.From != nil {
		q.Period = application.ReportPeriod{From: *p.From, To: *p.To}
	}
	switch p.Report {
	case "weekly":
		rows, err := h.weeks(ctx, *p.WeeklyReportID, "export")
		if err != nil {
			return nil, err
		}
		return weeklyTable(rows[0]), nil
	case "dormant_accounts":
		var days int32
		if p.InactiveDays != nil {
			days = *p.InactiveDays
		}
		rows, err := r.Dormant(ctx, days, q)
		if err != nil {
			return nil, err
		}
		t := reportTable{{"Siswa", "Saldo", "Terakhir", "Hari tanpa transaksi"}}
		for _, a := range rows {
			t = append(t, []any{a.Name, a.Totals.Closing, display(a.Last), a.Days})
		}
		return t, nil
	case "reconciliation":
		c, err := r.Reconciliation(ctx, *p.Date, q)
		if err != nil {
			return nil, err
		}
		t := reportTable{{"Rekonsiliasi", c.Date}, {"Tabungan", c.Savings}, {"Utang", c.Payable}, {"Titipan", c.Suspense}, {"Brankas", c.Safe}, {"Terhitung", c.Counted}, {"Kas petugas", c.Cash}, {"Piutang", c.Receivable}, {"Selisih", c.Difference}, {"Selisih fisik", c.Counted - c.Expected}, {"Pemeriksaan", c.Nightly.Status}}
		for _, b := range c.Banks {
			t = append(t, []any{b.Name, b.Balance})
		}
		return t, nil
	case "student_statement":
		q.Account = *p.AccountID
		a, _, err := r.Statement(ctx, q)
		if err != nil {
			return nil, err
		}
		t := reportTable{{a.Name, *p.From, *p.To}, movementHead(), movementCells(reportTotals(a.Totals)), {"Tanggal", "Jenis", "Nilai", "Saldo"}}
		for _, line := range a.Postings {
			t = append(t, []any{line.On, line.Kind(), line.Change, line.Balance})
		}
		return t, nil
	default:
		return h.summaryTable(ctx, p, q)
	}
}
func (h *Savings) summaryTable(ctx context.Context, p CreateReportExportRequest, q application.ReportQuery) (reportTable, error) {
	r := h.Reports
	if p.ClassGroupID != nil {
		q.Class = *p.ClassGroupID
	}
	data, err := r.Summary(ctx, q)
	if err != nil {
		return nil, err
	}
	t := reportTable{{"Tabungan", *p.From, *p.To}, append([]any{"Nama"}, movementHead()...)}
	if p.ClassGroupID != nil {
		for _, a := range data.Accounts {
			t = append(t, append([]any{a.Name}, movementCells(reportTotals(a.Totals))...))
		}
	} else {
		for _, c := range data.Classes {
			t = append(t, append([]any{c.Name}, movementCells(reportTotals(data.ByClass[c.Class]))...))
		}
	}
	return append(t, append([]any{"Jumlah"}, movementCells(reportTotals(data.Totals))...)), nil
}

func (h *Savings) exportAccess(ctx context.Context) error {
	if _, err := h.Reports.Scope(ctx, "finance.report.export"); err != nil {
		return err
	}
	s, _ := tenancy.From(ctx)
	if !s.Write || s.Subject == "" {
		return application.ErrReportDenied
	}
	return nil
}

func (h *Savings) job(e application.Export) Job {
	out := Job{ID: e.ID, CreatedAt: e.Created, FinishedAt: e.Finished, Status: e.Status, ResultExpiresAt: e.AvailableUntil(h.Reports.Clock.Now())}
	if out.Status == "succeeded" {
		out.Progress = 100
	}
	if out.Status == "failed" {
		out.ErrorCode = new("export-failed")
	}
	if out.ResultExpiresAt != nil {
		out.ResultURL = new(h.Reports.Origin + "/api/v1/finance/jobs/" + e.ID.String() + "/download")
	}
	return out
}

func (h *Savings) createReportExport(ctx context.Context, in *createReportExportInput) (*result[Job], error) {
	if err := h.exportAccess(ctx); err != nil {
		return nil, reportProblem(err)
	}
	if !in.Body.valid() {
		return nil, reportProblem(application.ErrExportParameters)
	}
	params, err := json.Marshal(in.Body)
	if err != nil {
		return nil, reportProblem(err)
	}
	store := h.Reports.Store
	e, replay, err := store.StartExport(ctx, in.IdempotencyKey, params)
	if err != nil {
		if errors.Is(err, application.ErrExportLimit) {
			in.response.SetHeader("Retry-After", "30")
		}
		return nil, reportProblem(err)
	}
	if replay {
		in.response.SetHeader("Idempotent-Replayed", "true")
	} else {
		table, err := h.exportTable(ctx, in.Body)
		if err != nil {
			if finishErr := store.FinishExport(ctx, e.ID, nil); finishErr != nil {
				return nil, reportProblem(finishErr)
			}
			return nil, reportProblem(err)
		}
		// Only the detached data and immutable tenant identity survive this request.
		base := context.WithoutCancel(ctx)
		go func(content string) {
			job, cancel := context.WithTimeout(base, time.Minute)
			defer cancel()
			file, renderErr := table.render(content)
			if renderErr != nil {
				file = nil
			}
			if finishErr := store.FinishExport(job, e.ID, file); finishErr != nil {
				slog.ErrorContext(job, "report export could not be saved", "id", e.ID)
			}
		}(exportType(in.Body.Format))
	}
	return &result[Job]{Body: h.job(e)}, nil
}

func (h *Savings) getFinanceJob(ctx context.Context, in *getFinanceJobInput) (*result[Job], error) {
	if err := h.exportAccess(ctx); err != nil {
		return nil, reportProblem(err)
	}
	e, err := h.Reports.Store.ReadExport(ctx, in.JobID, false)
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[Job]{Body: h.job(e)}, nil
}

func (h *Savings) downloadReport(ctx context.Context, in *getFinanceJobInput) (*pdfOutput, error) {
	if err := h.exportAccess(ctx); err != nil {
		return nil, reportProblem(err)
	}
	e, err := h.Reports.Store.ReadExport(ctx, in.JobID, true)
	if err != nil {
		return nil, reportProblem(err)
	}
	if e.AvailableUntil(h.Reports.Clock.Now()) == nil {
		return nil, reportProblem(application.ErrReportDenied)
	}
	var p CreateReportExportRequest
	if err = json.Unmarshal(e.Params, &p); err != nil {
		return nil, reportProblem(err)
	}
	if _, err = h.exportTable(ctx, p); err != nil {
		return nil, reportProblem(err)
	}
	return reportDocument(exportType(p.Format), e.File), nil
}
