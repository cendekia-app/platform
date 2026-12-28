package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type reportFixture struct {
	application.ReportStore
	entitlement.Service
	spans    []roster.ReportSpan
	accounts []application.ReportAccount
}

func (f reportFixture) Check(_ context.Context, module string, write bool) error {
	if module != "finance" || write {
		return entitlement.ErrModuleReadOnly
	}
	return nil
}
func (f reportFixture) ReportSpans(context.Context, value.Date, value.Date) ([]roster.ReportSpan, error) {
	return f.spans, nil
}
func (f reportFixture) ReportAccounts(_ context.Context, _ application.ReportPeriod, _ value.ID, students []value.ID) ([]application.ReportAccount, error) {
	var out []application.ReportAccount
	for _, a := range f.accounts {
		if students == nil || slices.Contains(students, a.Student) {
			out = append(out, a)
		}
	}
	return out, nil
}
func TestReportReadScopeAndAudit(t *testing.T) {
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
	clock := value.SystemClock{}
	today := value.Today(clock)
	var f reportFixture
	directory := names{byID: map[value.ID]string{}}
	for range 12 {
		group := value.NewID()
		for range 32 {
			id := value.NewID()
			directory.byID[id] = "Contoh"
			f.spans = append(f.spans, roster.ReportSpan{Class: group, Student: id, From: today, To: today})
			f.accounts = append(f.accounts, application.ReportAccount{ID: value.NewID(), Student: id, Totals: application.ReportAmounts{Opening: 10, Closing: 10}})
		}
	}
	log := &readLog{}
	policy := &readPolicy{filter: access.Filter{ClassGroups: []value.ID{f.spans[0].Class}}}
	reports := application.Reports{Clock: clock, Access: policy, Audit: log, Store: f, Placements: f, People: directory, Entitlement: f}
	q := application.ReportQuery{Class: f.spans[0].Class, Period: application.ReportPeriod{From: today, To: today}, Operation: "listClassGroupReport"}
	result, err := reports.Summary(ctx, q)
	if err != nil || len(result.Accounts) != 32 || result.Totals.Closing != 320 || log.entry.TargetCount != 32 || log.entry.TargetIDs[0] != f.accounts[0].ID {
		t.Fatalf("class: %v %v", result.Totals, err)
	}
	q.Class = f.spans[32].Class
	if _, err = reports.Summary(ctx, q); !errors.Is(err, application.ErrReportMissing) {
		t.Fatalf("foreign: %v", err)
	}
	q.Class = value.ID{}
	q.Operation = "listUnitReport"
	policy.filter = access.Filter{All: true}
	result, err = reports.Summary(ctx, q)
	if err != nil || len(result.Classes) != 12 || result.Totals.Closing != 3840 {
		t.Fatalf("unit: %v %v", result.Totals, err)
	}
	log.err = domain.ErrUnavailable
	result, err = reports.Summary(ctx, q)
	if !errors.Is(err, domain.ErrAuditUnavailable) || len(result.Accounts) != 0 {
		t.Fatalf("audit: %d %v", len(result.Accounts), err)
	}
}
