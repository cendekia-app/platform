// Package meals owns school meals.
package meals

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/cendekia-app/platform/apps/backend/modules/meals/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/meals/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

const Name = "meals"

var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "org", "people", "privacy", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool    *pgxpool.Pool           `optional:"true"`
	Privacy privacy.ChildProcessing `optional:"true"`
	Vault   people.Admissions       `optional:"true"`
	Org     org.Service             `optional:"true"`
}

type school struct {
	roster.Desk
	storage
}

func newService(in storage, desk roster.Desk) *a.Service {
	if in.Pool == nil {
		return nil
	}
	return &a.Service{Store: postgres.Store{Pool: in.Pool, Trail: desk.Audit, Privacy: in.Privacy, Vault: in.Vault}, School: school{desk, in}}
}

func (s school) Caller(ctx context.Context, permission string) (a.Caller, error) {
	var by a.Caller
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || scope.Support != "" || scope.Self || scope.Family() {
		return by, a.ErrOff
	}
	if err := s.Open(ctx, "meals.kitchen"); err != nil {
		if errors.Is(err, roster.ErrOff) {
			return by, a.ErrOff
		}
		return by, fmt.Errorf("open meals: %w", err)
	}
	if s.Privacy == nil || s.Org == nil {
		return by, roster.ErrUnavailable
	}
	unit, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return by, fmt.Errorf("find school: %w", err)
	}
	zone, err := time.LoadLocation(unit.TimeZone)
	if err != nil {
		return by, fmt.Errorf("school time: %w", err)
	}
	by.Now = s.Clock.Now().In(zone)
	by.Day, err = value.ParseDate(by.Now.In(zone).Format(time.DateOnly))
	if err != nil {
		return by, fmt.Errorf("school day: %w", err)
	}
	return s.officer(ctx, by, scope.Subject, permission)
}

func (s school) officer(ctx context.Context, by a.Caller, subject, permission string) (a.Caller, error) {
	var err error
	by.Account, err = value.ParseID(subject)
	if err != nil {
		return by, a.ErrAccount
	}
	by.Staff, err = s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || err == nil && by.Staff == (value.ID{}) {
		return by, a.ErrAccount
	}
	if err != nil {
		return by, fmt.Errorf("identify officer: %w", err)
	}
	f, err := s.Access.Filter(ctx, permission, by.Day)
	if errors.Is(err, access.ErrForbidden) {
		return by, a.ErrRestricted
	}
	if err != nil {
		return by, fmt.Errorf("check meal access: %w", err)
	}
	if !f.All {
		return by, a.ErrRestricted
	}
	if permission == a.ReadMealAllergies {
		if s.Vault == nil || s.Open(ctx, "people.biodata") != nil {
			return by, a.ErrRestricted
		}
		health, e := s.Access.Filter(ctx, "people.sensitive_biodata.read", by.Day)
		if e != nil || !health.All {
			return by, a.ErrRestricted
		}
	}
	return by, nil
}

func (s school) Classes(ctx context.Context, day value.Date, groups []d.ClassPortions) (map[value.ID]string, error) {
	names := make(map[value.ID]string, len(groups))
	for _, g := range groups {
		row, err := s.Terms.Class(ctx, g.Group, day)
		if errors.Is(err, roster.ErrNotFound) {
			return nil, d.ErrInvalid
		}
		if err != nil {
			return nil, fmt.Errorf("check meal class: %w", err)
		}
		names[g.Group] = row.Name
	}
	return names, nil
}

func (s school) Enrolled(ctx context.Context, group value.ID, day value.Date) ([]a.Pupil, error) {
	if _, err := s.Terms.Class(ctx, group, day); err != nil {
		return nil, a.ErrRestricted
	}
	pupils, err := s.Pupils(ctx, group, day)
	if err != nil {
		return nil, fmt.Errorf("list meal class: %w", err)
	}
	active := make([]a.Pupil, 0, len(pupils))
	for _, p := range pupils {
		if p.Active {
			active = append(active, a.Pupil{ID: p.ID, Name: p.Name})
		}
	}
	return active, nil
}
