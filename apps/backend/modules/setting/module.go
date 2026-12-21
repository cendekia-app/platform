// Package setting owns each unit's typed policy settings with effective dates and maker-checker changes, custom
// fields on student, guardian and staff records, and gapless document number series. Roadmap: EP-09.
package setting

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "setting"

//go:embed migrations/*.sql
var migrations embed.FS

var seriesCode = regexp.MustCompile(`^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$`)

type numberingIn struct {
	fx.In
	Pool   *pgxpool.Pool
	Clock  value.Clock
	Series []SeriesDef   `group:"setting.series"`
	Audit  audit.Service `optional:"true"`
}

// auditor records a series change in the audit trail, in the transaction that makes it.
func auditor(svc audit.Service) postgres.Auditor {
	return func(ctx context.Context, tx pgx.Tx, a postgres.SeriesAudit) error {
		e := audit.Entry{Action: "setting.numbering.update", TargetType: "setting.number_series", TargetID: a.SeriesID, Note: a.Code}
		for _, c := range a.Changes {
			old, err := json.Marshal(c.Old)
			if err != nil {
				return fmt.Errorf("marshal old %s: %w", c.Field, err)
			}
			next, err := json.Marshal(c.New)
			if err != nil {
				return fmt.Errorf("marshal new %s: %w", c.Field, err)
			}
			e.Changes = append(e.Changes, audit.Change{Field: c.Field, Old: old, New: next})
		}
		if err := svc.Record(ctx, tx, e); err != nil {
			return fmt.Errorf("record audit: %w", err)
		}
		return nil
	}
}

// newNumbering checks the registered series once at start-up, then serves them.
func newNumbering(in numberingIn) (*postgres.Numbering, error) {
	defs := make([]domain.SeriesDef, 0, len(in.Series))
	seen := map[string]bool{}
	for _, d := range in.Series {
		if !seriesCode.MatchString(d.Code) || len(d.Code) > 60 || seen[d.Code] {
			return nil, fmt.Errorf("setting: series code %q is invalid or registered twice", d.Code)
		}
		seen[d.Code] = true
		if err := domain.ValidateFormat(d.DefaultFormat, domain.Reset(d.DefaultReset)); err != nil {
			return nil, fmt.Errorf("setting: series %q: %w", d.Code, err)
		}
		defs = append(defs, domain.SeriesDef{Code: d.Code, Title: d.Title, DefaultFormat: d.DefaultFormat, DefaultReset: domain.Reset(d.DefaultReset)})
	}
	store := postgres.NewNumbering(in.Pool, in.Clock, defs)
	if in.Audit != nil {
		store.WithAudit(auditor(in.Audit))
	}
	return store, nil
}

// Module is the setting module. Number series are served (ST-09.2); its policy and custom field operations are
// contract stubs until ST-09.1 and ST-09.6 land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(newNumbering, fx.As(new(application.NumberStore)), fx.As(fx.Self())),
		func(s application.NumberStore, c value.Clock) *application.Numbering {
			return &application.Numbering{Store: s, Clock: c}
		},
		http.NewNumbering,
	),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)))),
	app.ProvideRoutes(func(h *http.Numbering) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Setting API",
			Description: "Each unit's own rules as typed policies with effective dates, changed with a second person's " +
				"approval when they touch money; custom fields on student, guardian and staff records; and document " +
				"number series that never repeat or skip.",
			Tags:      []*huma.Tag{{Name: "setting", Description: "Pengaturan unit"}},
			Contracts: h.RegisterContracts,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)

// service implements Service. Number series are real; the other methods name the story that delivers them.
type service struct{ numbering *postgres.Numbering }

func newService(n *postgres.Numbering) *service { return &service{numbering: n} }

func (s *service) Policy(_ context.Context, key string, on value.Date, out any) error {
	// D5 launch defaults until ST-09.1 provides effective-dated unit overrides.
	if key == "finance.collection_channels" && !on.IsZero() {
		if choices, ok := out.(*[]string); ok && choices != nil {
			*choices = []string{"collective", "teller"}
			return nil
		}
	}
	return fmt.Errorf("policy lookup: %w (ST-09.1)", ErrNotImplemented)
}

func (s *service) NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error) {
	return s.numbering.NextNumber(ctx, tx, series, on)
}

func (s *service) CustomFields(context.Context, string, bool) ([]CustomField, error) {
	return nil, fmt.Errorf("custom fields: %w (ST-09.6)", ErrNotImplemented)
}

func (s *service) ValidateCustomValues(context.Context, string, map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	return nil, fmt.Errorf("custom field values: %w (ST-09.6)", ErrNotImplemented)
}
