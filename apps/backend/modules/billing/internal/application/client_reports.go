package application

import (
	"context"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type ReportStore interface {
	List(context.Context, value.ID, string, int) (domain.ClientReportPage, error)
	Get(context.Context, value.ID, value.ID, bool) (domain.ClientReport, error)
	Create(context.Context, string, domain.ClientReport, value.Date, value.Date) (domain.ClientReport, bool, error)
	Replay(context.Context, value.ID, string, domain.CreateClientReportRequest) (domain.ClientReport, bool, error)
	Send(context.Context, value.ID, value.ID, int32, domain.RecordClientReportSentRequest, time.Time) (domain.ClientReport, error)
}

type ClientReports struct {
	Directory org.ConsoleNames
	Clock     value.Clock
	Metrics   finance.UsageMetrics
	Store     ReportStore
}

func (s *ClientReports) Create(ctx context.Context, actor value.ID, key string, in domain.CreateClientReportRequest) (domain.ClientReport, bool, error) {
	start, end, err := in.Period(value.Today(s.Clock))
	if err != nil {
		return domain.ClientReport{}, false, err
	}
	r, replay, err := s.Store.Replay(ctx, actor, key, in)
	if err != nil || replay {
		return r, replay, err
	}
	if s.Metrics == nil {
		return r, false, domain.ErrReportUnavailable
	}
	// Assign each stored week to the month containing its Monday, exactly once.
	rows, err := s.Metrics.Read(ctx, in.FoundationID, start, end)
	if err != nil {
		return r, false, fmt.Errorf("freeze report metrics: %w", err)
	}
	if rows.FoundationID != in.FoundationID || len(rows.Months) != 1 || rows.Months[0].Month != in.Month {
		return r, false, domain.ErrReportUnavailable
	}
	if len(rows.Weeks) > 18 {
		return r, false, domain.ErrReportLimit
	}
	r = domain.ClientReport{CreateClientReportRequest: in, ID: value.NewID(), CreatedAt: s.Clock.Now().UTC().Truncate(time.Microsecond), CreatedBy: actor, Version: 1,
		Figures: domain.ReportFigures{Weeks: rows.Weeks, Incidents: rows.Months[0], Completeness: []domain.ReportCompleteness{}}}
	return s.Store.Create(ctx, key, r, start, end)
}
