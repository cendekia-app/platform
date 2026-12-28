package http

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type boardDirectory struct {
	org.Service
	units []org.UnitInfo
}

func (d boardDirectory) UnitsOfFoundation(context.Context, value.ID) ([]org.UnitInfo, error) {
	return d.units, nil
}

type noSemester struct{ roster.Service }

func (noSemester) CurrentSemester(context.Context, value.Date) (roster.SemesterInfo, error) {
	return roster.SemesterInfo{}, roster.ErrNoCurrentSemester
}

type boardCounts struct {
	people.Service
	large value.ID
}

func (boardCounts) CompletenessCounts(context.Context) (people.Completeness, error) {
	return people.Completeness{}, nil
}
func (c boardCounts) Counts(ctx context.Context) ([]a.KeyCount, error) {
	s, _ := tenancy.From(ctx)
	if s.Write || len(s.Units) > 0 || s.Unit == value.SystemActor {
		return nil, errors.New("scope was not narrowed")
	}
	if s.Unit == c.large {
		return []a.KeyCount{{Kind: "students", Total: 98, Recorded: true}}, nil
	}
	return []a.KeyCount{{Kind: "class_groups", Total: 1, Reason: "excluded"}}, nil
}

func TestFoundationCounts(t *testing.T) {
	f := value.NewID()
	directory := boardDirectory{}
	scope := tenancy.Scope{Foundation: f}
	for i := range 4 {
		id := value.NewID()
		directory.units = append(directory.units, org.UnitInfo{ID: id, FoundationID: f})
		if i < 3 {
			scope.Units = append(scope.Units, id)
		}
	}
	ctx := tenancy.With(t.Context(), scope)
	counts := boardCounts{large: scope.Units[0]}
	h := Handler{Org: directory, Reports: &a.Reports{Rollout: func(context.Context, value.ID) bool { return true }, Keys: counts, People: counts, Roster: noSemester{}, Clock: value.FixedClock{}}}
	page, err := h.foundationReport(ctx, &foundationCompletenessInput{FoundationID: f})
	if err != nil || len(page.Body.Units) != 3 || page.Body.StudentAndClassPercentTenths != 980 || !page.Body.ActivationThresholdMet {
		t.Fatal("weighted counts", err)
	}
	for i, u := range page.Body.Units {
		if u.UnitID != scope.Units[i] || len(u.Kinds) != 4 || u.ActivationThresholdMet != (i == 0) {
			t.Fatal("wrong unit", i)
		}
	}
	_, err = h.foundationReport(ctx, &foundationCompletenessInput{FoundationID: value.NewID()})
	var p *app.ProblemDetails
	if !errors.As(err, &p) || p.Status != 403 || !strings.HasSuffix(p.Type, "/no-membership") {
		t.Fatal("another foundation", err)
	}
}

func TestReportsOffByDefault(t *testing.T) {
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit})
	h := Handler{Reports: &a.Reports{}, Exports: &a.Exports{}}
	if _, err := h.sources(ctx, &PageParams{}); err == nil {
		t.Fatal("sources exposed")
	}
	if _, err := h.Reports.Submitted(ctx, unit); !errors.Is(err, a.ErrForbidden) {
		t.Fatal("report exposed")
	}
	if _, err := h.Exports.Start(ctx, "test", a.ExportRequest{}); !errors.Is(err, a.ErrForbidden) {
		t.Fatal("export exposed")
	}
}
