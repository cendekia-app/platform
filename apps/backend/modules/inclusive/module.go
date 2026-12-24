// Package inclusive owns inclusive education: individual learning plans and the accommodations agreed for a pupil (spec 0064).
package inclusive

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "inclusive"

const learningPlans = "inclusive.learning_plans"

// Module is the inclusive module. Everything it serves stays behind learningPlans.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"academic", "access", "audit", "entitlement", "people", "roster"}},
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
func newService(in storage, desk roster.Desk, subjects sources) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{desk: desk, sources: subjects}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, desk roster.Desk) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{desk}}
}

type sources struct {
	fx.In
	Teaching academic.Teaching `optional:"true"`
}

// school implements application.School.
type school struct {
	desk roster.Desk
	sources
}

func open(ctx context.Context, desk roster.Desk) error {
	err := desk.Open(ctx, learningPlans)
	switch {
	case errors.Is(err, roster.ErrOff):
		return domain.ErrOff
	case errors.Is(err, roster.ErrUnavailable):
		return domain.ErrUnavailable
	case err != nil:
		return fmt.Errorf("open inclusive: %w", err)
	}
	return nil
}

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
	return application.Caller{Account: account, Staff: by.Staff, Unit: scope.Unit, At: by.At, Today: value.DayOf(by.At), All: by.All}, nil
}

func (s school) Pupils(ctx context.Context, today value.Date) ([]application.Pupil, error) {
	return s.pupils(ctx, today, func(value.ID) bool { return true })
}

func (s school) TaughtBy(ctx context.Context, staff value.ID, today value.Date) ([]application.Pupil, error) {
	term, err := s.desk.Roster.CurrentSemester(ctx, today)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find semester: %w", err)
	}
	classes, err := s.desk.Terms.YearClasses(ctx, term.SchoolYearID, today)
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	mine := map[value.ID]bool{}
	for _, c := range classes {
		mine[c.ID] = c.Homeroom != nil && *c.Homeroom == staff
	}
	if err := s.teaches(ctx, academic.TeachingFilter{Year: term.SchoolYearID, Staff: staff}, mine); err != nil {
		return nil, err
	}
	return s.pupils(ctx, today, func(class value.ID) bool { return mine[class] })
}

// teaches adds the classes of the subjects this person teaches. A unit without subjects has homeroom teachers only.
func (s school) teaches(ctx context.Context, f academic.TeachingFilter, classes map[value.ID]bool) error {
	if s.Teaching == nil {
		return nil
	}
	rows, err := s.Teaching.Teaching(ctx, f)
	if errors.Is(err, academic.ErrOff) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read who teaches: %w", err)
	}
	for _, r := range rows {
		classes[r.Class] = true
	}
	return nil
}

func (s school) pupils(ctx context.Context, today value.Date, in func(class value.ID) bool) ([]application.Pupil, error) {
	spans, err := s.desk.Spans.ReportSpans(ctx, today, today)
	if err != nil {
		return nil, fmt.Errorf("read classes of pupils: %w", err)
	}
	class, ids := map[value.ID]string{}, []value.ID{}
	for _, x := range spans {
		if in(x.Class) {
			class[x.Student] = x.Name
			ids = append(ids, x.Student)
		}
	}
	found, err := s.desk.PupilsByID(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name pupils: %w", err)
	}
	rows := make([]roster.Pupil, 0, len(found))
	for _, p := range found {
		if p.Active {
			rows = append(rows, p)
		}
	}
	slices.SortFunc(rows, roster.ByName)
	out := make([]application.Pupil, len(rows))
	for i, p := range rows {
		out[i] = application.Pupil{Named: application.Named{ID: p.ID, Name: p.Name}, Class: class[p.ID]}
	}
	return out, nil
}

func (s school) Student(ctx context.Context, id value.ID) (application.Named, error) {
	found, err := s.desk.PupilsByID(ctx, []value.ID{id})
	if err != nil {
		return application.Named{}, fmt.Errorf("name pupil: %w", err)
	}
	p, ok := found[id]
	if !ok {
		return application.Named{}, domain.ErrNotFound
	}
	return application.Named{ID: p.ID, Name: p.Name}, nil
}

func (s school) Guardians(ctx context.Context, student value.ID, on value.Date) ([]application.Guardian, error) {
	linked, err := s.desk.People.GuardiansOf(ctx, student)
	if err != nil {
		return nil, fmt.Errorf("read guardians: %w", err)
	}
	pairs := make([]people.ChildGuardian, len(linked))
	for i, g := range linked {
		pairs[i] = people.ChildGuardian{Student: student, Guardian: g.ID}
	}
	verified, err := s.desk.People.GuardianAuthorities(ctx, pairs, on)
	if err != nil {
		return nil, fmt.Errorf("check guardians: %w", err)
	}
	out := make([]application.Guardian, len(linked))
	for i, g := range linked {
		_, ok := verified[pairs[i]]
		out[i] = application.Guardian{ID: g.ID, Name: g.FullName, Verified: ok}
	}
	return out, nil
}

func (s school) Works(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.desk.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check staff: %w", err)
	}
	return nil
}

func (s school) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	names, err := s.desk.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("read staff: %w", err)
	}
	return names, nil
}

func (s school) Seen(ctx context.Context, operation string, students []value.ID) error {
	if err := s.desk.Seen(ctx, operation, "people.student", students); err != nil {
		return fmt.Errorf("log read of plans: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ desk roster.Desk }

func (f familySchool) Open(ctx context.Context) (application.Parent, error) {
	if err := open(ctx, f.desk); err != nil {
		return application.Parent{}, err
	}
	scope, _ := tenancy.From(ctx)
	account, err := value.ParseID(scope.Subject)
	if err != nil || !scope.Family() || scope.Self {
		return application.Parent{}, domain.ErrOff
	}
	at := f.desk.Clock.Now()
	return application.Parent{Account: account, At: at, Today: value.DayOf(at)}, nil
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.desk.Audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
