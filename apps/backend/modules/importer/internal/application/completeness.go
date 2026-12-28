package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type KeyCount struct {
	Kind, Reason string
	Total        int32
	Recorded     bool
}

type KeyReader interface {
	Counts(context.Context) ([]KeyCount, error)
}

type Ratio struct {
	Submitted, Recorded int32
}

func (r Ratio) Tenths() int32 {
	if r.Submitted == 0 {
		return 0
	}
	return int32(min(1000, max(0, int64(r.Recorded)*1000/int64(r.Submitted))))
}

type KindCount struct {
	Ratio
	Excluded map[string]int32
}

type ReportCounts struct {
	Unit                       value.ID
	At                         time.Time
	Kinds                      map[string]KindCount
	Combined                   Ratio
	Fields                     people.Completeness
	Placed, Classes, Homerooms int32
}

type Reports struct {
	Rollout Rollout
	Keys    KeyReader
	People  people.Service
	Roster  roster.Service
	Classes roster.ClassCounter
	Clock   value.Clock
}

// ReadUnit narrows a foundation's authorised set. It never grants a write unit.
func ReadUnit(ctx context.Context, id value.ID) (context.Context, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || id == value.SystemActor || scope.Unit != id && !slices.Contains(scope.Units, id) {
		return ctx, ErrForbidden
	}
	scope.Unit, scope.Units, scope.Write = id, nil, false
	return tenancy.With(ctx, scope), nil
}

func (s Reports) Submitted(ctx context.Context, id value.ID) (ReportCounts, error) {
	ctx, err := ReadUnit(ctx, id)
	if err != nil {
		return ReportCounts{}, err
	}
	if !s.Rollout.Enabled(ctx) {
		return ReportCounts{}, ErrForbidden
	}
	rows, err := s.Keys.Counts(ctx)
	if err != nil {
		return ReportCounts{}, err
	}
	report := ReportCounts{Unit: id, Kinds: map[string]KindCount{}}
	for _, row := range rows {
		k := report.Kinds[row.Kind]
		k.Submitted += row.Total
		if row.Recorded {
			k.Recorded += row.Total
		} else {
			if k.Excluded == nil {
				k.Excluded = map[string]int32{}
			}
			k.Excluded[row.Reason] += row.Total
		}
		report.Kinds[row.Kind] = k
		if row.Kind == "students" || row.Kind == "class_groups" {
			report.Combined.Submitted += row.Total
			if row.Recorded {
				report.Combined.Recorded += row.Total
			}
		}
	}
	return report, nil
}

func (s Reports) Unit(ctx context.Context, id value.ID) (ReportCounts, error) {
	ctx, err := ReadUnit(ctx, id)
	if err != nil {
		return ReportCounts{}, err
	}
	r, err := s.Submitted(ctx, id)
	if err != nil {
		return r, err
	}
	r.At = s.Clock.Now()
	r.Fields, err = s.People.CompletenessCounts(ctx)
	if err != nil {
		return r, err
	}
	day := value.DayOf(r.At)
	sem, err := s.Roster.CurrentSemester(ctx, day)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	r.Placed, _, err = s.Roster.PlacementCompleteness(ctx, sem.ID)
	if err != nil {
		return r, err
	}
	r.Classes, r.Homerooms, err = s.Classes.ClassCounts(ctx, sem.SchoolYearID, day)
	return r, err
}
