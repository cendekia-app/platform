package domain

import (
	"cmp"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Coverage is what an agreement lets its units use: for every unit the days with at least one module besides core.
type Coverage struct {
	FoundationID value.ID
	Reference    string
	PlanCode     string
	StartsOn     value.Date
	EndsOn       value.Date
	Units        map[value.ID][]DateRange
}

// CoverageOf joins the periods of an agreement's activations per unit, so that no day counts twice.
func CoverageOf(a Agreement, activations []Activation) Coverage {
	out := Coverage{
		FoundationID: a.FoundationID, Reference: a.Reference, PlanCode: a.PlanCode, StartsOn: a.StartsOn, EndsOn: a.EndsOn,
		Units: map[value.ID][]DateRange{},
	}
	for _, r := range activations {
		if r.Module != "core" {
			out.Units[r.UnitID] = append(out.Units[r.UnitID], DateRange{Start: r.StartsOn, End: r.EndsOn})
		}
	}
	for unit, periods := range out.Units {
		out.Units[unit] = union(periods)
	}
	return out
}

func union(periods []DateRange) []DateRange {
	slices.SortFunc(periods, func(a, b DateRange) int { return cmp.Compare(a.Start.String(), b.Start.String()) })
	var out []DateRange
	for _, p := range periods {
		if last := len(out) - 1; last >= 0 && !p.Start.After(out[last].End.AddDays(1)) {
			if p.End.After(out[last].End) {
				out[last].End = p.End
			}
			continue
		}
		out = append(out, p)
	}
	return out
}
