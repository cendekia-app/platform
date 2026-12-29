package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func (h *Savings) foundation(ctx context.Context, in *listFoundationReportInput) (FoundationReportPage, error) {
	var out FoundationReportPage
	scope, ok := tenancy.From(ctx)
	r := h.Reports
	if r.Org == nil || r.Store == nil || r.Audit == nil || r.Clock == nil {
		return out, domain.ErrUnavailable
	}
	if !foundationScope(scope, ok, in.FoundationID) {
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
	out, err = h.coverage(ctx, scope, period, on, units)
	if err != nil {
		return FoundationReportPage{}, err
	}
	ids := make([]value.ID, len(out.Items))
	for i, row := range out.Items {
		ids[i] = row.UnitID
	}
	q := application.ReportQuery{Operation: "listFoundationReport", Period: period}
	if isDownload(in.Accept) {
		q.Purpose = "export"
	}
	if err := r.Record(ctx, q, ids); err != nil {
		return FoundationReportPage{}, err
	}
	return out, nil
}

func foundationScope(scope tenancy.Scope, ok bool, id string) bool {
	return ok && !scope.Write && scope.Unit == (value.ID{}) && scope.Foundation != (value.ID{}) && id == scope.Foundation.String()
}

// Two schools are read at once, so one report leaves half of the module's default 4 connections to the tellers.
const unitsAtOnce = 2

func (h *Savings) coverage(ctx context.Context, scope tenancy.Scope, period application.ReportPeriod, on value.Date, units []org.UnitInfo) (FoundationReportPage, error) {
	out := FoundationReportPage{FoundationID: scope.Foundation, Period: Period{From: period.From, To: period.To}, AsOfDate: on, Coverage: "unavailable", Omissions: "scope_limited", Items: []UnitReportRow{}}
	for _, u := range units {
		if u.FoundationID == scope.Foundation && slices.Contains(scope.Units, u.ID) {
			out.Items = append(out.Items, UnitReportRow{UnitID: u.ID, UnitName: u.Name, Coverage: "unavailable", CloseStatus: "unavailable", ResponsibleRole: "treasurer"})
		}
	}
	amounts := make([]application.ReportAmounts, len(out.Items))
	reading, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var lanes sync.WaitGroup
	for lane := range unitsAtOnce {
		lanes.Go(func() {
			for i := lane; i < len(out.Items); i += unitsAtOnce {
				one := scope
				one.Unit, one.Units = out.Items[i].UnitID, nil
				var err error
				if amounts[i], err = h.coverUnit(tenancy.With(reading, one), &out.Items[i], period, on); err != nil {
					stop(err)
					return
				}
			}
		})
	}
	lanes.Wait()
	if err := context.Cause(reading); err != nil {
		return out, fmt.Errorf("read the units: %w", err)
	}
	var total application.ReportAmounts
	partial := false
	for i, row := range out.Items {
		if err := total.Add(amounts[i]); err != nil {
			return out, err
		}
		if row.Totals != nil {
			out.Coverage = "complete"
		}
		partial = partial || row.Coverage != "complete"
	}
	if out.Coverage != "unavailable" {
		out.Totals = new(reportTotals(total))
		if partial {
			out.Coverage = "partial"
		}
	}
	return out, nil
}

func (h *Savings) coverUnit(scoped context.Context, row *UnitReportRow, period application.ReportPeriod, on value.Date) (application.ReportAmounts, error) {
	var amounts application.ReportAmounts
	r := h.Reports
	c, err := r.Store.ReportClose(scoped, on, value.ID{})
	switch {
	case errors.Is(err, application.ErrNoClosedDay):
		row.CoverageReason = new("no_locked_day")
	case err != nil:
		return amounts, err
	default:
		row.LockedThrough = &c.Date
		row.CloseStatus, row.PhysicalDifference, row.ResponsibleRole = closeState(c, on)
		if c.Date.Before(period.From) {
			row.CoverageReason = new("outside_period")
			break
		}
		effective := period
		if c.Date.Before(period.To) {
			effective.To = c.Date
		}
		var accounts int32
		if amounts, accounts, err = r.Store.ReportTotals(scoped, effective); err != nil {
			return amounts, err
		}
		row.Totals = new(reportTotals(amounts))
		row.AccountCount = &accounts
		row.IncludedFrom, row.IncludedThrough = &effective.From, &effective.To
		row.Coverage = "complete"
		if c.Date.Before(on) || effective.To.Before(period.To) {
			row.Coverage = "partial"
			row.CoverageReason = new("awaiting_close")
		}
	}
	return amounts, nil
}

func (h *Savings) listFoundationReport(ctx context.Context, in *listFoundationReportInput) (*pdfOutput, error) {
	data, err := h.foundation(ctx, in)
	if err != nil {
		return nil, reportProblem(err)
	}
	if isDownload(in.Accept) {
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

func (h *Savings) resolveWeeklyStaff(ctx context.Context, week *application.Week) {
	for i := range week.Staff {
		signal := &week.Staff[i]
		signal.Name = "Petugas tidak tersedia"
		if h.Reports.People != nil {
			info, err := h.Reports.People.Staff(ctx, signal.Staff, week.Start.AddDays(6))
			if err == nil && info.FullName != "" {
				signal.Name = info.FullName
			}
		}
	}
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
		h.resolveWeeklyStaff(ctx, &rows[0])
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
func isDownload(accept string) bool { return accept == pdfType || accept == sheetType }
