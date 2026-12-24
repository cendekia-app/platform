// Package admission owns admissions (SPMB): the front office intake with its waves, applications, the decision about a
// wave and the hand-over of accepted applicants to people. Families apply online (0039).
package admission

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "admission"

const (
	officeFlag = "admission.office"
	onlineFlag = "admission.online"
)

// Module is the admission module. Everything it serves stays behind the flags admission.office and admission.online.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "org", "people", "roster", "audit", "entitlement"}},
	fx.Provide(fx.Private, newService, newFamilies, http.NewHandler),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ParamTags(`optional:"true"`), fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool   *pgxpool.Pool     `optional:"true"`
	Audit  audit.Service     `optional:"true"`
	Pupils people.Admissions `optional:"true"`
	Files  Files             `optional:"true"`
}

// Files is private storage for the photos families send.
type Files = postgres.Files

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	out := &application.Service{Clock: clock, Store: in.store(), School: school{sources: owners, clock: clock, audit: in.Audit}}
	if in.Files != nil {
		out.Photos = postgres.Photos{Files: in.Files}
	}
	return out
}

func (in storage) store() postgres.Store {
	return postgres.Store{Pool: in.Pool, Audit: in.Audit, People: in.Pupils}
}

// newFamilies returns nil without a database, like newService.
func newFamilies(in storage, office *application.Service) *application.Families {
	if office == nil {
		return nil
	}
	return &application.Families{Store: postgres.Families{Store: in.store(), Files: in.Files}, Office: office}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service     `optional:"true"`
	People people.Service     `optional:"true"`
	Years  roster.IntakeYears `optional:"true"`
	Flags  *flag.Store        `optional:"true"`
	Org    org.Service        `optional:"true"`
}

type school struct {
	sources
	clock value.Clock
	audit audit.Service
}

// Caller returns the signed-in staff member once the unit uses admission.
func (s school) Caller(ctx context.Context) (domain.Person, error) {
	var by domain.Person
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return by, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, officeFlag, scope.Unit, false)
	if err != nil {
		return by, fmt.Errorf("read admission flag: %w", err)
	}
	if !on {
		return by, domain.ErrOff
	}
	if s.Access == nil || s.People == nil || s.Years == nil {
		return by, domain.ErrUnavailable
	}
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrNoStaff
	}
	by.At = s.clock.Now()
	by.Staff, err = s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || err == nil && by.Staff == (value.ID{}) {
		return by, domain.ErrNoStaff
	}
	return by, err
}

// Online returns ErrOff unless the unit runs its intake here and takes families online.
func (s school) Online(ctx context.Context, unit value.ID) error {
	if s.Flags == nil {
		return domain.ErrOff
	}
	for _, key := range []string{officeFlag, onlineFlag} {
		on, err := s.Flags.Enabled(ctx, key, unit, false)
		if err != nil {
			return fmt.Errorf("read admission flag: %w", err)
		}
		if !on {
			return domain.ErrOff
		}
	}
	return nil
}

func (s school) UnitName(ctx context.Context) (string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil {
		return "", domain.ErrUnavailable
	}
	unit, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return "", fmt.Errorf("name unit: %w", err)
	}
	return unit.Name, nil
}

func (s school) Year(ctx context.Context, year, grade value.ID) (domain.Year, error) {
	y, err := s.Years.IntakeYear(ctx, year, grade, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return domain.Year{}, &domain.FieldError{Field: "body.gradeLevelId", Message: "Pilih tahun ajaran dan tingkat kelas dari daftar"}
	}
	if err != nil {
		return domain.Year{}, fmt.Errorf("read intake year: %w", err)
	}
	return domain.Year{ID: year, Name: y.Name, Ended: y.Ended, Grade: grade, GradeName: y.GradeName, FirstGrade: y.FirstGrade}, nil
}

func (s school) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

func (s school) Seen(ctx context.Context, operation, kind string, records []value.ID) error {
	if len(records) == 0 {
		return nil
	}
	if s.audit == nil {
		return domain.ErrUnavailable
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: kind, TargetIDs: records, TargetCount: int32(min(len(records), 1<<30))}); err != nil {
		return fmt.Errorf("record admission read: %w", err)
	}
	return nil
}

// EraseApplications runs 0024/FR-013 and 0039/FR-011 with the reconcile login: it erases the details of children a closed wave did not turn
// into students. No schedule calls it before Fariz has decided the retention period.
func EraseApplications(ctx context.Context, url string, files Files) error {
	pool, err := db.OpenPool(ctx, url, Name, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	return postgres.EraseApplications(ctx, pool, files)
}
