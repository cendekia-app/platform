package http

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) foundation(ctx context.Context, in *listFoundationReportInput) (FoundationReportPage, error) {
	var out FoundationReportPage
	scope, ok := tenancy.From(ctx)
	r := h.Reports
	if r.Org == nil || r.Store == nil || r.Audit == nil || r.Clock == nil {
		return out, domain.ErrUnavailable
	}
	if !ok || scope.Write || scope.Unit != (value.ID{}) || scope.Foundation == (value.ID{}) || in.FoundationID != scope.Foundation.String() {
		return out, application.ErrReportDenied
	}
	period := application.ReportPeriod{From: in.From, To: in.To}
	on := in.AsOfDate
	if on.IsZero() {
		on = in.To
	}
	if period.Validate(value.Today(r.Clock)) != nil || on.After(value.Today(r.Clock)) || on.Before(in.From) {
		return out, application.ErrReportPeriod
	}
	units, err := r.Org.UnitsOfFoundation(ctx, scope.Foundation)
	if err != nil {
		return out, err
	}
	out = FoundationReportPage{FoundationID: scope.Foundation, Period: Period{From: in.From, To: in.To}, AsOfDate: on, Coverage: "unavailable", Omissions: "scope_limited", Items: []UnitReportRow{}}
	var ids []value.ID
	var total application.ReportAmounts
	partial := false
	for _, u := range units {
		if u.FoundationID != scope.Foundation || !slices.Contains(scope.Units, u.ID) {
			continue
		}
		one := scope
		one.Unit, one.Units = u.ID, nil
		scoped := tenancy.With(ctx, one)
		row := UnitReportRow{UnitID: u.ID, UnitName: u.Name, Coverage: "unavailable", CloseStatus: "unavailable", ResponsibleRole: "treasurer"}
		ids = append(ids, u.ID)
		c, err := r.Store.ReportClose(scoped, on)
		switch {
		case errors.Is(err, application.ErrNoClosedDay):
			row.CoverageReason = new("no_locked_day")
		case err != nil:
			return out, err
		default:
			row.LockedThrough = &c.Date
			row.CloseStatus, row.PhysicalDifference, row.ResponsibleRole = closeState(c, on)
			if c.Date.Before(in.From) {
				row.CoverageReason = new("outside_period")
				break
			}
			effective := period
			if c.Date.Before(in.To) {
				effective.To = c.Date
			}
			accounts, err := r.Store.ReportAccounts(scoped, effective, value.ID{}, nil)
			if err != nil {
				return out, err
			}
			var amounts application.ReportAmounts
			for _, a := range accounts {
				if err := amounts.Add(a.Totals); err != nil {
					return out, err
				}
			}
			if err := total.Add(amounts); err != nil {
				return out, err
			}
			row.Totals = new(reportTotals(amounts))
			row.AccountCount = new(int32(min(len(accounts), math.MaxInt32)))
			row.IncludedFrom, row.IncludedThrough = &effective.From, &effective.To
			row.Coverage = "complete"
			if c.Date.Before(on) || effective.To.Before(in.To) {
				row.Coverage = "partial"
				row.CoverageReason = new("awaiting_close")
			}
			out.Coverage = "complete"
		}
		partial = partial || row.Coverage != "complete"
		out.Items = append(out.Items, row)
	}
	if out.Coverage != "unavailable" {
		out.Totals = new(reportTotals(total))
		if partial {
			out.Coverage = "partial"
		}
	}
	q := application.ReportQuery{Operation: "listFoundationReport", Period: period}
	if in.Accept == pdfType || in.Accept == sheetType {
		q.Purpose = "export"
	}
	if err := r.Record(ctx, q, ids); err != nil {
		return FoundationReportPage{}, err
	}
	return out, nil
}

func (h *Savings) listFoundationReport(ctx context.Context, in *listFoundationReportInput) (*pdfOutput, error) {
	data, err := h.foundation(ctx, in)
	if err != nil {
		return nil, reportProblem(err)
	}
	if in.Accept == pdfType || in.Accept == sheetType {
		return tableDocument(in.Accept, foundationTable(data))
	}
	data.Items, data.NextCursor, err = reportPage(data.Items, in.SavingsPageParams, func(u UnitReportRow) value.ID { return u.UnitID })
	if err != nil {
		return nil, reportProblem(err)
	}
	return jsonDocument(data)
}

func jsonDocument(data any) (*pdfOutput, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return nil, reportProblem(err)
	}
	return reportDocument("application/json", body), nil
}
func reportDocument(content string, body []byte) *pdfOutput {
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", content)
		c.SetHeader("Cache-Control", "private, no-store")
		c.SetHeader("X-Content-Type-Options", "nosniff")
		_, _ = c.BodyWriter().Write(body)
	}}
}

func (h *Savings) weeks(ctx context.Context, id value.ID, purpose string) ([]application.Week, error) {
	f, err := h.Reports.Scope(ctx, "finance.weekly_report.read")
	if err != nil {
		return nil, err
	}
	scope, _ := tenancy.From(ctx)
	if !f.All || !scope.Write {
		return nil, application.ErrReportDenied
	}
	rows, err := h.Reports.Store.Weeks(ctx, id)
	if err != nil {
		return nil, err
	}
	op := "listWeeklyReports"
	if id != (value.ID{}) {
		if len(rows) != 1 {
			return nil, application.ErrReportMissing
		}
		op = "getWeeklyReport"
	}
	ids := make([]value.ID, len(rows))
	for i, w := range rows {
		ids[i] = w.ID
	}
	if err = h.Reports.Record(ctx, application.ReportQuery{Operation: op, Purpose: purpose}, ids); err != nil {
		return nil, err
	}
	return rows, nil
}
func (h *Savings) listWeeklyReports(ctx context.Context, in *listWeeklyReportsInput) (*result[WeeklyReportSummaryPage], error) {
	weeks, err := h.weeks(ctx, value.ID{}, "view")
	if err != nil {
		return nil, reportProblem(err)
	}
	items := make([]WeeklyReportSummary, 0, len(weeks))
	for _, w := range weeks {
		if (!in.WeekStartFrom.IsZero() && w.Start.Before(in.WeekStartFrom)) || (!in.WeekStartTo.IsZero() && w.Start.After(in.WeekStartTo)) {
			continue
		}
		items = append(items, WeeklyReportSummary{ID: w.ID, WeekStart: w.Start, WeekEnd: w.Start.AddDays(6), GeneratedAt: w.Created, StaffWithSignals: w.Count})
	}
	rows, next, err := reportPage(items, in.SavingsPageParams, func(w WeeklyReportSummary) value.ID { return w.ID })
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[WeeklyReportSummaryPage]{Body: WeeklyReportSummaryPage{Items: rows, NextCursor: next}}, nil
}

func (h *Savings) getWeeklyReport(ctx context.Context, in *getWeeklyReportInput) (*pdfOutput, error) {
	purpose := "view"
	if in.Accept == pdfType {
		purpose = "print"
	}
	if in.WeeklyReportID == (value.ID{}) {
		return nil, reportProblem(application.ErrReportMissing)
	}
	rows, err := h.weeks(ctx, in.WeeklyReportID, purpose)
	if err != nil {
		return nil, reportProblem(err)
	}
	w := rows[0]
	if in.Accept == pdfType {
		return tableDocument(pdfType, weeklyTable(w))
	}
	out := WeeklyReport{ID: w.ID, WeekStart: w.Start, WeekEnd: w.Start.AddDays(6), GeneratedAt: w.Created, Staff: make([]StaffSignals, 0, len(w.Staff))}
	for _, s := range w.Staff {
		out.Staff = append(out.Staff, StaffSignals{StaffID: s.Staff, StaffName: s.Name, ReversalCount: &s.Reversals, ReversalAmount: &s.Reversed, CorrectionCount: &s.Corrections, CorrectionUpAmount: &s.Up, CorrectionDownAmount: &s.Down, DisputedAsHolderCount: &s.Holder, DisputedAsCounterCount: &s.Counter, LateHandoverCount: &s.Late, ShortageCount: &s.Shortages, ShortageAmount: &s.Short, SurplusCount: &s.Surpluses, SurplusAmount: &s.Over, PINFailureCount: &s.Failures, DeclinedOrExpiredDeductionCount: &s.Declined})
	}
	return jsonDocument(out)
}
