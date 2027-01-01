// Package affairs owns student affairs (kesiswaan): conduct, achievements, clubs, and counselling notes only counsellors read.
package affairs

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "affairs"

// Module is the affairs module. Everything it serves stays behind StudentLifeFlag or CounsellingFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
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

type school struct{ roster.Desk }

// The position that opens counselling notes, as people keeps it.
const counsellorPosition = "counselor"

// person finds who signed in. Somebody without a staff record leads and counsels nobody.
func (s school) person(ctx context.Context, permission string) (application.Person, error) {
	by, err := s.Desk.Caller(ctx, permission)
	out := application.Person{Caller: by, Today: value.Today(s.Clock)}
	if err != nil || by.Staff == (value.ID{}) {
		return out, err
	}
	info, err := s.People.Staff(ctx, by.Staff, out.Today)
	if err != nil && !errors.Is(err, people.ErrNotFound) {
		return out, fmt.Errorf("read caller: %w", err)
	}
	out.Counsellor = slices.Contains(info.Positions, counsellorPosition)
	return out, nil
}

func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	err := s.Open(ctx, StudentLifeFlag)
	if permission == application.ReadPupils && errors.Is(err, roster.ErrOff) {
		err = s.Open(ctx, CounsellingFlag)
	}
	if err != nil {
		return application.Person{}, err
	}
	by, err := s.person(ctx, permission)
	if err != nil || by.Staff == (value.ID{}) {
		return by, err
	}
	if by.Classes, err = s.Access.ClassGroupsOf(ctx, by.Staff); err != nil {
		return by, fmt.Errorf("read led classes: %w", err)
	}
	return by, nil
}

func (s school) Counsellor(ctx context.Context) (application.Person, error) {
	if err := s.Open(ctx, CounsellingFlag); err != nil {
		return application.Person{}, err
	}
	by, err := s.person(ctx, application.ReadCounselling)
	if err == nil && !by.Counsellor {
		err = domain.ErrCounsellorsOnly
	}
	return by, err
}

// The most pupils people answers at once.
const identityBatch = 500

func (s school) Identities(ctx context.Context, ids []value.ID) (map[value.ID]application.Identity, error) {
	out := make(map[value.ID]application.Identity, len(ids))
	for some := range slices.Chunk(ids, identityBatch) {
		rows, err := s.People.StudentsByIDs(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read identities: %w", err)
		}
		for _, r := range rows {
			out[r.ID] = application.Identity{Name: r.FullName, NISN: r.NISN}
		}
	}
	return out, nil
}

func (s school) TermOn(ctx context.Context, on value.Date) (application.Term, error) {
	info, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return application.Term{}, nil
	}
	if err != nil {
		return application.Term{}, fmt.Errorf("read semester: %w", err)
	}
	return application.Term{SchoolYear: info.SchoolYearID, First: info.StartsOn}, nil
}

func (s school) Classes(ctx context.Context, year value.ID, on value.Date) ([]application.Class, error) {
	rows, err := s.Terms.YearClasses(ctx, year, on)
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	out := make([]application.Class, len(rows))
	for i, r := range rows {
		out[i] = application.Class{ID: r.ID, Name: r.Name}
	}
	return out, nil
}

func (s school) Placements(ctx context.Context, on value.Date) (map[value.ID]application.Class, error) {
	rows, err := s.Spans.ReportSpans(ctx, on, on)
	if err != nil {
		return nil, fmt.Errorf("read placements: %w", err)
	}
	out := make(map[value.ID]application.Class, len(rows))
	for _, r := range rows {
		out[r.Student] = application.Class{ID: r.Class, Name: r.Name}
	}
	return out, nil
}

func (s school) Coach(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.People.StaffAssignable(ctx, staff, on)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check coach: %w", err)
	}
	return nil
}
