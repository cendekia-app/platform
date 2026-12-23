// Package billing owns what each foundation owes Cendekia: plans, contracts,
// active-student metering, semester invoices and their payment status, and the
// prepaid credit for AI, WhatsApp and SMS with its append-only entries and
// bank-transfer top-ups (spec 0032). It never holds the school's own money.
package billing

import (
	"context"
	"embed"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "billing"

//go:embed migrations/*.sql
var migrations embed.FS

// Module provides credit and plan contracts to other modules and serves
// all billing tenant and console operations (spec 0032).
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "org", "audit", "finance", "document", "entitlement", "importer"}},
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewEntries, fx.As(new(application.Entries))),
		fx.Annotate(postgres.NewPlans, fx.ParamTags("", `optional:"true"`, `optional:"true"`), fx.As(new(application.PlanRepository))),
		fx.Annotate(postgres.NewTariffs, fx.ParamTags("", `optional:"true"`, `optional:"true"`), fx.As(new(application.TariffRepository))),
		fx.Annotate(postgres.NewTopUps, fx.ParamTags("", `optional:"true"`, `optional:"true"`), fx.As(new(application.TopUpRepository))),
		fx.Annotate(postgres.NewCreditReads, fx.As(new(application.CreditReadRepository))),
		fx.Annotate(newFoundationLookup, fx.ParamTags(`optional:"true"`), fx.As(new(application.FoundationLookup))),
		fx.Annotate(application.NewPlans, fx.ParamTags("", `optional:"true"`, "")),
		application.NewTariffs,
		fx.Annotate(application.NewTopUps, fx.ParamTags("", `optional:"true"`, "")),
		application.NewCreditReads,
		http.NewConsole,
		newActivations,
		fx.Annotate(func(pool db.ConsolePool, clock value.Clock, targets org.ConsoleTargets, service audit.Service) application.TicketStore {
			return &postgres.Tickets{Console: pool, Clock: clock, Org: targets, Audit: service}
		}, fx.ParamTags(`optional:"true"`, "", `optional:"true"`, `optional:"true"`)),
	),
	fx.Provide(
		fx.Annotate(application.NewCredits, fx.As(new(Credits))),
		fx.Annotate(newPlansContract, fx.As(new(Plans))),
	),
	app.ProvideRoutes(func(h *http.Console, records *application.Activations, tickets application.TicketStore) app.Routes {
		h.WithActivations(records)
		h.Tickets = tickets
		return app.Routes{
			Module: Name, Title: "Cendekia Billing API",
			Description: "Plans and prepaid credit. A foundation's credit pays for AI, WhatsApp and SMS at cost; schools " +
				"ask for a top-up, transfer the money and Cendekia staff record it once it arrives. No payment gateway.",
			Tags:      []*huma.Tag{{Name: "billing", Description: "Langganan dan kredit layanan"}},
			Contracts: h.RegisterContracts,
		}
	}),
)

type plansContract struct{ plans *application.Plans }

func newPlansContract(plans *application.Plans) *plansContract { return &plansContract{plans: plans} }

func (p *plansContract) Plan(ctx context.Context, code string) (Plan, error) {
	got, err := p.plans.ByCode(ctx, code)
	if err != nil {
		return Plan{}, err
	}
	return Plan{
		ID:                  got.ID,
		Code:                got.Code,
		Name:                got.Name,
		Term:                got.Term,
		RatePerStudentMonth: got.RatePerStudentMonth,
		TermMultiplierBP:    got.TermMultiplierBP,
		UnitFloorMonth:      got.UnitFloorMonth,
		OnboardingFee:       got.OnboardingFee,
		Active:              got.Active,
	}, nil
}

type orgFoundationLookup struct{ svc org.Service }

func newFoundationLookup(svc org.Service) application.FoundationLookup {
	if svc == nil {
		return application.NoopFoundationLookup{}
	}
	return &orgFoundationLookup{svc: svc}
}

func (l *orgFoundationLookup) Exists(ctx context.Context, foundationID value.ID) (bool, error) {
	_, err := l.svc.FoundationContacts(ctx, foundationID)
	if errors.Is(err, org.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

type activationInputs struct {
	fx.In
	Config     config.Config
	Console    db.ConsolePool `optional:"true"`
	Clock      value.Clock
	Ownership  org.ConsoleOwnership          `optional:"true"`
	Audit      audit.Service                 `optional:"true"`
	Finance    finance.Service               `optional:"true"`
	Weeks      finance.CleanWeeks            `optional:"true"`
	Documents  document.UploadClaimer        `optional:"true"`
	Imports    importer.Service              `optional:"true"`
	Deployment DeploymentApprovals           `optional:"true"`
	Guards     []entitlement.ActivationGuard `group:"entitlement.guards"`
}

func newActivations(in activationInputs) *application.Activations {
	env := in.Config.Env
	if in.Config.IsLocal() {
		env = config.Development
	}
	return &application.Activations{
		Store: &postgres.Activations{Environment: env, Console: in.Console, Ownership: in.Ownership, Documents: in.Documents, Audit: in.Audit},
		Clock: in.Clock, Imports: in.Imports, Finance: in.Finance, Weeks: in.Weeks, Deployment: in.Deployment, Guards: in.Guards,
	}
}

var ErrConsoleUnconfigured = errors.New("billing: ticket retention requires CONSOLE_DATABASE_URL")

// Retain expires ticket replay keys on installations with console access.
func Retain(ctx context.Context, url string, clock value.Clock) error {
	pool, err := db.OpenConsolePool(ctx, url, 1)
	if err != nil {
		return err
	}
	if pool.Pool == nil {
		return ErrConsoleUnconfigured
	}
	defer pool.Pool.Close()
	return postgres.ExpireTicketKeys(ctx, pool, clock)
}
