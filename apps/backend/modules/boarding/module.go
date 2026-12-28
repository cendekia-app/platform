// Package boarding owns life in the dormitories: rooms and beds, leave and return, and the health post (spec 0063).
package boarding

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
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "boarding"

// The health post needs both flags.
const (
	residence  = "boarding.residence"
	healthPost = "boarding.health_post"
)

// Module is the boarding module. Everything it serves stays behind residence.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "people"}},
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

// studentsAtOnce is what people.StudentsByIDs takes.
const studentsAtOnce = 500

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access  access.Service `optional:"true"`
	People  people.Service `optional:"true"`
	Genders people.Genders `optional:"true"`
	Flags   *flag.Store    `optional:"true"`
}

// school implements application.School.
type school struct {
	sources
	clock value.Clock
	audit audit.Service
}

// flagsOf lists what must be on for a permission.
func flagsOf(permission string) []string {
	switch permission {
	case application.ReadHealth, application.WriteHealth, application.ReadKeepers, application.NameKeepers:
		return []string{residence, healthPost}
	}
	return []string{residence}
}

// open refuses a unit without the flags, and a build that lacks a module this one needs.
func (s school) open(ctx context.Context, permission string) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return scope, domain.ErrOff
	}
	for _, key := range flagsOf(permission) {
		on, err := s.Flags.Enabled(ctx, key, scope.Unit, false)
		if err != nil {
			return scope, fmt.Errorf("read boarding flag: %w", err)
		}
		if !on {
			return scope, domain.ErrOff
		}
	}
	if s.Access == nil || s.People == nil || s.Genders == nil || s.audit == nil {
		return scope, domain.ErrUnavailable
	}
	return scope, nil
}

func (s school) Caller(ctx context.Context, permission string) (application.Caller, error) {
	by := application.Caller{At: s.clock.Now(), Today: value.Today(s.clock)}
	scope, err := s.open(ctx, permission)
	if err != nil {
		return by, err
	}
	by.Unit = scope.Unit
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrNoStaff
	}
	if by.Staff, err = s.Access.CurrentStaff(ctx); err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("find caller: %w", err)
	}
	f, err := s.Access.Filter(ctx, permission, by.Today)
	if err != nil && !errors.Is(err, access.ErrForbidden) {
		return by, fmt.Errorf("limit to dormitories: %w", err)
	}
	by.All = f.All
	return by, nil
}

func (s school) Students(ctx context.Context, ids []value.ID) ([]application.Named, error) {
	out := []application.Named{}
	for some := range slices.Chunk(ids, studentsAtOnce) {
		rows, err := s.People.StudentsByIDs(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read pupils: %w", err)
		}
		for _, r := range rows {
			out = append(out, application.Named{ID: r.ID, Name: r.FullName, Left: r.Status != "active"})
		}
	}
	slices.SortFunc(out, func(a, b application.Named) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
	})
	return out, nil
}

func (s school) Gender(ctx context.Context, student value.ID) (string, error) {
	found, err := s.Students(ctx, []value.ID{student})
	if err != nil {
		return "", err
	}
	if len(found) == 0 || found[0].Left {
		return "", domain.ErrNotFound
	}
	genders, err := s.Genders.Genders(ctx, []value.ID{student})
	if err != nil {
		return "", fmt.Errorf("read gender: %w", err)
	}
	return genders[student], nil
}

func (s school) Guardians(ctx context.Context, student value.ID, on value.Date) ([]application.Guardian, error) {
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
	out := make([]application.Guardian, len(linked))
	for i, g := range linked {
		_, ok := verified[pairs[i]]
		out[i] = application.Guardian{ID: g.ID, Name: g.FullName, Relationship: g.Relationship, Verified: ok}
	}
	return out, nil
}

func (s school) Works(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check staff: %w", err)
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

func (s school) Seen(ctx context.Context, operation, target string, ids []value.ID) error {
	if len(ids) == 0 {
		return nil
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: target, TargetIDs: ids, TargetCount: int32(min(len(ids), math.MaxInt32))}); err != nil { //nolint:gosec // bounded by the line above
		return fmt.Errorf("record boarding read: %w", err)
	}
	return nil
}

// familySchool implements application.FamilySchool.
type familySchool struct{ school }

func (f familySchool) Open(ctx context.Context, permission string) (application.Parent, error) {
	scope, err := f.open(ctx, permission)
	if err != nil {
		return application.Parent{}, err
	}
	// A pupil's own account reads the room and nothing else.
	if !scope.Family() || scope.Self && permission != application.ReadDormitory {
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
