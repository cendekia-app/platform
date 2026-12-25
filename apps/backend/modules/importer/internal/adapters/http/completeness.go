package http

import (
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func reportView(r a.ReportCounts) CompletenessReport {
	f := r.Fields
	out := CompletenessReport{UnitID: r.Unit, GeneratedAt: r.At, StudentAndClassPercentTenths: r.Combined.Tenths(), ActivationThresholdMet: r.Combined.Tenths() >= 950,
		Fields: FieldCompleteness{ActiveStudents: f.ActiveStudents, WithNisn: f.StudentsWithNISN, WithGuardian: f.StudentsWithGuardian, WithPrimaryGuardian: f.StudentsWithPrimaryGuardian, Guardians: f.Guardians, GuardiansWithContact: f.GuardiansWithContact, PlacedThisSemester: r.Placed, ClassGroups: r.Classes, ClassGroupsWithHomeroom: r.Homerooms}}
	for _, name := range kinds[1:] {
		k := r.Kinds[name]
		item := KindCompleteness{Kind: name, Submitted: k.Submitted, Recorded: k.Recorded, PercentTenths: k.Tenths(), ExcludedByReason: []ExcludedReason{}}
		for code, count := range k.Excluded {
			item.ExcludedByReason = append(item.ExcludedByReason, ExcludedReason{Code: code, Count: count})
		}
		slices.SortFunc(item.ExcludedByReason, func(x, y ExcludedReason) int { return strings.Compare(x.Code, y.Code) })
		out.Kinds = append(out.Kinds, item)
	}
	return out
}

func (h Handler) unitReport(ctx context.Context, _ *struct{}) (*result[CompletenessReport], error) {
	if h.Reports == nil {
		return nil, unavailable
	}
	scope, _ := tenancy.From(ctx)
	r, e := h.Reports.Unit(ctx, scope.Unit)
	if e != nil {
		return nil, problem(e)
	}
	return &result[CompletenessReport]{reportView(r)}, nil
}

func (h Handler) foundationReport(ctx context.Context, in *foundationCompletenessInput) (*result[FoundationCompletenessReport], error) {
	if h.Reports == nil || h.Org == nil {
		return nil, unavailable
	}
	scope, ok := tenancy.From(ctx)
	if !ok || len(scope.Units) == 0 || scope.Foundation != in.FoundationID {
		return nil, &app.ProblemDetails{Status: 403, Title: "Anda tidak memiliki akses ke yayasan ini", Type: "https://cendekia.app/problems/no-membership"}
	}
	units, err := h.Org.UnitsOfFoundation(ctx, in.FoundationID)
	if err != nil {
		return nil, problem(err)
	}
	out := FoundationCompletenessReport{FoundationID: in.FoundationID, Units: []CompletenessReport{}}
	var total a.Ratio
	for _, u := range units {
		if u.FoundationID != scope.Foundation || !slices.Contains(scope.Units, u.ID) {
			continue
		}
		r, e := h.Reports.Unit(ctx, u.ID)
		if e != nil {
			return nil, problem(e)
		}
		out.Units = append(out.Units, reportView(r))
		total.Recorded += r.Combined.Recorded
		total.Submitted += r.Combined.Submitted
	}
	out.StudentAndClassPercentTenths = total.Tenths()
	out.ActivationThresholdMet = total.Tenths() >= 950
	return &result[FoundationCompletenessReport]{out}, nil
}
