package application

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

type Metrics struct {
	Clock     value.Clock
	Directory org.ConsoleNames
	Incidents privacy.Service
	Store     interface {
		UsageWeeks(context.Context, value.ID, []value.ID, value.Date, value.Date) ([]UnitWeek, error)
	}
}

func (m Metrics) Read(ctx context.Context, foundation value.ID, from, to value.Date) (PilotMetrics, error) {
	out := PilotMetrics{FoundationID: foundation, From: from.String(), To: to.String()}
	if m.Directory == nil || m.Store == nil || m.Incidents == nil {
		return out, domain.ErrUnavailable
	}
	names, err := m.Directory.Names(ctx, foundation)
	if err != nil {
		return out, fmt.Errorf("resolve foundation units: %w", err)
	}
	out.Weeks, err = m.Store.UsageWeeks(ctx, foundation, slices.Collect(maps.Keys(names.Units)), from, to)
	if err != nil {
		return out, fmt.Errorf("read usage weeks: %w", err)
	}
	// CriticalIncidents filters by opening date. Include older incidents still open
	// during this period and measure whole calendar months, even across a week boundary.
	first, _ := value.ParseDate("0001-01-01")
	last := to.AddDays(-1).MidnightUTC()
	end := value.DateFromUTC(time.Date(last.Year(), last.Month()+1, 0, 0, 0, 0, 0, time.UTC))
	incidents, err := m.Incidents.CriticalIncidents(ctx, foundation, first, end)
	if err != nil {
		return out, fmt.Errorf("read critical incidents: %w", err)
	}
	err = out.Summarize(from, to, m.Clock.Now(), incidents)
	return out, err
}

func midnight(d value.Date) time.Time { return d.MidnightUTC().Add(-7 * time.Hour) }

func overlaps(i privacy.IncidentSummary, start, end time.Time) bool {
	return i.Severity == "critical" && i.OpenedAt.Before(end) && (i.ResolvedAt == nil || i.ResolvedAt.After(start))
}

// Summarize counts elapsed working days up to resolution, month end or now.
// A carried incident can breach the limit again without being opened again.
func (p *PilotMetrics) Summarize(from, to value.Date, now time.Time, incidents []privacy.IncidentSummary) error {
	for n := range p.Weeks {
		w := &p.Weeks[n]
		w.ActiveShare, w.CleanWeek, w.State = 0, false, "no_school"
		if w.OpenDays == 0 {
			continue
		}
		total := int64(w.TreasurersTotal) + int64(w.HomeroomTotal)
		if total > 0 {
			active := int64(w.TreasurersActive) + int64(w.HomeroomActive)
			w.ActiveShare = int32(active * 10000 / total)
		}
		w.State = "below_target"
		if w.ActiveShare < 8000 {
			continue
		}
		w.State = "on_target"
		// Five consecutive open days means all open days within the week must be locked.
		if w.OpenDays < 5 || w.DailyCloses != w.OpenDays || w.UnexplainedDifferences != 0 {
			continue
		}
		day, err := value.ParseDate(w.WeekStart)
		if err != nil {
			return fmt.Errorf("week start: %w", err)
		}
		w.CleanWeek = !slices.ContainsFunc(incidents, func(i privacy.IncidentSummary) bool {
			return overlaps(i, midnight(day), midnight(day.AddDays(7)))
		})
	}
	p.Months = []MonthIncidents{}
	start := from.AddDays(1 - from.MidnightUTC().Day())
	for start.Before(to) {
		next := value.DateFromUTC(start.MidnightUTC().AddDate(0, 1, 0))
		month := MonthIncidents{Month: start.String()[:7]}
		end := midnight(next)
		if now.Before(end) {
			end = now
		}
		for _, i := range incidents {
			if !end.After(midnight(start)) || !overlaps(i, midnight(start), end) {
				continue
			}
			if !i.OpenedAt.Before(midnight(start)) {
				month.CriticalOpened++
			}
			until := end
			if i.ResolvedAt != nil && i.ResolvedAt.Before(until) {
				until = *i.ResolvedAt
			}
			age := value.WorkingDaysBetween(value.DayOf(i.OpenedAt), value.DayOf(until))
			if age < 0 {
				return domain.ErrUnavailable
			}
			month.MaxCriticalAgeWorkingDays = max(month.MaxCriticalAgeWorkingDays, age)
			if age > 3 {
				month.CriticalOverThreeWorkingDays++
			}
		}
		p.Months = append(p.Months, month)
		start = next
	}
	return nil
}
