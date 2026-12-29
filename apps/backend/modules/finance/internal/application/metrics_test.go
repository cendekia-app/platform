package application_test

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

func TestUsageTargetsAndIncidents(t *testing.T) {
	monday, _ := value.ParseDate("2027-01-11")
	now := time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC)
	opened := now.AddDate(0, 0, -4)
	incident := privacy.IncidentSummary{OpenedAt: opened, Severity: "critical"}
	weeks := []application.UnitWeek{
		{WeekStart: monday.String(), OpenDays: 5, DailyCloses: 5, TreasurersTotal: 4, TreasurersActive: 3},
		{WeekStart: monday.AddDays(7).String(), TreasurersTotal: 1, TreasurersActive: 1},
		{WeekStart: monday.String(), OpenDays: 5, DailyCloses: 5, TreasurersTotal: 2, TreasurersActive: 2, HomeroomTotal: 30, HomeroomActive: 25},
		{WeekStart: monday.String(), OpenDays: 1},
	}
	report := application.PilotMetrics{Weeks: weeks}
	if err := report.Summarize(monday, monday.AddDays(14), now, []privacy.IncidentSummary{incident}); err != nil {
		t.Fatal(err)
	}
	if weeks[0].State != "below_target" || weeks[0].ActiveShare != 7500 || weeks[0].CleanWeek || weeks[1].State != "no_school" || weeks[1].ActiveShare != 0 || weeks[1].CleanWeek || weeks[2].ActiveShare != 8437 || weeks[2].CleanWeek || weeks[3].State != "below_target" || weeks[3].ActiveShare != 0 {
		t.Fatalf("unexpected weeks: %+v", weeks)
	}
	if len(report.Months) != 1 || report.Months[0] != (application.MonthIncidents{Month: "2027-01", CriticalOpened: 1, CriticalOverThreeWorkingDays: 1, MaxCriticalAgeWorkingDays: 4}) {
		t.Fatal(report.Months)
	}
}

func TestCleanWeekRequiresClosedDaysAndNoOverlappingIncident(t *testing.T) {
	monday, _ := value.ParseDate("2027-01-11")
	resolved := monday.MidnightUTC().Add(2 * time.Hour)
	opened := resolved.AddDate(0, -1, 0)
	for _, tc := range []struct {
		days, closes, differences int32
		incidents                 []privacy.IncidentSummary
		clean                     bool
	}{
		{5, 5, 0, nil, true}, {4, 4, 0, nil, false}, {6, 5, 0, nil, false}, {5, 5, 1, nil, false},
		{5, 5, 0, []privacy.IncidentSummary{{OpenedAt: opened, ResolvedAt: &resolved, Severity: "critical"}}, false},
	} {
		report := application.PilotMetrics{Weeks: []application.UnitWeek{{WeekStart: monday.String(), OpenDays: tc.days, DailyCloses: tc.closes, UnexplainedDifferences: tc.differences, TreasurersTotal: 5, TreasurersActive: 4}}}
		if err := report.Summarize(monday, monday.AddDays(7), monday.AddDays(7).MidnightUTC(), tc.incidents); err != nil || report.Weeks[0].CleanWeek != tc.clean || report.Weeks[0].State != "on_target" {
			t.Fatalf("week: %+v %v", report, err)
		}
	}
}
