// Package exam owns question banks, exam papers, what pupils answered and what the answers say about the questions.
package exam

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "exam"

// Module is the exam module. Everything it serves stays behind PaperFlag, and what pupils do on
// screen behind ScreenFlag as well.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"academic", "access", "audit", "entitlement", "grading", "people", "roster"}},
	fx.Provide(fx.Private, newService, newRoom, http.NewHandler),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool   *pgxpool.Pool `optional:"true"`
	Audit  audit.Service `optional:"true"`
	Config config.Config
}

func (in storage) browser() domain.LockedBrowser {
	return domain.LockedBrowser{Portal: config.SchoolOrigin(in.Config)}
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, room grading.Classroom) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, SendMarks: room.Send}, School: school{room}, Browser: in.browser()}
}

// newRoom returns nil without a database, like newService.
func newRoom(in storage, class grading.Classroom) *application.Room {
	if in.Pool == nil {
		return nil
	}
	return &application.Room{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: pupilSchool{class}, Browser: in.browser()}
}

type school struct{ grading.Classroom }

func (s school) OnScreen(ctx context.Context) error {
	return s.Open(ctx, PaperFlag, ScreenFlag, studentAccounts)
}

func (s school) LockedBrowser(ctx context.Context) error {
	return s.Open(ctx, PaperFlag, ScreenFlag, BrowserFlag)
}

// Caller refuses a unit without exams.
func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, PaperFlag); err != nil {
		return application.Person{}, err
	}
	return s.Classroom.Caller(ctx, permission)
}

// pupilSchool implements application.PupilSchool.
type pupilSchool struct{ grading.Classroom }

func (s pupilSchool) Open(ctx context.Context) error {
	if _, ok := tenancy.PupilFrom(ctx); !ok {
		return grading.ErrOff
	}
	return s.Classroom.Open(ctx, PaperFlag, ScreenFlag, studentAccounts)
}

func (s pupilSchool) Subjects(ctx context.Context, teaching []value.ID) (map[value.ID]string, error) {
	names, err := s.SubjectNames(ctx, teaching)
	if err != nil {
		return nil, fmt.Errorf("name subjects: %w", err)
	}
	return names, nil
}

func (s pupilSchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, s.Audit, operation); err != nil {
		return fmt.Errorf("record pupil read: %w", err)
	}
	return nil
}
