// Package preschool owns a kindergarten's day: who may collect a child and who did, daily notes to guardians and
// observations of development (spec 0060).
package preschool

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
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "preschool"

// dailyCare switches everything in this module on for a unit.
const dailyCare = "preschool.daily_care"

// Module is the preschool module. Everything it serves stays behind dailyCare.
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
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{sources: owners, clock: clock, audit: in.Audit}}
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{school{sources: owners, clock: clock, audit: in.Audit}}}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service `optional:"true"`
	People people.Service `optional:"true"`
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
	on, err := s.Flags.Enabled(ctx, dailyCare, scope.Unit, false)
	if err != nil {
		return scope, fmt.Errorf("read preschool flag: %w", err)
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
		return by, fmt.Errorf("limit to classes: %w", err)
	}
	by.All, by.Classes = f.All, f.ClassGroups
	return by, nil
}

func (s school) Classes(ctx context.Context, today value.Date) ([]application.Named, error) {
	term, err := s.Roster.CurrentSemester(ctx, today)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find semester: %w", err)
	}
	rows, err := s.Terms.YearClasses(ctx, term.SchoolYearID, today)
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	out := make([]application.Named, len(rows))
	for i, c := range rows {
		out[i] = application.Named{ID: c.ID, Name: c.Name}
	}
	return out, nil
}

func (s school) Pupils(ctx context.Context, class value.ID, on value.Date) ([]application.Named, error) {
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
	out := make([]application.Named, len(rows))
	for i, r := range rows {
		out[i] = application.Named{ID: r.ID, Name: r.FullName}
	}
	slices.SortFunc(out, func(a, b application.Named) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
	})
	return out, nil
}

func (s school) ClassOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error) {
	class, err := s.Roster.ClassGroupOf(ctx, student, on)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return class, domain.ErrNotFound
	}
	if err != nil {
		return class, fmt.Errorf("find class: %w", err)
	}
	return class, nil
}

func (s school) Guardians(ctx context.Context, student value.ID, on value.Date) ([]domain.Guardian, error) {
	linked, err := s.People.GuardiansOf(ctx, student)
	if err != nil {
		return nil, fmt.Errorf("read guardians: %w", err)
	}
	pairs := make([]people.ChildGuardian, len(linked))
	for i, g := range linked {
		pairs[i] = people.ChildGuardian{Student: student, Guardian: g.ID}
	}
	verified, err := s.People.GuardianAuthorities(ctx, pairs, on)
	if err != nil {
		return nil, fmt.Errorf("check guardians: %w", err)
	}
	out := make([]domain.Guardian, len(linked))
	for i, g := range linked {
		_, ok := verified[pairs[i]]
		out[i] = domain.Guardian{ID: g.ID, Name: g.FullName, Relationship: g.Relationship, Verified: ok}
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
	return application.Term{First: info.StartsOn, Last: info.EndsOn}, nil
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
		return fmt.Errorf("record preschool read: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ school }

func (f familySchool) Open(ctx context.Context) (application.Parent, error) {
	scope, err := f.open(ctx)
	if err != nil {
		return application.Parent{}, err
	}
	if !scope.Family() || scope.Self {
		return application.Parent{}, domain.ErrOff
	}
	account, err := value.ParseID(scope.Subject)
	if err != nil {
		return application.Parent{}, domain.ErrOff
	}
	return application.Parent{Account: account, Guardian: scope.Guardian, Child: scope.Child, At: f.clock.Now(), Today: value.Today(f.clock)}, nil
}

func (f familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, f.audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
