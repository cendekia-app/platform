// Package accounting owns the school's books: chart of accounts, journal, months, statements in the form of ISAK 335 and budget.
// Fees and savings stay in finance, which it reads.
package accounting

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "accounting"

// Module is the accounting module. Everything it serves stays behind BooksFlag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Pack, Requires: []string{"access", "audit", "entitlement", "finance", "org", "people", "roster", "setting"}},
	setting.ProvideSeries(setting.SeriesDef{Code: entrySeries, Title: "Jurnal", DefaultFormat: "JU/{YYYY}/{SEQ:4}", DefaultReset: "yearly"}),
	fx.Provide(fx.Private, newService, http.NewHandler),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
)

type sources struct {
	fx.In
	Pool    *pgxpool.Pool         `optional:"true"`
	Audit   audit.Service         `optional:"true"`
	Numbers setting.Service       `optional:"true"`
	Finance finance.Books         `optional:"true"`
	Org     org.Service           `optional:"true"`
	Peers   org.TransferDirectory `optional:"true"`
	Desk    roster.Desk
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in sources) *application.Service {
	if in.Pool == nil || in.Finance == nil {
		return nil
	}
	return &application.Service{
		School: school{in.Desk}, Finance: posted{in.Finance}, Units: units{in.Org, in.Peers},
		Store: postgres.Store{Pool: in.Pool, Audit: in.Audit, Numbers: in.Numbers, Series: entrySeries},
	}
}

type units struct {
	org   org.Service
	peers org.TransferDirectory
}

func (u units) OfFoundation(ctx context.Context) (map[value.ID]application.Unit, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || u.org == nil {
		return nil, tenancy.ErrForbidden
	}
	rows, err := u.org.UnitsOfFoundation(ctx, scope.Foundation)
	if err != nil {
		return nil, fmt.Errorf("list units: %w", err)
	}
	out := make(map[value.ID]application.Unit, len(rows))
	for _, r := range rows {
		out[r.ID] = application.Unit{ID: r.ID, Name: r.Name, Level: r.Level}
	}
	if scope.Unit == (value.ID{}) || u.peers == nil {
		return out, nil
	}
	// A school may name the others without reading them.
	peers, err := u.peers.TransferUnits(ctx)
	if err != nil {
		return nil, fmt.Errorf("list other units: %w", err)
	}
	for _, p := range peers {
		if _, readable := out[p.ID]; !readable {
			out[p.ID] = application.Unit{ID: p.ID, Name: p.Name}
		}
	}
	return out, nil
}

type school struct{ desk roster.Desk }

func (s school) Caller(ctx context.Context) (application.Person, error) {
	by := application.Person{Today: value.Today(s.desk.Clock)}
	if err := s.desk.Open(ctx, BooksFlag); err != nil {
		return by, err
	}
	scope, _ := tenancy.From(ctx)
	by.Unit = scope.Unit
	var err error
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, fmt.Errorf("read account: %w", err)
	}
	return by, nil
}

func (s school) Joined(ctx context.Context) error { return s.desk.Open(ctx, foundationFlag) }

// posted reads finance's ledger in the words of the books.
type posted struct{ finance finance.Books }

func (p posted) Sums(ctx context.Context, from, to value.Date) ([]application.FinanceSum, error) {
	rows, err := p.finance.PostedSums(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("read finance: %w", err)
	}
	out := make([]application.FinanceSum, len(rows))
	for i, r := range rows {
		out[i] = application.FinanceSum{Day: r.Day, Source: string(r.Source), Kind: r.Kind, Amount: r.Amount, MovesCash: r.MovesCash}
	}
	return out, nil
}

func (p posted) FirstUnlocked(ctx context.Context, through value.Date) (*value.Date, error) {
	day, err := p.finance.FirstUnlockedDay(ctx, through)
	if err != nil {
		return nil, fmt.Errorf("read finance: %w", err)
	}
	return day, nil
}
