package http

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type coverageStore struct {
	application.ReportStore
	locks map[value.ID]value.Date
}

func (c coverageStore) ReportClose(ctx context.Context, _ value.Date, _ value.ID) (application.ReportClose, error) {
	s, _ := tenancy.From(ctx)
	d, ok := c.locks[s.Unit]
	if !ok {
		return application.ReportClose{}, application.ErrNoClosedDay
	}
	return application.ReportClose{Date: d, Expected: 200, Counted: 190}, nil
}
func (c coverageStore) ReportTotals(ctx context.Context, p application.ReportPeriod) (application.ReportAmounts, int32, error) {
	s, _ := tenancy.From(ctx)
	if c.locks[s.Unit] != p.To {
		return application.ReportAmounts{}, 0, application.ErrReportPeriod
	}
	return application.ReportAmounts{Closing: 100}, 1, nil
}
func TestReportFoundationCoverage(t *testing.T) {
	today := value.Today(value.SystemClock{})
	a, b, c, other := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	scope := tenancy.Scope{Foundation: value.NewID(), Units: []value.ID{a, b, c}}
	h := Savings{Reports: application.Reports{Store: coverageStore{locks: map[value.ID]value.Date{a: today, b: today.AddDays(-1), other: today}}}}
	units := make([]org.UnitInfo, 0, 4)
	for _, id := range []value.ID{a, other, b, c} {
		units = append(units, org.UnitInfo{ID: id, FoundationID: scope.Foundation})
	}
	out, err := h.coverage(t.Context(), scope, application.ReportPeriod{From: today.AddDays(-2), To: today}, today, units)
	if err != nil || len(out.Items) != 3 || out.Coverage != "partial" || out.Totals == nil || out.Totals.ClosingBalance != 200 {
		t.Fatalf("coverage: %+v %v", out, err)
	}
	if out.Items[0].CloseStatus != "locked" || out.Items[1].Coverage != "partial" || out.Items[2].Totals != nil || out.Items[2].PhysicalDifference != nil || out.Items[2].UnitID != c {
		t.Fatalf("rows: %+v", out.Items)
	}
	for _, format := range []string{pdfType, sheetType} {
		body, err := foundationTable(out).render(format)
		if err != nil || len(body) < 100 {
			t.Fatalf("render %s: %v", format, err)
		}
	}
}

// One school that cannot be read refuses the whole report instead of leaving that school out.
func TestReportFoundationUnitFails(t *testing.T) {
	today := value.Today(value.SystemClock{})
	scope := tenancy.Scope{Foundation: value.NewID()}
	store := coverageStore{locks: map[value.ID]value.Date{}}
	units := make([]org.UnitInfo, 0, 5)
	for i := range 5 {
		id := value.NewID()
		scope.Units = append(scope.Units, id)
		units = append(units, org.UnitInfo{ID: id, FoundationID: scope.Foundation})
		store.locks[id] = today
		if i == 3 {
			store.locks[id] = today.AddDays(1)
		}
	}
	h := Savings{Reports: application.Reports{Store: store}}
	out, err := h.coverage(t.Context(), scope, application.ReportPeriod{From: today, To: today}, today, units)
	if !errors.Is(err, application.ErrReportPeriod) || out.Totals != nil {
		t.Fatalf("report %+v: %v", out.Totals, err)
	}
}
func TestReportCursorAndParameters(t *testing.T) {
	rows := []value.ID{value.NewID(), value.NewID()}
	id := func(v value.ID) value.ID { return v }
	first, next, err := reportPage(rows, SavingsPageParams{Limit: 1}, id)
	if err != nil || next == nil || len(first) != 1 {
		t.Fatal("first page", err)
	}
	last, end, err := reportPage(rows, SavingsPageParams{Cursor: *next, Limit: 1}, id)
	if err != nil || end != nil || len(last) != 1 || last[0] != rows[1] {
		t.Fatal("last page", err)
	}
	if _, _, err = reportPage(last, SavingsPageParams{Cursor: *next, Limit: 1}, id); err == nil {
		t.Fatal("stale cursor accepted")
	}
	today := value.Today(value.SystemClock{})
	p := CreateReportExportRequest{Report: "class_group", Format: "xlsx", From: &today, To: &today}
	if p.valid() {
		t.Fatal("missing class")
	}
	p.ClassGroupID = &rows[0]
	if !p.valid() {
		t.Fatal("valid class")
	}
}
