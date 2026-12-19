package http

import (
	"context"
	nethttp "net/http"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// Directory returns the unit summaries a request may read.
type Directory interface {
	Visible(context.Context, []value.ID, value.ID) ([]domain.Summary, error)
}

func listFoundationUnits(d Directory) func(context.Context, *listFoundationUnitsInput) (*result[UnitSummaryPage], error) {
	return func(ctx context.Context, in *listFoundationUnitsInput) (*result[UnitSummaryPage], error) {
		s, ok := tenancy.From(ctx)
		if !ok || len(s.Units) == 0 {
			return nil, app.Problem(nethttp.StatusForbidden, "Anda tidak punya akses", nil)
		}
		rows, err := d.Visible(ctx, nil, s.Foundation)
		if err != nil {
			return nil, app.Problem(nethttp.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar", nil)
		}
		if in.Cursor != "" {
			index := slices.IndexFunc(rows, func(r domain.Summary) bool { return r.ID.String() == in.Cursor })
			if index < 0 {
				return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Penanda halaman tidak valid", nil)
			}
			rows = rows[index+1:]
		}
		page := UnitSummaryPage{Items: []UnitSummary{}}
		if len(rows) > int(in.Limit) {
			rows = rows[:in.Limit]
			cursor := rows[len(rows)-1].ID.String()
			page.NextCursor = &cursor
		}
		for _, r := range rows {
			u := UnitSummary{ID: r.ID, InstitutionID: r.InstitutionID, FoundationID: r.FoundationID, Name: r.Name, Level: UnitLevel(r.Level), TimeZone: r.TimeZone, Version: r.Version}
			if r.NPSN != "" {
				u.NPSN = &r.NPSN
			}
			if r.NSM != "" {
				u.NSM = &r.NSM
			}
			page.Items = append(page.Items, u)
		}
		return &result[UnitSummaryPage]{Body: page}, nil
	}
}
