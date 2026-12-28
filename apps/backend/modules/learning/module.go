// Package learning owns the learning space (LMS): lesson plans with their materials, assignments and what pupils handed in.
package learning

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "learning"

// Module is the learning module. Everything it serves stays behind ClassWorkFlag, and what families
// see behind OnlineFlag as well.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"academic", "access", "audit", "entitlement", "grading", "people", "roster"}},
	fx.Provide(fx.Private, newService, newFamily, http.NewHandler),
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

// newFamily returns nil without a database, like newService.
func newFamily(in storage, class grading.Classroom) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, School: familySchool{class}}
}

type school struct{ grading.Classroom }

func (s school) OnScreen(ctx context.Context) error {
	return s.Open(ctx, ClassWorkFlag, OnlineFlag, studentAccounts)
}

// Caller refuses a unit without class work.
func (s school) Caller(ctx context.Context, permission string) (application.Person, error) {
	if err := s.Open(ctx, ClassWorkFlag); err != nil {
		return application.Person{}, err
	}
	return s.Classroom.Caller(ctx, permission)
}

// familySchool implements application.FamilySchool.
type familySchool struct{ grading.Classroom }

func (s familySchool) Open(ctx context.Context) (time.Time, error) {
	return s.Clock.Now(), s.Classroom.Open(ctx, ClassWorkFlag, OnlineFlag)
}

func (s familySchool) Subjects(ctx context.Context, teaching []value.ID) (map[value.ID]string, error) {
	names, err := s.SubjectNames(ctx, teaching)
	if err != nil {
		return nil, fmt.Errorf("name subjects: %w", err)
	}
	return names, nil
}

func (s familySchool) Seen(ctx context.Context, operation string) error {
	if err := audit.RecordChildRead(ctx, s.Audit, operation); err != nil {
		return fmt.Errorf("record family read: %w", err)
	}
	return nil
}
