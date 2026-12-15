package http

import (
	"context"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// registerRoles serves listRoles from the catalogue in code (spec 0005 FR-001,
// AC-019): the same table the authorizer and the second-factor check read.
func registerRoles(c app.Contracts) {
	app.Handle(c, globalScope, "access.role.read", huma.Operation{
		OperationID: "listRoles", Method: nethttp.MethodGet, Path: "/roles",
		Summary:     "Daftar peran",
		Description: "Lists the built-in roles in display order, each with its permissions, whether it requires a second factor and who may grant it.",
	}, func(_ context.Context, in *PageParams) (*result[RolePage], error) {
		page, err := rolePage(in.Cursor, int(in.Limit))
		if err != nil {
			return nil, err
		}
		return &result[RolePage]{Body: page}, nil
	})
}

// rolePage returns up to limit roles after the role named by cursor. The
// cursor is the key of the next role.
func rolePage(cursor string, limit int) (RolePage, error) {
	roles := domain.Roles()
	start := 0
	if cursor != "" {
		start = -1
		for i, r := range roles {
			if string(r) == cursor {
				start = i
			}
		}
		if start < 0 {
			return RolePage{}, app.Problem(nethttp.StatusBadRequest, "Halaman daftar peran tidak dikenal, muat ulang daftarnya", nil)
		}
	}
	end := min(start+limit, len(roles))
	page := RolePage{Items: make([]Role, 0, end-start)}
	for _, r := range roles[start:end] {
		page.Items = append(page.Items, roleOf(r))
	}
	if end < len(roles) {
		next := string(roles[end])
		page.NextCursor = &next
	}
	return page, nil
}

func roleOf(r domain.Role) Role {
	out := Role{
		Key: string(r), ReadOnly: r.ReadOnly(), MFARequired: r.RequiresMFA(),
		GrantableBy: []string{}, Permissions: []HeldPermission{},
	}
	for _, g := range r.GrantableBy() {
		out.GrantableBy = append(out.GrantableBy, string(g))
	}
	for _, g := range domain.Permissions(r) {
		switch domain.Holds(r, g.Permission) {
		case domain.CellAll, domain.CellConsole:
			out.Permissions = append(out.Permissions, HeldPermission{Key: g.Permission, Relation: "all"})
		case domain.CellOwn:
			out.Permissions = append(out.Permissions, HeldPermission{Key: g.Permission, Relation: "own"})
		case domain.CellNone, domain.CellSupportRead, domain.CellSupportWrite:
			// Support cells come with a support grant, not with the role.
		}
	}
	return out
}
