// Package tahfizh owns Quran memorisation: circles, deposits (setoran), revision (murajaah) and juz exams (spec 0061).
package tahfizh

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "tahfizh"

// progress switches everything in this module on for a unit.
const progress = "tahfizh.progress"

// Module is the tahfizh module. Everything it serves stays behind progress.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "org", "people", "roster", "setting"}},
	setting.ProvideSeries(setting.SeriesDef{Code: postgres.Series, Title: "Syahadah tahfizh", DefaultFormat: "SYH-{SEQ:6}", DefaultReset: "never"}),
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
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Numbers: in.Numbers}, School: school{sources: owners, clock: clock, audit: in.Audit}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{school{sources: owners, clock: clock, audit: in.Audit}}}
}

// studentsAtOnce is what people.StudentsByIDs takes.
const studentsAtOnce = 500

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service `optional:"true"`
	People people.Service `optional:"true"`
	Units  org.Service    `optional:"true"`
	Roster roster.Service `optional:"true"`
	Terms  roster.Terms   `optional:"true"`
	Flags  *flag.Store    `optional:"true"`
}

// school implements application.School.
type school struct {
	sources
	clock value.Clock
	audit audit.Service
}

// open refuses a unit without the flag, and a build that lacks a module this one needs.
func (s school) open(ctx context.Context) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return scope, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, progress, scope.Unit, false)
	if err != nil {
		return scope, fmt.Errorf("read tahfizh flag: %w", err)
	}
	if !on {
		return scope, domain.ErrOff
	}
	if s.Access == nil || s.People == nil || s.Roster == nil || s.Terms == nil || s.audit == nil {
		return scope, domain.ErrUnavailable
	}
	return scope, nil
}

func (s school) Caller(ctx context.Context, permission string) (application.Caller, error) {
	by := application.Caller{At: s.clock.Now(), Today: value.Today(s.clock)}
	scope, err := s.open(ctx)
	if err != nil {
		return by, err
	}
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrNoStaff
	}
	if by.Staff, err = s.Access.CurrentStaff(ctx); err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("find caller: %w", err)
	}
	f, err := s.Access.Filter(ctx, permission, by.Today)
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("limit to circles: %w", err)
	}
	by.All, by.Classes = f.All, f.ClassGroups
	return by, nil
}

func (s school) Principal(ctx context.Context, permission string) (application.Caller, error) {
	me, err := s.Caller(ctx, permission)
	if err != nil {
		return me, err
	}
	roles, err := s.Access.CurrentRoles(ctx)
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return me, fmt.Errorf("read principal role: %w", err)
	}
	if err != nil || !me.All || me.Staff == (value.ID{}) || !slices.Contains(roles, "principal") {
		return me, application.ErrPrincipal
	}
	staff, err := s.People.Staff(ctx, me.Staff, me.Today)
	if err != nil && !errors.Is(err, people.ErrNotFound) {
		return me, fmt.Errorf("read principal assignment: %w", err)
	}
	if err != nil || !slices.Contains(staff.Positions, "principal") {
		return me, application.ErrPrincipal
	}
	return me, nil
}

func (s school) Signer(ctx context.Context, on value.Date) (application.Signer, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Units == nil {
		return application.Signer{}, domain.ErrUnavailable
	}
	head, err := s.Units.LetterheadOn(ctx, scope.Unit, on)
	if err != nil {
		return application.Signer{}, fmt.Errorf("read signatory: %w", err)
	}
	name, number := head.Principal()
	return application.Signer{School: head.Unit.Name, Principal: name, StaffNumber: number}, nil
}

func (s school) Led(ctx context.Context, me application.Caller) ([]application.Named, error) {
	out := []application.Named{}
	for _, id := range me.Classes {
		class, err := s.Terms.Class(ctx, id, me.Today)
		if errors.Is(err, roster.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read class: %w", err)
		}
		out = append(out, application.Named{ID: class.ID, Name: class.Name})
	}
	return out, nil
}

func (s school) Pupils(ctx context.Context, class value.ID, on value.Date) ([]application.Named, error) {
	ids, err := s.Roster.StudentsIn(ctx, class, on)
	if err != nil {
		return nil, fmt.Errorf("read class: %w", err)
	}
	return s.Students(ctx, ids)
}

func (s school) ClassOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	class, err := s.Roster.ClassGroupOf(ctx, student, on)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return value.ID{}, nil
	}
	if err != nil {
		return class, fmt.Errorf("find class: %w", err)
	}
	return class, nil
}

func (s school) Students(ctx context.Context, ids []value.ID) ([]application.Named, error) {
	out := []application.Named{}
	for some := range slices.Chunk(ids, studentsAtOnce) {
		rows, err := s.People.StudentsByIDs(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read pupils: %w", err)
		}
		for _, r := range rows {
			out = append(out, application.Named{ID: r.ID, Name: r.FullName})
		}
	}
	slices.SortFunc(out, func(a, b application.Named) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
	})
	return out, nil
}

func (s school) CanTeach(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check teacher: %w", err)
	}
	return nil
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

func (s school) Seen(ctx context.Context, operation string, pupils []value.ID) error {
	if len(pupils) == 0 {
		return nil
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "people.student", TargetIDs: pupils, TargetCount: int32(min(len(pupils), math.MaxInt32))}); err != nil { //nolint:gosec // bounded by the line above
		return fmt.Errorf("record tahfizh read: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ school }

func (f familySchool) Open(ctx context.Context) (value.Date, error) {
	scope, err := f.open(ctx)
	if err == nil && !scope.Family() {
		err = domain.ErrOff
	}
	return value.Today(f.clock), err
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
