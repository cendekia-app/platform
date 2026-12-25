// Package vocational owns what a vocational school (SMK) does with the world of work: internships (PKL) at partners,
// competency tests (UKK) and vacancies (spec 0066).
package vocational

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "vocational"

const internships = "vocational.internships"

// Module is the vocational module. Everything it serves stays behind internships.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, desk roster.Desk) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{desk}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, desk roster.Desk) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{desk}}
}

func open(ctx context.Context, desk roster.Desk) error {
	err := desk.Open(ctx, internships)
	switch {
	case errors.Is(err, roster.ErrOff):
		return domain.ErrOff
	case errors.Is(err, roster.ErrUnavailable):
		return domain.ErrUnavailable
	case err != nil:
		return fmt.Errorf("open vocational: %w", err)
	}
	return nil
}

// school implements application.School.
type school struct{ desk roster.Desk }

func (s school) Caller(ctx context.Context, permission string) (application.Caller, error) {
	if err := open(ctx, s.desk); err != nil {
		return application.Caller{}, err
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Caller{}, domain.ErrNoStaff
	}
	by, err := s.desk.Caller(ctx, permission)
	if err != nil {
		return application.Caller{}, fmt.Errorf("find caller: %w", err)
	}
	return application.Caller{Account: account, Staff: by.Staff, At: by.At, Today: value.DayOf(by.At), All: by.All}, nil
}

func (s school) Active(ctx context.Context, students []value.ID) (map[value.ID]bool, error) {
	found, err := s.desk.PupilsByID(ctx, students)
	if err != nil {
		return nil, fmt.Errorf("find pupils: %w", err)
	}
	out := make(map[value.ID]bool, len(found))
	for id, p := range found {
		out[id] = p.Active
	}
	return out, nil
}

func (s school) Names(ctx context.Context, students []value.ID) (map[value.ID]string, error) {
	found, err := s.desk.PupilsByID(ctx, students)
	if err != nil {
		return nil, fmt.Errorf("name pupils: %w", err)
	}
	out := make(map[value.ID]string, len(found))
	for id, p := range found {
		out[id] = p.Name
	}
	return out, nil
}

func (s school) Card(ctx context.Context, student value.ID, on value.Date) (application.Card, error) {
	found, err := s.desk.People.StudentsByIDs(ctx, []value.ID{student})
	if err != nil || len(found) == 0 {
		return application.Card{}, fmt.Errorf("read pupil: %w", errors.Join(err, domain.ErrNotFound))
	}
	out := application.Card{NISN: found[0].NISN}
	class, err := s.desk.Roster.ClassGroupOf(ctx, student, on)
	if errors.Is(err, roster.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("find class: %w", err)
	}
	info, err := s.desk.Terms.Class(ctx, class, on)
	if err != nil {
		return out, fmt.Errorf("read class: %w", err)
	}
	out.Class = info.Name
	return out, nil
}

func (s school) CanSupervise(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.desk.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check supervisor: %w", err)
	}
	return nil
}

func (s school) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	return staffNames(ctx, s.desk, staff)
}

func staffNames(ctx context.Context, desk roster.Desk, staff []value.ID) (map[value.ID]string, error) {
	names, err := desk.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name supervisors: %w", err)
	}
	return names, nil
}

func (s school) Seen(ctx context.Context, operation string, students []value.ID) error {
	if err := s.desk.Seen(ctx, operation, "people.student", students); err != nil {
		return fmt.Errorf("log read of pupils: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ desk roster.Desk }

func (f familySchool) Open(ctx context.Context) (application.Relative, error) {
	if err := open(ctx, f.desk); err != nil {
		return application.Relative{}, err
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil || !scope.Family() {
		return application.Relative{}, domain.ErrOff
	}
	at := f.desk.Clock.Now()
	return application.Relative{Account: account, Pupil: scope.Self, At: at, Today: value.DayOf(at)}, nil
}

// StaffNames reads the unit's staff, which concerns no child.
func (f familySchool) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	return staffNames(tenancy.UnitOnly(ctx), f.desk, staff)
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.desk.Audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
