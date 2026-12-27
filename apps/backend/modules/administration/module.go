// Package administration owns the school office (tata usaha): outgoing and incoming letters, and the graduation of a school year
// with its documents.
package administration

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "administration"

// Module is the administration module. Everything it serves stays behind OfficeFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "audit", "entitlement", "grading", "org", "people", "roster", "setting"}},
	setting.ProvideSeries(
		setting.SeriesDef{Code: incomingSeries, Title: "Surat masuk", DefaultFormat: "{SEQ:4}/{YYYY}", DefaultReset: "yearly"},
		setting.SeriesDef{Code: letterSeries, Title: "Surat keluar", DefaultFormat: "{SEQ:3}/{ROM}/{YYYY}", DefaultReset: "yearly"},
		setting.SeriesDef{Code: transcriptSeries, Title: "Transkrip nilai", DefaultFormat: "TN/{YYYY}/{SEQ:4}", DefaultReset: "yearly"},
	),
	fx.Provide(fx.Private, newService, http.NewHandler),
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
func newService(in storage, owners school) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{School: owners, Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Numbers: in.Numbers, Series: map[application.Series]string{
		application.IncomingSeries: incomingSeries, application.LetterSeries: letterSeries, application.TranscriptSeries: transcriptSeries,
	}}}
}

// school asks the modules that own the facts. Each is optional, so the contract builds without them.
type school struct {
	fx.In
	Desk   roster.Desk
	Units  org.Service          `optional:"true"`
	Pupil  people.Identities    `optional:"true"`
	Issued grading.IssuedScores `optional:"true"`
}

func (s school) Caller(ctx context.Context) (application.Person, error) {
	by := application.Person{Today: value.Today(s.Desk.Clock)}
	if err := s.Desk.Open(ctx, OfficeFlag); err != nil {
		return by, err
	}
	if s.Units == nil || s.Pupil == nil || s.Issued == nil {
		return by, domain.ErrUnavailable
	}
	scope, _ := tenancy.From(ctx)
	var err error
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, fmt.Errorf("read account: %w", err)
	}
	return by, nil
}

func (s school) Head(ctx context.Context, on value.Date) (domain.Head, error) {
	scope, _ := tenancy.From(ctx)
	l, err := s.Units.LetterheadOn(ctx, scope.Unit, on)
	if err != nil {
		return domain.Head{}, fmt.Errorf("read letterhead: %w", err)
	}
	contacts := slices.DeleteFunc([]string{l.Phone, l.Email, l.Website}, func(text string) bool { return text == "" })
	out := domain.Head{School: l.Unit.Name, Number: l.SchoolNumber(), Address: strings.Join(l.AddressLines, ", "), Contact: strings.Join(contacts, ", "), Place: l.Place()}
	out.Principal, out.PrincipalID = l.Principal()
	return out, nil
}

func (s school) YearOn(ctx context.Context, on value.Date) (application.Year, error) {
	info, err := s.Desk.Roster.CurrentSemester(ctx, on)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return application.Year{}, &domain.FieldError{Field: "body.decidedOn", Message: "Tanggal di luar tahun ajaran"}
	}
	if err != nil {
		return application.Year{}, fmt.Errorf("read semester: %w", err)
	}
	return application.Year{ID: info.SchoolYearID, Name: info.SchoolYearName}, nil
}

func (s school) Roster(ctx context.Context, year value.ID, classes []value.ID, on value.Date) ([]domain.Pupil, error) {
	known, err := s.Desk.Terms.YearClasses(ctx, year, on)
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	var out []domain.Pupil
	found := 0
	for _, class := range known {
		if !slices.Contains(classes, class.ID) {
			continue
		}
		found++
		pupils, err := s.Desk.Pupils(ctx, class.ID, on)
		if err != nil {
			return nil, err
		}
		ids := make([]value.ID, len(pupils))
		for i, p := range pupils {
			ids[i] = p.ID
		}
		identities, err := s.identities(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if p, ok := identities[id]; ok {
				p.ClassName = class.Name
				out = append(out, p)
			}
		}
	}
	if found < len(classes) {
		return nil, &domain.FieldError{Field: "body.classIds", Message: "Pilih kelas di tahun ajaran keputusan"}
	}
	return out, nil
}

// identityBatch is how many pupils people names at once.
const identityBatch = 500

func (s school) identities(ctx context.Context, ids []value.ID) (map[value.ID]domain.Pupil, error) {
	out := make(map[value.ID]domain.Pupil, len(ids))
	for some := range slices.Chunk(ids, identityBatch) {
		rows, err := s.Pupil.Identities(ctx, some)
		if err != nil {
			return nil, fmt.Errorf("read pupils: %w", err)
		}
		for _, r := range rows {
			out[r.ID] = domain.Pupil{ID: r.ID, Name: r.Name, NIS: r.NIS, NISN: r.NISN, BirthPlace: r.BirthPlace, BornOn: r.BornOn}
		}
	}
	return out, nil
}

func (s school) Pupils(ctx context.Context, ids []value.ID, on value.Date) (map[value.ID]domain.Pupil, error) {
	if len(ids) == 0 {
		return map[value.ID]domain.Pupil{}, nil
	}
	out, err := s.identities(ctx, ids)
	if err != nil {
		return nil, err
	}
	spans, err := s.Desk.Spans.ReportSpans(ctx, on, on)
	if err != nil {
		return nil, fmt.Errorf("read placements: %w", err)
	}
	for _, r := range spans {
		if p, ok := out[r.Student]; ok {
			p.ClassName = r.Name
			out[r.Student] = p
		}
	}
	for _, id := range ids {
		if _, ok := out[id]; !ok {
			return nil, domain.ErrNotFound
		}
	}
	return out, nil
}

func (s school) Scores(ctx context.Context, pupils []value.ID) (map[value.ID][]application.Scored, error) {
	rows, err := s.Issued.IssuedScores(ctx, pupils)
	if err != nil {
		return nil, fmt.Errorf("read report cards: %w", err)
	}
	out := make(map[value.ID][]application.Scored, len(rows))
	for id, scores := range rows {
		for _, x := range scores {
			out[id] = append(out[id], application.Scored(x))
		}
	}
	return out, nil
}

func (s school) Seen(ctx context.Context, operation string, pupils []value.ID) error {
	return s.Desk.Seen(ctx, operation, "people.student", pupils)
}
