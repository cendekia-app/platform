// Package grading owns the gradebook and report cards: assessments, scores, remedial work, descriptions and what a
// school hands to a family at the end of a semester.
package grading

import (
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
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "grading"

// Module is the grading module. Everything it serves stays behind academic.ReportsFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"academic", "access", "attendance", "audit", "entitlement", "org", "people", "roster"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
	fx.Provide(fx.Annotate(func(s *application.Service) []export.Source {
		return []export.Source{application.ScoreExport{Service: s}}
	},
		fx.ResultTags(`group:"export.sources,flatten"`))),
	fx.Provide(fx.Annotate(func() roster.RolloverChecker { return unreported{} }, fx.ResultTags(`group:"roster.rollover_checks"`))),
	fx.Provide(fx.Annotate(func(s *application.Service, in storage) intake { return intake{s, in.Audit} }, fx.As(new(Intake)))),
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
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{sources: owners, clock: clock, audit: in.Audit}}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access   access.Service      `optional:"true"`
	Units    org.Service         `optional:"true"`
	People   people.Service      `optional:"true"`
	Roster   roster.Service      `optional:"true"`
	Terms    roster.Terms        `optional:"true"`
	Teachers academic.Teaching   `optional:"true"`
	Absent   attendance.Absences `optional:"true"`
	Flags    *flag.Store         `optional:"true"`
}

type school struct {
	sources
	clock value.Clock
	audit audit.Service
}

// Caller returns the signed-in person once the unit uses report cards. A reader may have no staff record.
func (s school) Caller(ctx context.Context) (domain.Person, error) {
	by := domain.Person{At: s.clock.Now()}
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return by, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, academic.ReportsFlag, scope.Unit, false)
	if err != nil {
		return by, fmt.Errorf("read report flag: %w", err)
	}
	if !on {
		return by, domain.ErrOff
	}
	if s.Access == nil || s.Units == nil || s.People == nil || s.Roster == nil || s.Terms == nil || s.Teachers == nil || s.Absent == nil {
		return by, domain.ErrUnavailable
	}
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrNoStaff
	}
	by.Staff, err = s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) {
		return by, nil
	}
	if err != nil {
		return by, fmt.Errorf("find caller: %w", err)
	}
	return by, nil
}

func (s school) Reach(ctx context.Context, permission string, on value.Date) (application.Reach, error) {
	f, err := s.Access.Filter(ctx, permission, on)
	if errors.Is(err, access.ErrForbidden) {
		return application.Reach{}, nil
	}
	if err != nil {
		return application.Reach{}, fmt.Errorf("limit to classes: %w", err)
	}
	return application.Reach{All: f.All, Classes: f.ClassGroups}, nil
}

func (s school) Term(ctx context.Context, semester value.ID) (application.Term, error) {
	var out application.Term
	info, err := s.Terms.Semester(ctx, semester)
	if errors.Is(err, roster.ErrNotFound) {
		return out, domain.ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("read semester: %w", err)
	}
	out = application.Term{ID: info.ID, SchoolYear: info.SchoolYearID, YearName: info.SchoolYearName, Number: info.Number, First: info.StartsOn, Last: info.EndsOn, On: info.EndsOn}
	if today := value.Today(s.clock); today.Before(out.On) {
		out.On = today
	}
	if out.On.Before(out.First) {
		out.On = out.First
	}
	classes, err := s.Terms.YearClasses(ctx, out.SchoolYear, out.On)
	if err != nil {
		return out, fmt.Errorf("read classes: %w", err)
	}
	out.Classes = make([]application.Class, len(classes))
	for i, c := range classes {
		out.Classes[i] = application.Class{ID: c.ID, Name: c.Name, Grade: c.Grade, Homeroom: c.Homeroom}
	}
	return out, nil
}

func (s school) Teaching(ctx context.Context, f application.TeachingFilter) ([]application.Teaching, error) {
	rows, err := s.Teachers.Teaching(ctx, academic.TeachingFilter{ID: f.ID, Year: f.Year, Class: f.Class, Staff: f.Staff})
	if err != nil {
		return nil, fmt.Errorf("read teaching: %w", err)
	}
	out := make([]application.Teaching, len(rows))
	for i, r := range rows {
		out[i] = application.Teaching{ID: r.ID, SchoolYear: r.SchoolYear, Class: r.Class, Staff: r.Staff, Subject: r.Subject.Name, Category: r.Subject.Category, Reporting: r.Subject.Reporting}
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
		out[i] = application.Pupil{ID: r.ID, Name: r.FullName, NIS: r.NIS, NISN: r.NISN}
	}
	slices.SortFunc(out, func(a, b application.Pupil) int {
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.ID.String(), b.ID.String())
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

func (s school) Absences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]application.Absences, error) {
	rows, err := s.Absent.ClassAbsences(ctx, class, first, last)
	if err != nil {
		return nil, fmt.Errorf("read absences: %w", err)
	}
	out := make(map[value.ID]application.Absences, len(rows))
	for id, r := range rows {
		out[id] = application.Absences{Sick: r.Sick, Excused: r.Excused, Unexcused: r.Unexcused, Complete: r.Complete}
	}
	return out, nil
}

func (s school) Letterhead(ctx context.Context, on value.Date) (application.Letterhead, error) {
	scope, _ := tenancy.From(ctx)
	unit := scope.Unit
	if unit == (value.ID{}) && len(scope.Units) == 1 {
		unit = scope.Units[0]
	}
	l, err := s.Units.LetterheadOn(ctx, unit, on)
	if err != nil {
		return application.Letterhead{}, fmt.Errorf("read letterhead: %w", err)
	}
	out := application.Letterhead{Name: l.Unit.Name, Number: l.Unit.NPSN, Address: strings.Join(l.AddressLines, ", "), Place: place(l.AddressLines), Level: l.Unit.Level}
	if out.Number == "" {
		out.Number = l.Unit.NSM
	}
	for _, o := range l.Officials {
		if o.Position == "principal" {
			out.Principal, out.PrincipalID = o.Name, staffNumber(o.IdentifierKind, o.IdentifierValue)
			break
		}
	}
	return out, nil
}

// place is the regency or city of an address, without the word that says which it is.
func place(address []string) string {
	if len(address) == 0 {
		return ""
	}
	// The last line reads "regency, province postal code".
	name, _, _ := strings.Cut(address[len(address)-1], ",")
	for _, kind := range [...]string{"Kabupaten ", "Kab. ", "Kota "} {
		if rest, ok := strings.CutPrefix(name, kind); ok {
			return rest
		}
	}
	return name
}

func staffNumber(kind, number string) string {
	if kind == "" || number == "" {
		return ""
	}
	return strings.ToUpper(kind) + ". " + number
}

func (s school) StaffNumber(ctx context.Context, staff value.ID, on value.Date) (string, error) {
	info, err := s.People.Staff(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read staff number: %w", err)
	}
	if info.NIP != "" {
		return staffNumber("nip", info.NIP), nil
	}
	return staffNumber("nuptk", info.NUPTK), nil
}

func (s school) MayRead(ctx context.Context, student value.ID) error {
	err := s.Access.Can(ctx, application.ReadReports, access.Target{StudentID: &student})
	if errors.Is(err, access.ErrNotFound) || errors.Is(err, access.ErrForbidden) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check pupil: %w", err)
	}
	return nil
}

func (s school) Seen(ctx context.Context, operation string, pupils []value.ID) error {
	if len(pupils) == 0 {
		return nil
	}
	if s.audit == nil {
		return domain.ErrUnavailable
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "people.student", TargetIDs: pupils, TargetCount: int32(min(len(pupils), math.MaxInt32))}); err != nil {
		return fmt.Errorf("record report read: %w", err)
	}
	return nil
}

type unreported struct{}

// CheckRollover warns about pupils whose year closes without a report card (FR-015).
func (unreported) CheckRollover(ctx context.Context, tx pgx.Tx, cohort roster.RolloverCohort) ([]roster.RolloverCheck, error) {
	n, err := postgres.Unreported(ctx, tx, slices.Concat(cohort.Graduates, cohort.Continuing))
	if err != nil || n == 0 {
		return nil, err
	}
	return []roster.RolloverCheck{{Code: "reports_unpublished", Severity: "warning", Count: n}}, nil
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{school{sources: owners, clock: clock, audit: in.Audit}}}
}

// familySchool implements application.FamilySchool; it logs reads the way staff reads are logged.
type familySchool struct{ school }

func (f familySchool) Open(ctx context.Context) (value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Family() || f.Flags == nil {
		return value.ID{}, domain.ErrOff
	}
	on, err := f.Flags.Enabled(ctx, academic.ReportsFlag, scope.Unit, false)
	if err != nil {
		return value.ID{}, fmt.Errorf("read report flag: %w", err)
	}
	if !on {
		return value.ID{}, domain.ErrOff
	}
	return scope.Child, nil
}
