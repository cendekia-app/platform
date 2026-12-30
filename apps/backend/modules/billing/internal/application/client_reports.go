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

// MaxReportUnits is the number of schools of one foundation in a report, with at most six weeks each.
const MaxReportUnits = 100

type ReportStore interface {
	List(context.Context, value.ID, string, int) (ClientReportPage, error)
	Get(context.Context, value.ID, value.ID, bool) (ClientReport, error)
	Create(context.Context, string, ClientReport, value.Date, value.Date) (ClientReport, bool, error)
	Replay(context.Context, value.ID, string, domain.CreateClientReportRequest) (ClientReport, bool, error)
	Send(context.Context, value.ID, value.ID, int32, domain.RecordClientReportSentRequest, time.Time) (ClientReport, error)
}

type ClientReports struct {
	Directory org.ConsoleNames
	Clock     value.Clock
	Metrics   finance.UsageMetrics
	Store     ReportStore
}

func (s *ClientReports) Create(ctx context.Context, actor value.ID, key string, in domain.CreateClientReportRequest) (ClientReport, bool, error) {
	start, end, err := in.Period(value.Today(s.Clock))
	if err != nil {
		return ClientReport{}, false, err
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
	if len(rows.Weeks) > MaxReportUnits*6 {
		return r, false, domain.ErrReportLimit
	}
	r = ClientReport{ReportHeader: domain.ReportHeader{CreateClientReportRequest: in, ID: value.NewID(), CreatedAt: s.Clock.Now().UTC().Truncate(time.Microsecond), CreatedBy: actor, Version: 1},
		Figures: ReportFigures{Weeks: rows.Weeks, Incidents: rows.Months[0], Completeness: []ReportCompleteness{}}}
	return s.Store.Create(ctx, key, r, start, end)
}

type ClientReport struct {
	domain.ReportHeader
	Figures ReportFigures `json:"figures"`
}
type ReportFigures struct {
	Weeks                             []finance.UnitWeek     `json:"weeks" maxItems:"600"`
	Incidents                         finance.MonthIncidents `json:"incidents"`
	SupportContacts                   int32                  `json:"supportContacts" format:"int32" minimum:"0" maximum:"2147483647"`
	MedianFirstResponseWorkingMinutes *int32                 `json:"medianFirstResponseWorkingMinutes" nullable:"true" format:"int32" minimum:"0" maximum:"2147483647"`
	Completeness                      []ReportCompleteness   `json:"completeness" maxItems:"100"`
}
type ReportCompleteness struct {
	UnitID                 value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	StudentCompleteness    *int32   `json:"studentCompleteness" nullable:"true" format:"int32" minimum:"0" maximum:"10000"`
	ClassGroupCompleteness *int32   `json:"classGroupCompleteness" nullable:"true" format:"int32" minimum:"0" maximum:"10000"`
}
type ClientReportPage struct {
	Items      []ClientReport `json:"items" maxItems:"200"`
	NextCursor string         `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$"`
}
