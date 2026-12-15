// Package org owns the organisation tree: foundation → institution → unit
// (yayasan → lembaga → satuan pendidikan; catalog PL02, F01). A unit (a TK,
// MI or MTs) is the tenant: every tenant row carries its unit_id. Every other
// module refers to these IDs.
package org

import (
	"context"
	"embed"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "org"

//go:embed migrations/*.sql
var migrations embed.FS

// Module exposes global levels, scoped organisation contracts and the console
// interface trusted internal callers use.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewConsoleRepository, fx.As(new(application.ConsoleRepository))),
		application.NewConsole,
	),
	fx.Provide(fx.Annotate(newConsole, fx.As(new(Console)))),
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Organisation API",
			Description: "The organisation tree: a foundation (yayasan) runs institutions, and each institution runs units " +
				"(TK, MI, MTs and so on). A unit is the tenant every other module's data belongs to.",
			Tags:     []*huma.Tag{{Name: "org", Description: "Foundations, institutions and units"}},
			Register: http.Register, Contracts: http.RegisterContracts,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)

type consoleService struct{ app *application.Console }

func newConsole(c *application.Console) *consoleService { return &consoleService{app: c} }

func (s *consoleService) EnsureFoundation(ctx context.Context, id value.ID, name string) (Foundation, bool, error) {
	f, created, err := s.app.EnsureFoundation(ctx, id, name)
	if err != nil {
		return Foundation{}, false, err
	}
	return Foundation{ID: f.ID, Name: f.Name}, created, nil
}

func (s *consoleService) EnsureInstitution(ctx context.Context, id, foundationID value.ID, name string) (Institution, bool, error) {
	inst, created, err := s.app.EnsureInstitution(ctx, id, foundationID, name)
	if err != nil {
		return Institution{}, false, err
	}
	return Institution{ID: inst.ID, FoundationID: inst.FoundationID, Name: inst.Name}, created, nil
}

func (s *consoleService) EnsureUnit(ctx context.Context, in CreateUnitInput) (Unit, bool, error) {
	u, created, err := s.app.EnsureUnit(ctx, domain.Unit{
		ID:            in.ID,
		InstitutionID: in.InstitutionID,
		Name:          in.Name,
		Level:         in.Level,
		NPSN:          in.NPSN,
	})
	if err != nil {
		return Unit{}, false, err
	}
	return Unit{
		ID:            u.ID,
		InstitutionID: u.InstitutionID,
		Name:          u.Name,
		Level:         u.Level,
		NPSN:          u.NPSN,
	}, created, nil
}
