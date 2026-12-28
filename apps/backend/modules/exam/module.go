// Package exam owns question banks, exam papers, what pupils answered and what the answers say about the questions.
package exam

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "exam"

// Module is the exam module. Everything it serves stays behind PaperFlag.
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
func newService(in storage, room grading.Classroom) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, SendMarks: room.Send}, School: school{room}}
}

type school struct{ grading.Classroom }

// Caller refuses a unit without exams.
func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, PaperFlag); err != nil {
		return application.Person{}, err
	}
	return s.Classroom.Caller(ctx, permission)
}
