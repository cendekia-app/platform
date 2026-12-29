package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

type reportFixture struct {
	ReportStore
	count          int
	replay, called bool
}

func (f *reportFixture) Replay(context.Context, value.ID, string, domain.CreateClientReportRequest) (domain.ClientReport, bool, error) {
	return domain.ClientReport{}, f.replay, nil
}
func (f *reportFixture) Read(_ context.Context, id value.ID, from, to value.Date) (finance.PilotMetrics, error) {
	f.called = true
	return finance.PilotMetrics{FoundationID: id, Weeks: make([]finance.UnitWeek, f.count), Months: []finance.MonthIncidents{{Month: from.String()[:7]}}}, nil
}
func (f *reportFixture) Create(_ context.Context, _ string, r domain.ClientReport, _, _ value.Date) (domain.ClientReport, bool, error) {
	return r, false, nil
}

func TestCreateMonthlyReport(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		month        string
		count        int
		replay, read bool
		want         error
	}{
		{"2027-02", 0, false, false, domain.ErrMonthOpen}, {"2027-01", 18, false, true, nil}, {"2027-01", 19, false, true, domain.ErrReportLimit}, {"2027-01", 0, true, false, nil},
	} {
		f := &reportFixture{count: tc.count, replay: tc.replay}
		svc := ClientReports{Store: f, Metrics: f, Clock: &value.FixedClock{T: time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)}}
		r, replay, err := svc.Create(t.Context(), value.NewID(), "key", domain.CreateClientReportRequest{FoundationID: value.NewID(), Month: tc.month})
		if !errors.Is(err, tc.want) || replay != tc.replay || f.called != tc.read || err == nil && !replay && len(r.Figures.Weeks) != tc.count {
			t.Errorf("%+v: replay %v, read %v, err %v", tc, replay, f.called, err)
		}
	}
}
