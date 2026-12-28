// Package coop owns the cooperative and school shop: members, member savings, sales of uniforms and books, and profit
// sharing (spec 0071).
package coop

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "coop"

const (
	cooperative = "coop.cooperative"
	schoolGoods = "coop.school_goods"
)

// Module is the coop module. Everything it serves stays behind cooperative.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool    `optional:"true"`
	Audit audit.Service    `optional:"true"`
	Staff people.Workforce `optional:"true"`
}

func (s storage) store(clock value.Clock) postgres.Store {
	return postgres.Store{Pool: s.Pool, Book: ledger.NewBook(s.Pool, clock), Audit: s.Audit}
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, desk roster.Desk) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: in.store(desk.Clock), School: school{desk, in.Staff}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, desk roster.Desk) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: in.store(desk.Clock), School: familySchool{school{desk, in.Staff}}}
}

// school implements application.School.
type school struct {
	roster.Desk
	workforce people.Workforce
}

func (s school) open(ctx context.Context) error {
	err := s.Open(ctx, cooperative)
	switch {
	case errors.Is(err, roster.ErrOff):
		return domain.ErrOff
	case errors.Is(err, roster.ErrUnavailable) || err == nil && s.workforce == nil:
		return domain.ErrUnavailable
	}
	return err
}

func (s school) Caller(ctx context.Context, permission string) (application.Caller, error) {
	if err := s.open(ctx); err != nil {
		return application.Caller{}, err
	}
	by, err := s.Desk.Caller(ctx, permission)
	if err != nil {
		return application.Caller{}, err
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Caller{}, domain.ErrNoStaff
	}
	return application.Caller{Account: account, Staff: by.Staff, Unit: scope.Unit, At: by.At, Today: value.DayOf(by.At), All: by.All}, nil
}

func (s school) SchoolGoods(ctx context.Context) (bool, error) {
	scope, _ := tenancy.From(ctx)
	on, err := s.Flags.Enabled(ctx, schoolGoods, scope.Unit, false)
	if err != nil {
		return false, fmt.Errorf("read flag for school goods: %w", err)
	}
	return on, nil
}

func (s school) Classes(ctx context.Context, on value.Date) (map[value.ID]string, error) {
	rows, err := s.Spans.ReportSpans(ctx, on, on)
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	out := make(map[value.ID]string, len(rows))
	for _, r := range rows {
		out[r.Student] = r.Name
	}
	return out, nil
}

func (s school) PupilsByID(ctx context.Context, ids []value.ID) (map[value.ID]application.Pupil, error) {
	rows, err := s.Desk.PupilsByID(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name pupils: %w", err)
	}
	out := make(map[value.ID]application.Pupil, len(rows))
	for id, r := range rows {
		out[id] = application.Pupil{ID: id, Name: r.Name, Active: r.Active}
	}
	return out, nil
}

func (s school) Colleagues(ctx context.Context, on value.Date) ([]application.Colleague, error) {
	rows, err := s.workforce.StaffOn(ctx, on)
	if err != nil {
		return nil, fmt.Errorf("list staff: %w", err)
	}
	out := make([]application.Colleague, len(rows))
	for i, x := range rows {
		out[i] = application.Colleague{ID: x.ID, Name: x.FullName}
	}
	return out, nil
}

func (s school) Works(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check staff: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ school }

func (f familySchool) Open(ctx context.Context) (application.Parent, error) {
	if err := f.open(ctx); err != nil {
		return application.Parent{}, err
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil || !scope.Family() || scope.Self {
		return application.Parent{}, domain.ErrOff
	}
	return application.Parent{Account: account, Child: scope.Child, At: f.Clock.Now()}, nil
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.Audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
