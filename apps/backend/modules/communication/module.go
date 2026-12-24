// Package communication owns announcements and teacher-guardian messages with service hours, and the news shown on
// school websites.
package communication

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "communication"

// announcementsFlag switches announcements on for a unit (0034).
const announcementsFlag = "communication.announcements"

// Module is the communication module.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "people", "roster", "audit"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, Desk: desk{sources: owners, clock: clock}}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service `optional:"true"`
	People people.Service `optional:"true"`
	Terms  roster.Terms   `optional:"true"`
	Flags  *flag.Store    `optional:"true"`
}

type desk struct {
	sources
	clock value.Clock
}

func (s desk) Caller(ctx context.Context) (application.Caller, error) {
	by := application.Caller{At: s.clock.Now()}
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return by, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, announcementsFlag, scope.Unit, false)
	if err != nil {
		return by, fmt.Errorf("read announcement flag: %w", err)
	}
	if !on {
		return by, domain.ErrOff
	}
	if s.Access == nil || s.People == nil || s.Terms == nil {
		return by, domain.ErrUnavailable
	}
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) {
		return by, nil
	}
	if err != nil {
		return by, fmt.Errorf("find caller: %w", err)
	}
	by.Staff = &staff
	return by, nil
}

func (s desk) Reach(ctx context.Context, permission string) (domain.Reach, error) {
	f, err := s.Access.Filter(ctx, permission, value.Today(s.clock))
	if errors.Is(err, access.ErrForbidden) {
		return domain.Reach{}, nil
	}
	if err != nil {
		return domain.Reach{}, fmt.Errorf("limit to classes: %w", err)
	}
	return domain.Reach{All: f.All, Classes: f.ClassGroups}, nil
}

func (s desk) ClassName(ctx context.Context, class value.ID) (string, error) {
	c, err := s.Terms.Class(ctx, class, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return "", &domain.FieldError{Field: "body.classGroupId", Message: "Pilih kelas dari daftar"}
	}
	if err != nil {
		return "", fmt.Errorf("read class: %w", err)
	}
	return c.Name, nil
}

func (s desk) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool}, School: familySchool{owners.Flags}}
}

// familySchool implements application.FamilySchool.
type familySchool struct{ flags *flag.Store }

func (f familySchool) Open(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Family() || f.flags == nil {
		return domain.ErrOff
	}
	on, err := f.flags.Enabled(ctx, announcementsFlag, scope.Unit, false)
	if err != nil {
		return fmt.Errorf("read announcement flag: %w", err)
	}
	if !on {
		return domain.ErrOff
	}
	return nil
}
