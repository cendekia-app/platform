// Package transport owns school transport.
package transport

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/transport/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/transport/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

const Name = "transport"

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
	Staff   people.Workforce        `optional:"true"`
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
	return &a.Service{Store: postgres.Store{Pool: in.Pool, Trail: desk.Audit, Privacy: in.Privacy}, School: school{desk, in}}
}

func (s school) Caller(ctx context.Context, permission string) (a.Caller, error) {
	var by a.Caller
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || scope.Self || scope.Family() != (permission == a.ChildRides) {
		return by, a.ErrOff
	}
	if err := s.Open(ctx, "transport.shuttle"); err != nil {
		if errors.Is(err, roster.ErrOff) {
			return by, a.ErrOff
		}
		return by, fmt.Errorf("open transport: %w", err)
	}
	if scope.Family() {
		return by, nil
	}
	if s.Privacy == nil || s.Staff == nil || s.Org == nil {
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
	by.Now = s.Clock.Now()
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
		return by, d.ErrCrew
	}
	if err != nil {
		return by, fmt.Errorf("limit routes: %w", err)
	}
	if !f.All && (f.HolderStaff == nil || *f.HolderStaff != by.Staff) {
		return by, d.ErrCrew
	}
	by.All = f.All
	return by, nil
}

func (s school) Crew(ctx context.Context, day value.Date, plan *d.ShuttlePlan) ([]d.ShuttlePerson, error) {
	rows, err := s.Staff.StaffOn(ctx, day)
	if err != nil {
		return nil, fmt.Errorf("read staff: %w", err)
	}
	out := make([]d.ShuttlePerson, 0, len(rows))
	for _, staff := range rows {
		out = append(out, d.ShuttlePerson{ID: staff.ID, Name: staff.FullName})
	}
	if plan == nil {
		return out, nil
	}
	for _, id := range []value.ID{plan.DriverID, plan.AttendantID} {
		if !slices.ContainsFunc(rows, func(x people.StaffInfo) bool { return x.ID == id }) {
			return nil, d.ErrInvalid
		}
	}
	allowed, err := s.Access.HoldersOf(ctx, a.DepartShuttle, access.Target{HolderStaff: &plan.AttendantID, On: day})
	if err != nil {
		return nil, fmt.Errorf("check assignment: %w", err)
	}
	if !slices.Contains(allowed, plan.AttendantID) {
		return nil, d.ErrInvalid
	}
	return out, nil
}

func (s school) Pupils(ctx context.Context, ids []value.ID, onTrip map[value.ID]bool) (map[value.ID]string, error) {
	rows, err := s.PupilsByID(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read pupils: %w", err)
	}
	names := map[value.ID]string{}
	for id, p := range rows {
		if p.Active || onTrip[id] {
			names[id] = p.Name
		}
	}
	return names, nil
}

func (s school) Seen(ctx context.Context, op string, ids []value.ID) error {
	if op == "childRides" {
		return audit.RecordChildRead(ctx, s.Audit, op)
	}
	if err := s.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "people.student", TargetIDs: ids}); err != nil {
		return fmt.Errorf("log transport read: %w", err)
	}
	return nil
}
