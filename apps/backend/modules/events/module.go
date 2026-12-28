// Package events owns school events.
package events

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
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/events/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/events/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/events/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

const Name = "events"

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
	if !ok || scope.Unit == (value.ID{}) || scope.Self || scope.Family() {
		return by, a.ErrOff
	}
	if err := s.Open(ctx, "events.programme"); err != nil {
		if errors.Is(err, roster.ErrOff) {
			return by, a.ErrOff
		}
		return by, fmt.Errorf("open events: %w", err)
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
		return by, d.ErrCommittee
	}
	if err != nil {
		return by, fmt.Errorf("check committee access: %w", err)
	}
	if !f.All && (f.HolderStaff == nil || *f.HolderStaff != by.Staff) {
		return by, d.ErrCommittee
	}
	by.All = f.All
	return by, nil
}

func (s school) Committee(ctx context.Context, day value.Date) ([]d.ProgrammeStaff, error) {
	staff, err := s.Staff.StaffOn(ctx, day)
	if err != nil {
		return nil, fmt.Errorf("committee staff: %w", err)
	}
	eligible := map[value.ID]bool{}
	{
		for _, role := range []string{"teacher", "homeroom_teacher", "operator", "principal"} {
			members, err := s.Access.MembersWithRole(ctx, role)
			if err != nil {
				return nil, fmt.Errorf("committee accounts: %w", err)
			}
			for _, id := range members {
				eligible[id] = true
			}
		}
	}
	out := make([]d.ProgrammeStaff, 0, len(staff))
	for _, o := range staff {
		if eligible[o.ID] {
			out = append(out, d.ProgrammeStaff{ID: o.ID, Name: o.FullName})
		}
	}
	return out, nil
}

func (s school) Authority(ctx context.Context, day value.Date, student, guardian value.ID) (value.ID, error) {
	pupils, err := s.Pupils(ctx, []value.ID{student})
	if err != nil {
		return value.ID{}, err
	}
	if pupils[student] == "" {
		return value.ID{}, a.ErrStudent
	}
	id, _, _, err := s.People.GuardianAuthority(ctx, student, guardian, day)
	if errors.Is(err, people.ErrNotFound) {
		return value.ID{}, a.ErrStudent
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("verify guardian authority: %w", err)
	}
	return id, nil
}

func (s school) Pupils(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	rows, err := s.PupilsByID(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read pupils: %w", err)
	}
	names := map[value.ID]string{}
	for id, p := range rows {
		if p.Active {
			names[id] = p.Name
		}
	}
	return names, nil
}

func (s school) Seen(ctx context.Context, operation string, ids []value.ID) error {
	if err := s.Audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "events.programme", TargetIDs: ids}); err != nil {
		return fmt.Errorf("audit school events read: %w", err)
	}
	return nil
}
