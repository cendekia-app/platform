// Package procurement owns buying and keeping goods.
package procurement

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

const Name = "procurement"

var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "notify", "org", "people"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type school struct {
	fx.In
	Clock     value.Clock
	Pool      *pgxpool.Pool    `optional:"true"`
	Flags     *flag.Store      `optional:"true"`
	Access    access.Service   `optional:"true"`
	Audit     audit.Service    `optional:"true"`
	Org       org.Service      `optional:"true"`
	Notices   notify.Service   `optional:"true"`
	Workforce people.Workforce `optional:"true"`
}

func newService(s school) *application.Service {
	if s.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: s.Pool, Trail: s.Audit, Notices: s.Notices}, School: s}
}

func (s school) Caller(ctx context.Context, permission string, goods bool) (application.Caller, error) {
	var by application.Caller
	if s.Flags == nil || s.Access == nil || s.Audit == nil || s.Org == nil || s.Workforce == nil {
		return by, domain.ErrUnavailable
	}
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Family() || scope.Unit == (value.ID{}) {
		return by, domain.ErrForbidden
	}
	if err := s.open(ctx, scope.Unit, permission, goods); err != nil {
		return by, err
	}
	by.At = s.Clock.Now()
	var err error
	by.Today, err = s.day(ctx, scope.Unit, &by)
	if err != nil {
		return by, err
	}
	return s.officer(ctx, by, permission, scope.Subject)
}

func (s school) open(ctx context.Context, unitID value.ID, permission string, goods bool) error {
	key := "procurement.purchasing"
	if goods {
		key = "procurement.inventory"
	} else if strings.HasPrefix(permission, "procurement.repair.") || permission == application.PlanMaintenance {
		key = "procurement.repairs"
	}
	on, err := s.Flags.Enabled(ctx, key, unitID, false)
	if err != nil {
		return fmt.Errorf("check school procurement flag: %w", err)
	}
	if !on {
		return domain.ErrOff
	}
	return nil
}

func (s school) day(ctx context.Context, id value.ID, by *application.Caller) (value.Date, error) {
	unit, err := s.Org.Unit(ctx, id)
	if err != nil {
		return value.Date{}, fmt.Errorf("find school: %w", err)
	}
	zone, err := time.LoadLocation(unit.TimeZone)
	if err != nil {
		return value.Date{}, fmt.Errorf("load school time zone: %w", err)
	}
	by.UnitName = unit.Name
	return value.ParseDate(by.At.In(zone).Format(time.DateOnly))
}

func (s school) officer(ctx context.Context, by application.Caller, permission, subject string) (application.Caller, error) {
	var err error
	by.Account, err = value.ParseID(subject)
	if err != nil {
		return by, domain.ErrStaff
	}
	by.Staff, err = s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || err == nil && by.Staff == (value.ID{}) {
		return by, domain.ErrStaff
	}
	if err != nil {
		return by, fmt.Errorf("identify officer: %w", err)
	}
	f, err := s.Access.Filter(ctx, permission, by.Today)
	if errors.Is(err, access.ErrForbidden) {
		return by, domain.ErrForbidden
	}
	if err != nil {
		return by, fmt.Errorf("limit school register: %w", err)
	}
	if !f.All && (permission != application.ListPurchases && permission != application.ListRepairs || f.HolderStaff == nil || *f.HolderStaff != by.Staff) {
		return by, domain.ErrForbidden
	}
	by.All = f.All
	return by, nil
}

func (s school) Staff(ctx context.Context, on value.Date) ([]domain.ProcurementStaff, error) {
	rows, err := s.Workforce.StaffOn(ctx, on)
	if err != nil {
		return nil, fmt.Errorf("list current school staff: %w", err)
	}
	out := make([]domain.ProcurementStaff, len(rows))
	for i, r := range rows {
		out[i] = domain.ProcurementStaff{ID: r.ID, Name: r.FullName}
	}
	return out, nil
}

func (s school) Seen(ctx context.Context, operation, kind string, ids []value.ID) error {
	if err := s.Audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "procurement." + kind, TargetIDs: ids}); err != nil {
		return fmt.Errorf("log procurement read: %w", err)
	}
	return nil
}
