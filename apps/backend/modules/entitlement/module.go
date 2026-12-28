// Package entitlement owns which modules each unit may use: start and end dates, student caps, and read-only after
// a module lapses. It also keeps the feature flag catalogue's values and their history. Roadmap: EP-05.
package entitlement

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "entitlement"

//go:embed migrations/*.sql
var migrations embed.FS

type storeInput struct {
	fx.In
	Pool  *pgxpool.Pool
	Flags *flag.Store `optional:"true"`
}

func newStore(in storeInput) *postgres.Store {
	s := postgres.New(in.Pool)
	if in.Flags != nil {
		s.WithFlags(in.Flags)
	}
	return s
}

type consoleInputs struct {
	fx.In
	Console   db.ConsolePool     `optional:"true"`
	Targets   org.ConsoleTargets `optional:"true"`
	Units     org.ConsoleUnits   `optional:"true"`
	Audit     audit.Service      `optional:"true"`
	Store     *postgres.Store
	Clock     value.Clock
	Manifests []app.Manifest    `group:"manifests"`
	FlagDefs  []flag.Definition `group:"flags"`
	Guards    []ActivationGuard `group:"entitlement.guards"`
}

type guardAdapter struct{ g ActivationGuard }

func (a guardAdapter) Module() string { return a.g.Module() }

func (a guardAdapter) Allow(ctx context.Context, unit value.ID, startsOn value.Date) error {
	err := a.g.Allow(ctx, unit, startsOn)
	var refusal *GuardRefusal
	if errors.As(err, &refusal) {
		return domain.PreconditionError{Code: refusal.Code}
	}
	return err
}

func newConsole(in consoleInputs) (*application.Console, error) {
	defs := append(flag.DefaultDefinitions(), in.FlagDefs...)
	cat, err := flag.NewCatalogue(defs...)
	if err != nil {
		return nil, fmt.Errorf("entitlement flag catalogue: %w", err)
	}
	keys := app.EntitlementKeys(in.Manifests)
	mods := make([]application.ModuleInfo, 0, len(keys))
	for _, m := range in.Manifests {
		switch m.Kind {
		case app.Daily:
			mods = append(mods, application.ModuleInfo{Key: m.Name, Kind: "daily"})
		case app.Pack:
			mods = append(mods, application.ModuleInfo{Key: m.Name, Kind: "pack"})
		case app.Foundation:
			mods = append(mods, application.ModuleInfo{Key: "core", Kind: "core"})
		case app.Platform:
		}
	}
	guards := make([]application.Guard, len(in.Guards))
	for i, g := range in.Guards {
		guards[i] = guardAdapter{g: g}
	}
	repo := &postgres.ConsoleStore{
		Console: in.Console,
		Targets: in.Targets,
		Units:   in.Units,
		Audit:   in.Audit,
		Flags:   flag.NewAdmin(),
	}
	wrapTx := func(ctx context.Context, tx any) context.Context {
		if pgTx, ok := tx.(pgx.Tx); ok {
			return context.WithValue(ctx, activationKey{}, pgTx)
		}
		return ctx
	}
	return application.NewConsole(repo, in.Store, in.Clock, mods, cat, guards, wrapTx), nil
}

type routeInput struct {
	fx.In
	Access    *application.Access
	Console   *application.Console
	Manifests []app.Manifest `group:"manifests"`
}

// Module shares one calendar cache between the router, unit list and other modules.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org"}},
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
	fx.Provide(
		fx.Private,
		fx.Annotate(newStore, fx.As(new(application.Source)), fx.As(fx.Self())),
		application.New,
		newConsole,
	),
	fx.Provide(
		func(in seedInputs) Seeder { return &seeder{in} },
		func(s *postgres.Store, a *application.Access) Service { return &service{s, a} },
		func(s Service) app.EntitlementGuard { return s },
		func(in consoleInputs) Agreements { return &postgres.ConsoleStore{Console: in.Console} },
		func(c *application.Console) PlanBinder { return planBinder{c} },
	),
	app.ProvideRoutes(func(in routeInput) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Entitlement API",
			Description: "Which modules each unit may use under its foundation's agreement, with start and end dates, " +
				"the foundation's student quota and read-only access after a module lapses; and the feature flags " +
				"Cendekia staff switch for each unit, with their history.",
			Tags: []*huma.Tag{{Name: "entitlement", Description: "Hak pakai modul"}},
			Contracts: func(c app.Contracts) {
				http.RegisterContracts(c, in.Access, in.Console, app.EntitlementKeys(in.Manifests))
			},
		}
	}),
)

type planBinder struct{ c *application.Console }

func (b planBinder) BindPlans(p PlanLookup) { b.c.BindPlans(p) }

type service struct {
	store  *postgres.Store
	access *application.Access
}

func (s *service) Check(ctx context.Context, module string, write bool) error {
	state, err := s.access.Today(ctx, module)
	if err != nil {
		return err
	}
	return decide(State(state), write)
}

func decide(state State, write bool) error {
	switch state {
	case Active:
		return nil
	case ReadOnly:
		if write {
			return ErrModuleReadOnly
		}
		return nil
	case NotActive:
		return ErrModuleNotActive
	}
	return ErrModuleNotActive
}

func (s *service) State(ctx context.Context, unit value.ID, module string, on value.Date) (State, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || unit == (value.ID{}) || (scope.Unit != unit && (scope.Unit != (value.ID{}) || !slices.Contains(scope.Units, unit))) {
		return NotActive, tenancy.ErrForbidden
	}
	scope.Unit, scope.Units, scope.Write = unit, nil, false
	rows, _, err := s.access.Calendar(tenancy.With(ctx, scope))
	if err != nil {
		return NotActive, err
	}
	state, _ := application.Select(rows, module, on)
	return State(state), nil
}

func (s *service) StudentCap(ctx context.Context, f value.ID, on value.Date) (int32, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || f == (value.ID{}) || scope.Foundation != f {
		return 0, tenancy.ErrForbidden
	}
	return s.store.Cap(ctx, f, on)
}

func (s *service) CheckStudentQuota(ctx context.Context, active, adding int32, on value.Date) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return tenancy.ErrForbidden
	}
	if active < 0 || adding < 1 || adding > 10000 {
		return fmt.Errorf("%w: invalid quota check counts", domain.ErrInvalidInput)
	}
	rows, _, err := s.access.Calendar(ctx)
	if err != nil {
		return err
	}
	state, a := application.Select(rows, "core", on)
	if err := decide(State(state), true); err != nil {
		return err
	}
	if scope.Foundation != a.Foundation {
		return tenancy.ErrForbidden
	}
	allowed := int64(active)+int64(adding) <= int64(a.Quota)
	if err := s.store.Record(ctx, a.Agreement, active, adding, allowed); err != nil {
		return err
	}
	if !allowed {
		return &QuotaError{Limit: a.Quota, Active: active, Adding: adding}
	}
	return nil
}

type seedInputs struct {
	fx.In
	Store  *postgres.Store
	Guards []ActivationGuard `group:"entitlement.guards"`
}
type seeder struct{ in seedInputs }

func (s *seeder) Seed(ctx context.Context, foundation, unit value.ID) error {
	return s.in.Store.Seed(ctx, foundation, unit, s.allow)
}
func (s *seeder) allow(ctx context.Context, tx pgx.Tx, key string, unit value.ID, start value.Date) error {
	ctx = context.WithValue(ctx, activationKey{}, tx)
	for _, guard := range s.in.Guards {
		if guard.Module() == key {
			if err := guard.Allow(ctx, unit, start); err != nil {
				return err
			}
		}
	}
	return nil
}

// RunNotices publishes entitlement.module_activated and entitlement.module_lapsed
// events once per activation on installations configured with CONSOLE_DATABASE_URL.
func RunNotices(ctx context.Context, consoleURL string, clock value.Clock) error {
	pool, err := db.OpenConsolePool(ctx, consoleURL, 1)
	if err != nil {
		return err
	}
	if pool.Pool == nil {
		return ErrConsoleUnconfigured
	}
	defer pool.Pool.Close()
	_, err = postgres.RunNotices(ctx, pool, clock)
	return err
}
