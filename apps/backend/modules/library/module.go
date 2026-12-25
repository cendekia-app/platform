// Package library owns the school library: catalogue, copies, loans and late books.
package library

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
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "library"

// Module is the library module. Everything it serves stays behind CirculationFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "audit", "entitlement", "people", "roster"}},
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool      *pgxpool.Pool    `optional:"true"`
	Audit     audit.Service    `optional:"true"`
	Cards     people.Cards     `optional:"true"`
	Workforce people.Workforce `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, desk roster.Desk) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: school{desk, in.Cards, in.Workforce}}
}

type school struct {
	roster.Desk
	cards     people.Cards
	workforce people.Workforce
}

// The position that runs the library, as people keeps it.
const librarianPosition = "librarian"

func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, CirculationFlag); err != nil {
		return application.Person{}, err
	}
	if s.cards == nil || s.workforce == nil {
		return application.Person{}, roster.ErrUnavailable
	}
	by, err := s.Desk.Caller(ctx, permission)
	out := application.Person{Caller: by, Today: value.Today(s.Clock)}
	if err != nil || by.All || by.Staff == (value.ID{}) {
		return out, err
	}
	info, err := s.People.Staff(ctx, by.Staff, out.Today)
	if err != nil && !errors.Is(err, people.ErrNotFound) {
		return out, fmt.Errorf("read caller: %w", err)
	}
	out.Librarian = slices.Contains(info.Positions, librarianPosition)
	return out, nil
}

func (s school) Card(ctx context.Context, code string) (application.Card, error) {
	owner, err := s.cards.StudentCard(ctx, code)
	if errors.Is(err, people.ErrNotFound) {
		return application.Card{}, domain.ErrCardUnknown
	}
	if err != nil {
		return application.Card{}, fmt.Errorf("read card: %w", err)
	}
	return application.Card{Student: owner.Student, Blocked: owner.Blocked}, nil
}

func (s school) Classes(ctx context.Context, on value.Date) ([]application.Class, error) {
	term, err := s.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read semester: %w", err)
	}
	rows, err := s.Terms.YearClasses(ctx, term.SchoolYearID, on)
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

func (s school) Colleagues(ctx context.Context, on value.Date) ([]application.Colleague, error) {
	rows, err := s.workforce.StaffOn(ctx, on)
	if err != nil {
		return nil, fmt.Errorf("read staff: %w", err)
	}
	out := make([]application.Colleague, len(rows))
	for i, r := range rows {
		out[i] = application.Colleague{ID: r.ID, Name: r.FullName}
	}
	return out, nil
}
