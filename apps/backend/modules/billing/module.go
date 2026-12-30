// Package billing owns what each foundation owes Cendekia: plans, contracts,
// active-student metering, semester invoices and their payment status, and the
// prepaid credit for AI, WhatsApp and SMS with its append-only entries and
// bank-transfer top-ups (spec 0032). It never holds the school's own money.
package billing

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "billing"

//go:embed migrations/*.sql
var migrations embed.FS

// Module provides credit and plan contracts to other modules and serves
// all billing tenant and console operations (spec 0032).
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "org", "audit", "auth", "finance", "document", "entitlement", "importer", "people"}},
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
		newClientReports,
		newInvoices,
		newSignups,
		newQuestions,
		fx.Annotate(func(pool db.ConsolePool, clock value.Clock, targets org.ConsoleTargets, service audit.Service) application.TicketStore {
			return &postgres.Tickets{Console: pool, Clock: clock, Org: targets, Audit: service}
		}, fx.ParamTags(`optional:"true"`, "", `optional:"true"`, `optional:"true"`)),
	),
	fx.Provide(
		fx.Annotate(application.NewCredits, fx.As(new(Credits))),
		fx.Annotate(newPlansContract, fx.As(new(Plans))),
	),
	app.ProvideRoutes(func(h *http.Console, reports *application.ClientReports, records *application.Activations, tickets application.TicketStore, invoices *application.Invoices, signups *application.Signups, questions *application.Questions) app.Routes {
		h.Invoices, h.Signups, h.Questions = invoices, signups, questions
		h.WithActivations(records)
		h.Reports = reports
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

type reportInputs struct {
	Directory org.ConsoleNames `optional:"true"`
	fx.In
	Clock   value.Clock
	Console db.ConsolePool       `optional:"true"`
	Audit   audit.Service        `optional:"true"`
	Metrics finance.UsageMetrics `optional:"true"`
}

func newClientReports(in reportInputs) *application.ClientReports {
	return &application.ClientReports{Directory: in.Directory, Clock: in.Clock, Metrics: in.Metrics, Store: &postgres.ClientReports{Console: in.Console, Audit: in.Audit}}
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

type invoiceInputs struct {
	fx.In
	Pool       *pgxpool.Pool  `optional:"true"`
	Console    db.ConsolePool `optional:"true"`
	Clock      value.Clock
	Plans      *application.Plans
	Audit      audit.Service          `optional:"true"`
	Agreements entitlement.Agreements `optional:"true"`
	Names      org.ConsoleNames       `optional:"true"`
	Enrolment  people.Enrolment       `optional:"true"`
	Flags      *flag.Store            `optional:"true"`
}

func newInvoices(in invoiceInputs) *application.Invoices {
	return &application.Invoices{
		Store: &postgres.Invoices{Pool: in.Pool, Console: in.Console, Audit: in.Audit}, Plans: in.Plans, Clock: in.Clock, Meter: meter{in},
	}
}

// meter answers what billing asks of the modules that own agreements, names and students.
type meter struct{ in invoiceInputs }

func (m meter) Contract(ctx context.Context, agreement value.ID) (application.Contract, error) {
	if m.in.Agreements == nil || m.in.Names == nil {
		return application.Contract{}, domain.ErrInvoicesUnavailable
	}
	covered, err := m.in.Agreements.Coverage(ctx, agreement)
	if errors.Is(err, entitlement.ErrAgreementNotFound) {
		return application.Contract{}, domain.ErrAgreementUnknown
	}
	if err != nil {
		return application.Contract{}, fmt.Errorf("read agreement: %w", err)
	}
	names, err := m.in.Names.Names(ctx, covered.FoundationID)
	if err != nil {
		return application.Contract{}, fmt.Errorf("read names: %w", err)
	}
	out := application.Contract{
		Foundation: covered.FoundationID, FoundationName: names.Name, Reference: covered.Reference, Plan: covered.PlanCode,
		Period: domain.Days{From: covered.StartsOn, To: covered.EndsOn},
	}
	for unit, periods := range covered.Units {
		row := application.CoveredUnit{ID: unit, Name: names.Units[unit]}
		for _, p := range periods {
			row.Active = append(row.Active, domain.Days{From: p.Start, To: p.End})
		}
		out.Units = append(out.Units, row)
	}
	slices.SortFunc(out.Units, func(a, b application.CoveredUnit) int { return strings.Compare(a.ID.String(), b.ID.String()) })
	return out, nil
}

// StudentDays reads one unit in a read-only scope of its own; only the totals come back.
func (m meter) StudentDays(ctx context.Context, unit value.ID, periods []domain.Days) ([]int64, error) {
	if m.in.Enrolment == nil {
		return nil, domain.ErrInvoicesUnavailable
	}
	ranges := make([]people.DayRange, len(periods))
	for i, p := range periods {
		ranges[i] = people.DayRange{From: p.From, To: p.To}
	}
	days, err := m.in.Enrolment.StudentDays(tenancy.With(ctx, tenancy.Scope{Unit: unit, Subject: Name}), ranges)
	if err != nil {
		return nil, fmt.Errorf("count students: %w", err)
	}
	return days, nil
}

func (m meter) Open(ctx context.Context, unit value.ID) error {
	if m.in.Flags == nil {
		return domain.ErrInvoicesUnavailable
	}
	on, err := m.in.Flags.Enabled(ctx, InvoicesFlag, unit, false)
	if err != nil {
		return fmt.Errorf("read invoice flag: %w", err)
	}
	if !on {
		return domain.ErrInvoicesOff
	}
	return nil
}

type questionInputs struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Clock value.Clock
	Audit audit.Service `optional:"true"`
	Flags *flag.Store   `optional:"true"`
}

func newQuestions(in questionInputs) *application.Questions {
	if in.Pool == nil || in.Audit == nil || in.Flags == nil {
		return nil
	}
	return &application.Questions{
		Store: &postgres.Questions{Pool: in.Pool, Audit: in.Audit}, Clock: in.Clock, Open: func(ctx context.Context) (bool, error) {
			scope, _ := tenancy.From(ctx)
			return in.Flags.Enabled(ctx, QuestionsFlag, scope.Unit, false)
		},
	}
}

type signupInputs struct {
	fx.In
	Pool        *pgxpool.Pool  `optional:"true"`
	Console     db.ConsolePool `optional:"true"`
	Clock       value.Clock
	Foundations application.FoundationLookup
	Audit       audit.Service `optional:"true"`
	Caller      auth.Caller   `optional:"true"`
	Flags       *flag.Store   `optional:"true"`
}

func newSignups(in signupInputs) *application.Signups {
	return &application.Signups{
		Store: &postgres.Signups{Pool: in.Pool, Console: in.Console, Audit: in.Audit}, Applicant: applicant{in.Caller},
		Foundations: in.Foundations, Clock: in.Clock, Open: func(ctx context.Context) (bool, error) {
			if in.Flags == nil || in.Pool == nil {
				return false, domain.ErrSignupUnavailable
			}
			return in.Flags.Enabled(ctx, SignupFlag, value.ID{}, false)
		},
	}
}

// applicant asks auth who is signed in and answers in billing's own terms.
type applicant struct{ caller auth.Caller }

func (a applicant) Key(ctx context.Context) string {
	if a.caller == nil {
		return ""
	}
	return a.caller.Key(ctx)
}

func (a applicant) VerifiedEmail(ctx context.Context) (string, error) {
	email, err := a.caller.VerifiedEmail(ctx)
	if errors.Is(err, auth.ErrEmailUnverified) {
		return "", domain.ErrEmailUnverified
	}
	if err != nil {
		return "", fmt.Errorf("read verified email: %w", err)
	}
	return email, nil
}
