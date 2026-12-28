package http

import (
	"context"
	"errors"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type reportGuard struct{ entitlement.Service }

func (reportGuard) Check(context.Context, string, bool) error { return nil }

type teacherExports struct {
	access.Service
	classes []value.ID
}

func (p teacherExports) Filter(ctx context.Context, key string, on value.Date) (access.Filter, error) {
	if key == "finance.report.export" {
		return access.Filter{ClassGroups: p.classes}, nil
	}
	return access.Filter{All: true}, nil
}

type scopedReports struct {
	application.ReportStore
	student, class value.ID
}

func (s scopedReports) ReportAccounts(_ context.Context, _ application.ReportPeriod, id value.ID, _ []value.ID) ([]application.ReportAccount, error) {
	return []application.ReportAccount{{ID: id, Student: s.student}}, nil
}
func (s scopedReports) ReportSpans(_ context.Context, from, to value.Date) ([]roster.ReportSpan, error) {
	return []roster.ReportSpan{{Student: s.student, Class: s.class, From: from, To: to}}, nil
}
func (s scopedReports) Weeks(_ context.Context, id value.ID) ([]application.Week, error) {
	return []application.Week{{ID: id, Start: value.Today(value.SystemClock{}), Staff: []application.WeeklySignal{{Staff: s.student}, {Staff: value.NewID()}}}}, nil
}

type reportRoster struct {
	roster.Service
	class value.ID
}

func (r reportRoster) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return r.class, nil
}

type weeklyNames struct {
	people.Service
	known value.ID
}

func (n weeklyNames) Staff(ctx context.Context, id value.ID, on value.Date) (people.StaffInfo, error) {
	if id != n.known {
		return people.StaffInfo{}, errors.New("missing staff")
	}
	return people.StaffInfo{FullName: "Ibu Sari"}, nil
}

func TestReportExportScopeAndWeeklyNames(t *testing.T) {
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Subject: tenancy.LocalSubject, Write: true})
	own, other, account := value.NewID(), value.NewID(), value.NewID()
	store := scopedReports{student: value.NewID(), class: own}
	h := Savings{Reports: application.Reports{Clock: value.SystemClock{}, Store: store, Placements: store, People: weeklyNames{known: store.student}, Audit: exportAudit{}, Entitlement: reportGuard{}, Access: teacherExports{classes: []value.ID{own}}}}
	day := value.Today(h.Reports.Clock)
	for _, group := range []value.ID{own, other} {
		store.class = group
		h.Reports.Placements = store
		h.Reports.Roster = reportRoster{class: group}
		for _, p := range []CreateReportExportRequest{
			{Report: "class_group", ClassGroupID: &group, From: &day, To: &day, Format: "xlsx"},
			{Report: "student_statement", AccountID: &account, From: &day, To: &day, Format: "pdf"},
		} {
			_, err := h.exportTable(ctx, p)
			if group == own {
				if err != nil {
					t.Errorf("own %s: %v", p.Report, err)
				}
				continue
			}
			var problem huma.StatusError
			if err == nil || !errors.As(reportProblem(err), &problem) || problem.GetStatus() != 404 {
				t.Errorf("foreign %s want 404: %v", p.Report, err)
			}
		}
	}
	for _, purpose := range []string{"view", "export"} {
		rows, err := h.weeks(ctx, value.NewID(), purpose)
		if err != nil || len(rows) != 1 || rows[0].Staff[0].Name != "Ibu Sari" || rows[0].Staff[1].Name == "" {
			t.Errorf("weekly %s: %+v %v", purpose, rows, err)
		}
	}
}

type exportAudit struct{ audit.Service }

func (exportAudit) RecordRead(context.Context, audit.Read) error { return nil }
func (n weeklyNames) StudentsByIDs(ctx context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	scope, _ := tenancy.From(ctx)
	return []people.StudentInfo{{ID: ids[0], UnitID: scope.Unit, FullName: "Siswa"}}, nil
}
