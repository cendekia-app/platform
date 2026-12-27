// Package learning owns the learning space (LMS): lesson plans with their materials, assignments and what pupils handed in.
package learning

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "learning"

// Module is the learning module. Everything it serves stays behind ClassWorkFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"academic", "access", "audit", "entitlement", "grading", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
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
	desk := school{sources: owners, clock: clock, audit: in.Audit}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, SendMarks: desk.send}, School: desk}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access   access.Service    `optional:"true"`
	People   people.Service    `optional:"true"`
	Roster   roster.Service    `optional:"true"`
	Terms    roster.Terms      `optional:"true"`
	Teachers academic.Teaching `optional:"true"`
	Books    grading.Intake    `optional:"true"`
	Flags    *flag.Store       `optional:"true"`
}

type school struct {
	sources
	clock value.Clock
	audit audit.Service
}

// open refuses a unit without class work, and a build that lacks a module learning needs.
func (s school) open(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return domain.ErrOff
	}
	for _, key := range [...]string{academic.ReportsFlag, ClassWorkFlag} {
		on, err := s.Flags.Enabled(ctx, key, scope.Unit, false)
		if err != nil {
			return fmt.Errorf("read class work flag: %w", err)
		}
		if !on {
			return domain.ErrOff
		}
	}
	if s.Access == nil || s.People == nil || s.Roster == nil || s.Terms == nil || s.Teachers == nil || s.Books == nil {
		return domain.ErrUnavailable
	}
	return nil
}

func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	by := application.Person{At: s.clock.Now()}
	if err := s.open(ctx); err != nil {
		return by, err
	}
	var err error
	if by.Staff, err = s.Access.CurrentStaff(ctx); err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("find caller: %w", err)
	}
	f, err := s.Access.Filter(ctx, permission, value.Today(s.clock))
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("limit class work: %w", err)
	}
	by.All = f.All
	return by, nil
}

func (s school) Teaching(ctx context.Context, f application.TeachingFilter) ([]application.Teaching, error) {
	rows, err := s.Teachers.Teaching(ctx, academic.TeachingFilter{ID: f.ID, Year: f.Year, Staff: f.Staff})
	if err != nil {
		return nil, fmt.Errorf("read teaching: %w", err)
	}
	out := make([]application.Teaching, len(rows))
	for i, r := range rows {
		out[i] = application.Teaching{ID: r.ID, SchoolYear: r.SchoolYear, Class: r.Class, Subject: r.Subject.ID, Staff: r.Staff}
	}
	return out, nil
}

func (s school) Term(ctx context.Context, semester value.ID) (application.Term, error) {
	info, err := s.Terms.Semester(ctx, semester)
	if errors.Is(err, roster.ErrNotFound) {
		return application.Term{}, domain.ErrNotFound
	}
	if err != nil {
		return application.Term{}, fmt.Errorf("read semester: %w", err)
	}
	classes, err := s.Terms.YearClasses(ctx, info.SchoolYearID, info.EndsOn)
	if err != nil {
		return application.Term{}, fmt.Errorf("read classes: %w", err)
	}
	out := application.Term{SchoolYear: info.SchoolYearID, First: info.StartsOn, Last: info.EndsOn, Classes: make(map[value.ID]string, len(classes))}
	for _, c := range classes {
		out.Classes[c.ID] = c.Name
	}
	return out, nil
}

func (s school) Pupils(ctx context.Context, class value.ID, on value.Date) ([]application.Pupil, error) {
	ids, err := s.Roster.StudentsIn(ctx, class, on)
	if err != nil {
		return nil, fmt.Errorf("read class: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.People.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read pupils: %w", err)
	}
	out := make([]application.Pupil, len(rows))
	for i, r := range rows {
		out[i] = application.Pupil{ID: r.ID, Name: r.FullName, NIS: r.NIS}
	}
	slices.SortFunc(out, func(a, b application.Pupil) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
	})
	return out, nil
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

// refusals translates what the grade book refuses.
var refusals = map[error]error{
	grading.ErrOff: domain.ErrOff, grading.ErrNotFound: domain.ErrNotFound, grading.ErrLocked: domain.ErrBookLocked,
	grading.ErrReportLocked: domain.ErrReportDone, grading.ErrNoScores: domain.ErrBookNoScore, grading.ErrBookFull: domain.ErrBookFull,
	grading.ErrUnavailable: domain.ErrUnavailable,
}

func (s school) send(ctx context.Context, tx pgx.Tx, m application.Marks) (int, error) {
	taken, err := s.Books.ReceiveIn(ctx, tx, grading.Incoming(m))
	if err == nil {
		return taken, nil
	}
	for theirs, ours := range refusals {
		if errors.Is(err, theirs) {
			return 0, ours
		}
	}
	var field *grading.FieldError
	if errors.As(err, &field) {
		return 0, &domain.FieldError{Field: field.Field, Message: field.Message}
	}
	return 0, fmt.Errorf("send marks: %w", err)
}

func (s school) Seen(ctx context.Context, operation string, pupils []value.ID) error {
	if len(pupils) == 0 {
		return nil
	}
	if s.audit == nil {
		return domain.ErrUnavailable
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "people.student", TargetIDs: pupils, TargetCount: int32(min(len(pupils), math.MaxInt32))}); err != nil {
		return fmt.Errorf("record class work read: %w", err)
	}
	return nil
}
