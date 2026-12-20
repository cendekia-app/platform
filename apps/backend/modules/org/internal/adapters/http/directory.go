package http

import (
	"context"
	nethttp "net/http"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/modules/access"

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
			page.Items = append(page.Items, summary(r))
		}
		return &result[UnitSummaryPage]{Body: page}, nil
	}
}

func myUnits(d Directory, roles access.Service) func(context.Context, *listMyUnitsInput) (*result[MyUnitPage], error) {
	return func(ctx context.Context, in *listMyUnitsInput) (*result[MyUnitPage], error) {
		subject, _ := tenancy.SubjectFrom(ctx)
		account, err := value.ParseID(subject)
		if err != nil {
			return nil, app.Problem(401, "Silakan masuk kembali", nil)
		}
		memberships, err := roles.MembershipsOf(ctx, account)
		if err != nil {
			return nil, app.Problem(503, "Layanan sedang sibuk, coba lagi sebentar", nil)
		}
		byUnit := map[value.ID]access.Membership{}
		ids := []value.ID{}
		for _, m := range memberships {
			byUnit[m.UnitID] = m
			ids = append(ids, m.UnitID)
		}
		page := MyUnitPage{Items: []MyUnit{}}
		if len(ids) == 0 {
			return &result[MyUnitPage]{Body: page}, nil
		}
		rows, err := d.Visible(tenancy.With(ctx, tenancy.Scope{Subject: subject, Units: ids}), ids, value.ID{})
		if err != nil {
			return nil, app.Problem(503, "Layanan sedang sibuk, coba lagi sebentar", nil)
		}
		slices.SortStableFunc(rows, func(a, b domain.Summary) int { return strings.Compare(a.FoundationName, b.FoundationName) })
		if in.Cursor != "" {
			i := slices.IndexFunc(rows, func(r domain.Summary) bool { return r.ID.String() == in.Cursor })
			if i < 0 {
				return nil, app.Problem(422, "Penanda halaman tidak valid", nil)
			}
			rows = rows[i+1:]
		}
		if len(rows) > int(in.Limit) {
			rows = rows[:in.Limit]
			cursor := rows[len(rows)-1].ID.String()
			page.NextCursor = &cursor
		}
		for _, r := range rows {
			m := byUnit[r.ID]
			page.Items = append(page.Items, MyUnit{Unit: summary(r), FoundationName: r.FoundationName, Roles: m.Roles, ReadOnly: m.ReadOnly})
		}
		return &result[MyUnitPage]{Body: page}, nil
	}
}

func summary(r domain.Summary) UnitSummary {
	u := UnitSummary{ID: r.ID, InstitutionID: r.InstitutionID, FoundationID: r.FoundationID, Name: r.Name, Level: UnitLevel(r.Level), TimeZone: r.TimeZone, Version: r.Version}
	if r.NPSN != "" {
		u.NPSN = &r.NPSN
	}
	if r.NSM != "" {
		u.NSM = &r.NSM
	}
	return u
}
