// Package course owns courses (LKP, bimbel) and equivalency programmes (PKBM): programmes, groups with rolling intake,
// sessions per tutor and certificates (spec 0065).
package course

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "course"

const (
	programmes        = "course.programmes"
	certificateSeries = "course.certificate"
)

// Module is the course module. Everything it serves stays behind programmes.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "org", "people", "roster", "setting"}},
	setting.ProvideSeries(setting.SeriesDef{Code: certificateSeries, Title: "Sertifikat kursus", DefaultFormat: "SK/{YYYY}/{SEQ:4}", DefaultReset: "yearly"}),
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool    *pgxpool.Pool   `optional:"true"`
	Audit   audit.Service   `optional:"true"`
	Numbers setting.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners school) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Numbers: in.Numbers, Series: certificateSeries}, School: owners}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, desk roster.Desk) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool}, School: familySchool{desk}}
}

func open(ctx context.Context, desk roster.Desk) error {
	err := desk.Open(ctx, programmes)
	switch {
	case errors.Is(err, roster.ErrOff):
		return domain.ErrOff
	case errors.Is(err, roster.ErrUnavailable):
		return domain.ErrUnavailable
	case err != nil:
		return fmt.Errorf("open courses: %w", err)
	}
	return nil
}

// school implements application.School.
type school struct {
	fx.In
	Desk   roster.Desk
	Units  org.Service       `optional:"true"`
	People people.Identities `optional:"true"`
}

func (s school) Caller(ctx context.Context, permission string) (application.Caller, error) {
	if err := open(ctx, s.Desk); err != nil {
		return application.Caller{}, err
	}
	if s.Units == nil || s.People == nil {
		return application.Caller{}, domain.ErrUnavailable
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Caller{}, domain.ErrNoStaff
	}
	by, err := s.Desk.Caller(ctx, permission)
	if err != nil {
		return application.Caller{}, fmt.Errorf("find caller: %w", err)
	}
	return application.Caller{Account: account, Staff: by.Staff, At: by.At, Today: value.DayOf(by.At), All: by.All}, nil
}

func (s school) Student(ctx context.Context, id value.ID) error {
	found, err := s.Desk.PupilsByID(ctx, []value.ID{id})
	if err != nil {
		return fmt.Errorf("find learner: %w", err)
	}
	if !found[id].Active {
		return domain.ErrNotFound
	}
	return nil
}

func (s school) Names(ctx context.Context, students []value.ID) (map[value.ID]string, error) {
	found, err := s.Desk.PupilsByID(ctx, students)
	if err != nil {
		return nil, fmt.Errorf("name learners: %w", err)
	}
	out := make(map[value.ID]string, len(found))
	for id, p := range found {
		out[id] = p.Name
	}
	return out, nil
}

func (s school) Person(ctx context.Context, student value.ID) (application.Person, error) {
	rows, err := s.People.Identities(ctx, []value.ID{student})
	if err != nil {
		return application.Person{}, fmt.Errorf("read learner: %w", err)
	}
	if len(rows) == 0 {
		return application.Person{}, domain.ErrNotFound
	}
	out := application.Person{Name: rows[0].Name, BirthPlace: rows[0].BirthPlace}
	if !rows[0].BornOn.IsZero() {
		out.BornOn = &rows[0].BornOn
	}
	return out, nil
}

func (s school) CanTeach(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.Desk.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check tutor: %w", err)
	}
	return nil
}

func (s school) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	names, err := s.Desk.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name tutors: %w", err)
	}
	return names, nil
}

func (s school) Letterhead(ctx context.Context, on value.Date) (application.Letterhead, error) {
	scope, _ := tenancy.From(ctx)
	l, err := s.Units.LetterheadOn(ctx, scope.Unit, on)
	if err != nil {
		return application.Letterhead{}, fmt.Errorf("read letterhead: %w", err)
	}
	out := application.Letterhead{School: l.Unit.Name, Number: l.SchoolNumber(), Address: strings.Join(l.AddressLines, ", "), Place: l.Place()}
	out.Principal, out.PrincipalNumber = l.Principal()
	return out, nil
}

func (s school) Seen(ctx context.Context, operation string, students []value.ID) error {
	if err := s.Desk.Seen(ctx, operation, "people.student", students); err != nil {
		return fmt.Errorf("log read of learners: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ desk roster.Desk }

func (f familySchool) Open(ctx context.Context) (value.Date, error) {
	today := value.Today(f.desk.Clock)
	if err := open(ctx, f.desk); err != nil {
		return today, err
	}
	if scope, _ := tenancy.From(ctx); !scope.Family() {
		return today, domain.ErrOff
	}
	return today, nil
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.desk.Audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
