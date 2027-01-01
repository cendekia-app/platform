// Package finance is the student finance module (catalog H06): savings
// (Tabungan), invoices and payments. Funds stay with the school; this module
// is a ledger only.
//
// This file is the module's composition root: Module wires internal/ (domain ←
// application ← adapters/http, adapters/postgres) and exports only the
// contract (contract.go) and events (events.go) to other modules.
package finance

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "finance"

//go:embed migrations/*.sql
var migrations embed.FS

// ReceiptSeries is the number series every guardian receipt is numbered from.
const ReceiptSeries = "finance.receipt"

// Module is the finance module. It needs access for the tenant scope of its
// routes.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"auth", "access", "roster", "people", "audit", "setting", "entitlement", "org", "document", "privacy"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(newRepository, fx.As(new(application.SavingsRepository)), fx.As(fx.Self())),
		application.NewSavings,
		newHTTP,
	),
	// Every guardian receipt takes its number from this series (spec 0010, number series registry).
	policyKeys(),
	setting.ProvideSeries(setting.SeriesDef{
		Code: ReceiptSeries, Title: "Kuitansi", DefaultFormat: "KW/{YYYY}/{SEQ:6}", DefaultReset: "yearly",
	}, setting.SeriesDef{
		Code: postgres.ClosingReportSeries, Title: "Berita acara tutup kas", DefaultFormat: "BA/{YYYY}/{SEQ:4}", DefaultReset: "yearly",
	}),
	fx.Provide(func(r *postgres.SavingsRepository) sweeper { return sweeper{r} }),
	fx.Provide(newUsageStep),
	fx.Provide(func(h *http.Savings) UsageMetrics { return h.Metrics }),
	fx.Invoke(subscribeEnrolments),
	fx.Provide(fx.Annotate(func(h *http.Savings) []export.Source {
		return []export.Source{application.FeeExport{Fees: h.Fees}, application.FeeExport{Fees: h.Fees, Monthly: true}}
	}, fx.ResultTags(`group:"export.sources,flatten"`))),
	fx.Provide(fx.Annotate(func() roster.RolloverChecker { return rolloverMoney{} }, fx.ResultTags(`group:"roster.rollover_checks"`))),
	fx.Provide(fx.Annotate(newActivationGuard, fx.ResultTags(`group:"entitlement.guards"`))),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)), fx.As(new(Books)))),
	app.ProvideRoutes(func(h *http.Savings) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Finance API",
			Description: "Student finance. Savings (Tabungan) is a balance per student for school costs such as the canteen, " +
				"uniforms and books, topped up by collective deposits and debited directly. The money stays in the school's " +
				"own account; this module only records it.",
			Tags: []*huma.Tag{
				{Name: "savings", Description: "Tabungan murid"},
				{Name: Name, Description: "Keuangan dan rekonsiliasi buku besar"},
			},
			Tenant: true, Register: h.Register, Contracts: h.RegisterContracts}
	}),
	fx.Provide(
		fx.Annotate(postgres.BookDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.SavingsDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.WithdrawalDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.CashDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.FeeBillDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.FeePaymentDatasets, fx.ResultTags(`group:"export.datasets,flatten"`)),
		fx.Annotate(postgres.BooksAgree, fx.ResultTags(`group:"export.checks"`)),
	),
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
)

// service implements Service on top of the use cases.
type service struct {
	savings *application.Savings
	repo    *postgres.SavingsRepository
	local   bool
	clock   value.Clock
}

func newService(s *application.Savings, r *postgres.SavingsRepository, c config.Config, clock value.Clock) *service {
	return &service{savings: s, repo: r, local: c.IsLocal(), clock: clock}
}

func (s *service) SavingsBalance(ctx context.Context, account value.ID) (Balance, error) {
	acc, err := s.savings.Account(ctx, account)
	if err != nil {
		return Balance{}, err
	}
	return Balance{AccountID: acc.ID, StudentID: acc.StudentID, Amount: acc.Balance}, nil
}

func (s *service) SavingsAccountOf(ctx context.Context, student value.ID) (SavingsAccountInfo, error) {
	a, err := s.repo.AccountOf(ctx, student)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return SavingsAccountInfo{}, ErrNoSavingsAccount
	}
	if err != nil {
		return SavingsAccountInfo{}, err
	}
	return SavingsAccountInfo{AccountID: a.ID, StudentID: a.StudentID, LedgerAccountID: a.LedgerAccountID, Status: a.Status, Balance: a.Balance}, nil
}

func (s *service) EnsureSavingsAccounts(ctx context.Context, accounts []EnsureSavingsAccountInput) (int, error) {
	in := make([]domain.Account, len(accounts))
	for i, a := range accounts {
		in[i] = domain.Account{ID: a.AccountID, StudentID: a.StudentID}
	}
	return s.savings.EnsureAccounts(ctx, in)
}

func (s *service) RecordCollectiveDeposit(ctx context.Context, in CollectiveDepositInput) (DepositReceipt, error) {
	// The legacy in-process command is only for local opening-balance seeds.
	if !s.local {
		return DepositReceipt{}, domain.ErrUnavailable
	}
	lines := make([]domain.DepositLine, len(in.Lines))
	for i, l := range in.Lines {
		lines[i] = domain.DepositLine{AccountID: l.AccountID, Amount: l.Amount}
	}
	rc, err := s.savings.Deposit(ctx, domain.CollectiveDeposit{
		Key:   in.Key,
		Note:  in.Note,
		Lines: lines,
	})
	if err != nil {
		return DepositReceipt{}, err
	}
	return DepositReceipt{BatchID: rc.BatchID, Total: rc.Total, Count: rc.Count}, nil
}

func (s *service) PostedSums(ctx context.Context, from, to value.Date) ([]PostedSum, error) {
	rows, err := s.repo.PostedSums(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]PostedSum, len(rows))
	for i, r := range rows {
		out[i] = PostedSum(r)
	}
	return out, nil
}

func (s *service) FirstUnlockedDay(ctx context.Context, through value.Date) (*value.Date, error) {
	return s.repo.FirstUnlockedDay(ctx, through)
}

type accountInputs struct {
	Console db.ConsolePool `optional:"true"`
	fx.In
	Org         org.Service                `optional:"true"`
	Directory   org.ConsoleNames           `optional:"true"`
	Incidents   privacy.Service            `optional:"true"`
	Gateway     application.PaymentGateway `optional:"true"`
	FeeRules    org.FeeAuthorityReader     `optional:"true"`
	FeeRoster   roster.FeeRoster           `optional:"true"`
	Consent     privacy.ChildProcessing    `optional:"true"`
	Classes     roster.ClassNames          `optional:"true"`
	Placements  roster.ReportPlacements    `optional:"true"`
	Entitlement entitlement.Service        `optional:"true"`
	Setting     setting.Service            `optional:"true"`
	Repo        *postgres.SavingsRepository
	Savings     *application.Savings
	Clock       value.Clock
	Access      access.Service        `optional:"true"`
	People      people.Service        `optional:"true"`
	Cards       people.Cards          `optional:"true"`
	Roster      roster.Service        `optional:"true"`
	Audit       audit.Service         `optional:"true"`
	Flags       *flag.Store           `optional:"true"`
	Pending     postgres.PendingCheck `optional:"true"`
	Config      config.Config
}

// canOnHolder asks access whether the caller holds permission on a custody holder's record.
func (in accountInputs) canOnHolder(ctx context.Context, permission string, holder value.ID) error {
	err := in.Access.Can(ctx, permission, access.Target{HolderStaff: &holder})
	if err == nil && permission == "finance.handover.resolve" {
		staff, e := in.Access.CurrentStaff(ctx)
		if e != nil {
			return e
		}
		treasurers, e := in.Access.MembersWithRole(ctx, "treasurer")
		if e != nil {
			return e
		}
		if !slices.Contains(treasurers, staff) && !slices.Contains(treasurers, holder) {
			return domain.ErrForbidden
		}
	}
	switch {
	case errors.Is(err, access.ErrSamePerson):
		return domain.ErrSelfCount
	case errors.Is(err, access.ErrNotFound):
		return domain.ErrCashMissing
	case errors.Is(err, access.ErrForbidden):
		return domain.ErrForbidden
	}
	return err
}

// schoolWeek reads the week in force on the last locked day (0012 FR-018).
func (in accountInputs) schoolWeek(ctx context.Context, locked value.Date) ([]int32, error) {
	if in.Setting == nil {
		return nil, domain.ErrUnavailable
	}
	var week []int32
	if err := in.Setting.Policy(ctx, "finance.school_week", locked, &week); err != nil {
		return nil, fmt.Errorf("read school week: %w", err)
	}
	if len(week) == 0 {
		return nil, domain.ErrUnavailable
	}
	return week, nil
}

// denominations reads finance.cash_denominations. A day close is refused without the setting module, so a count is
// never checked against a guess.
type denominations struct{ setting setting.Service }

func (d denominations) Denominations(ctx context.Context, on value.Date) ([]domain.Denomination, error) {
	if d.setting == nil {
		return nil, domain.ErrUnavailable
	}
	var list []setting.Denomination
	err := d.setting.Policy(ctx, "finance.cash_denominations", on, &list)
	if err != nil {
		return nil, fmt.Errorf("read cash denominations: %w", err)
	}
	out := make([]domain.Denomination, len(list))
	for i, v := range list {
		out[i] = domain.Denomination{Value: v.Value, Form: v.Form}
	}
	return out, nil
}

func newHTTP(in accountInputs) *http.Savings {
	in.Repo.Pending = in.Pending
	h := http.NewSavings(in.Savings).WithAccounts(&application.Accounts{Store: in.Repo, Clock: in.Clock, Roles: in.Access, People: in.People, Roster: in.Roster})
	if in.Access != nil && in.Entitlement != nil {
		sources := postgres.FeeSources{
			Rules: in.FeeRules, Org: in.Org, Roster: in.FeeRoster, Calendar: in.Roster, Consent: in.Consent, People: in.People,
			Access: in.Access, Numbers: in.Setting, Clock: in.Clock,
		}
		fees := &postgres.FeeRepository{SavingsRepository: in.Repo, Basis: sources, Desk: sources}
		if in.Flags != nil {
			h.Collections = &application.Collections{Store: fees, Gateway: in.Gateway, Flags: in.Flags, Entitlement: in.Entitlement, Audit: in.Audit, Clock: in.Clock}
		}
		h.Fees = &application.FeeAccess{Gateway: in.Gateway, Store: fees, Access: in.Access, Entitlement: in.Entitlement, Flags: in.Flags}
	}
	h.Reports = application.Reports{Org: in.Org, Origin: config.SchoolOrigin(in.Config), Setting: in.Setting, Store: in.Repo, Placements: in.Placements, Roster: in.Roster, People: in.People, Access: in.Access, Roles: in.Access, Audit: in.Audit, Entitlement: in.Entitlement, Clock: in.Clock}
	if in.Audit != nil {
		in.Repo.Console = in.Console
		h.Reconciliations = in.Repo
		h.Metrics = application.Metrics{Directory: in.Directory, Incidents: in.Incidents, Store: in.Repo, Clock: in.Clock}
	}
	reads := &application.AccountReads{Store: in.Repo, Access: in.Access, People: in.People, Roster: in.Roster, Clock: in.Clock, Details: in.Repo.MovementDetails, Audit: in.Audit, Roles: in.Access}
	h.WithReads(reads)
	h.StudentCards = in.Cards
	if in.Repo.Region != nil && in.Audit != nil {
		h.Checks = in.Repo
	}
	cards := postgres.CardStore{Repo: in.Repo, Audit: in.Audit}
	if in.Access != nil && in.Audit != nil {
		h.Documents = &application.Documents{Statements: in.Repo, Cards: cards, Reads: reads, Org: in.Org, Classes: in.Classes}
	}
	store := in.depositStore()
	cash := postgres.CashStore{People: in.People, Roster: in.Roster, Settings: in.Setting, Repo: in.Repo, Audit: in.Audit, Entitlement: in.Entitlement, Clearance: in.Repo.RequireClearance}
	if in.Flags != nil {
		cash.Flags = in.Flags
	}
	if in.Access != nil {
		cash.Can = in.canOnHolder
	}
	if in.Setting != nil {
		cash.Numbers = in.Setting
	}
	h.Requests = application.Requests{Store: cash, Roles: in.Access, Clock: in.Clock}
	h.Payouts = application.Payouts{Store: cash, Roles: in.Access, People: in.People, Classes: in.Classes, Clock: in.Clock}
	h.Differences = application.Differences{People: in.People, Roles: in.Access, Store: cash}
	h.Family = application.FamilySavings{Store: in.Repo, Audit: in.Audit}
	h.Tasks = application.SavingsTasks{Roles: in.Access, Store: cash}
	h.Custody = application.Custody{People: in.People, Roles: in.Access, Store: cash}
	h.Handovers = application.Handovers{People: in.People, Roles: in.Access, Store: cash}
	h.Org = in.Org
	if in.People != nil {
		h.Names = in.People
	}
	h.DayCloses = application.DayCloses{Audit: in.Audit, Roles: in.Access, Store: cash, Denominations: denominations{in.Setting}, Clock: in.Clock}
	h.Deposits = application.Deposits{Store: store}
	h.History = application.DepositHistory{Audit: in.Audit, Store: in.Repo, Access: in.Access, Roles: in.Access, Clock: in.Clock}
	h.Receipts = application.Receipts{Classes: in.Classes, Store: in.Repo, Access: in.Access, Roles: in.Access, Audit: in.Audit, People: in.People, Clock: in.Clock}
	h.LocalDemo = in.Config.IsLocal() && in.Config.ClerkSecretKey == ""
	return h
}

type subscriptions struct {
	fx.In
	Bus    event.Bus `optional:"true"`
	Repo   *postgres.SavingsRepository
	Roster roster.Service `optional:"true"`
}

func subscribeEnrolments(in subscriptions) error {
	if in.Bus == nil {
		return nil
	}
	if err := in.Bus.Subscribe(entitlement.ModuleActivated, "finance.activate_custody", in.Repo.ActivateCustody); err != nil {
		return fmt.Errorf("subscribe custody activation: %w", err)
	}
	if err := in.Bus.Subscribe(roster.EnrolmentChanged, "finance.open_savings", in.Repo.Enrolled); err != nil {
		return fmt.Errorf("subscribe finance: %w", err)
	}
	leavers := postgres.Leavers{Repo: in.Repo, Roster: in.Roster}
	if err := in.Bus.Subscribe(people.StudentStatusChanged, "finance.savings_leaver", leavers.StatusChanged); err != nil {
		return fmt.Errorf("subscribe leaving students: %w", err)
	}
	if err := in.Bus.Subscribe(people.StudentTransferred, "finance.savings_leaver", leavers.Transferred); err != nil {
		return fmt.Errorf("subscribe transferred students: %w", err)
	}
	return nil
}

var errNotImplemented = errors.New("finance: not implemented")

func (*service) BusinessDay(context.Context) (BusinessDay, error) {
	return BusinessDay{}, errNotImplemented
}

func (in accountInputs) depositStore() postgres.PendingStore {
	store := postgres.PendingStore{Repo: in.Repo}
	if in.People != nil && in.Classes != nil {
		store.ReceiptNames = func(ctx context.Context, staff, class value.ID, on value.Date) (string, string, error) {
			info, err := in.People.Staff(ctx, staff, on)
			if err != nil {
				return "", "", fmt.Errorf("receipt staff: %w", err)
			}
			name := ""
			if class != (value.ID{}) {
				name, err = in.Classes.ClassName(ctx, class)
				if err != nil {
					return "", "", fmt.Errorf("receipt class: %w", err)
				}
			}
			return info.FullName, name, nil
		}
	}
	if in.Flags != nil {
		store.Flags = in.Flags
	}
	in.Repo.Week = in.schoolWeek
	// Deposits stay fail-closed (501) until every cross-module provider is present.
	if in.Access != nil && in.People != nil && in.Roster != nil && in.Setting != nil && store.ReceiptNames != nil {
		store.Access = in.Access
		store.Directory = postgres.ClassDirectory{Clock: in.Clock, Access: in.Access, Roster: in.Roster, People: in.People}
		store.Numbers = in.Setting
		store.Cards = in.Repo
	}
	return store
}

type repositoryInputs struct {
	fx.In
	Pool      *pgxpool.Pool
	Clock     value.Clock
	Units     org.Jurisdiction       `optional:"true"`
	Audit     audit.Service          `optional:"true"`
	Documents document.UploadClaimer `optional:"true"`
}

func newRepository(in repositoryInputs) *postgres.SavingsRepository {
	r := postgres.NewSavingsRepository(in.Pool, in.Clock)
	if in.Units != nil {
		r.Region = in.Units.Regency
	}
	r.Audit, r.Documents = in.Audit, in.Documents
	return r
}

func (s *service) RegionalClearance(ctx context.Context, unit value.ID, on value.Date) (value.ID, error) {
	id, err := s.repo.RegionalClearance(ctx, unit, on)
	if errors.Is(err, domain.ErrNotCleared) {
		return value.ID{}, ErrSavingsNotCleared
	}
	return id, err
}

func (s *service) SavingsCleared(ctx context.Context, unit value.ID) (bool, error) {
	_, err := s.RegionalClearance(ctx, unit, value.Today(s.clock))
	if errors.Is(err, ErrSavingsNotCleared) {
		return false, nil
	}
	return err == nil, err
}

type activationGuard struct{ finance Service }

// rolloverMoney tells the principal what pupils still have open when a school year closes (0028 FR-009).
type rolloverMoney struct{}

func (rolloverMoney) CheckRollover(ctx context.Context, tx pgx.Tx, cohort roster.RolloverCohort) ([]roster.RolloverCheck, error) {
	savings, err := postgres.OpenSavings(ctx, tx, cohort.Graduates)
	if err != nil {
		return nil, err
	}
	fees, err := postgres.OpenFees(ctx, tx, slices.Concat(cohort.Graduates, cohort.Continuing))
	if err != nil {
		return nil, err
	}
	var out []roster.RolloverCheck
	for _, c := range []struct {
		code string
		open postgres.OpenMoney
	}{{"graduates_savings", savings}, {"unpaid_fees", fees}} {
		if c.open.Pupils > 0 {
			out = append(out, roster.RolloverCheck{Code: c.code, Severity: "warning", Count: c.open.Pupils, Total: &c.open.Total})
		}
	}
	return out, nil
}

func newActivationGuard(s Service) entitlement.ActivationGuard { return activationGuard{s} }
func (activationGuard) Module() string                         { return Name }
func (g activationGuard) Allow(ctx context.Context, unit value.ID, on value.Date) error {
	id, err := g.finance.RegionalClearance(ctx, unit, on)
	if errors.Is(err, ErrSavingsNotCleared) || (err == nil && id == (value.ID{})) {
		return &entitlement.GuardRefusal{Code: "savings-not-cleared"}
	}
	return err
}

// SeedRegionalCheck is restricted to the local system seeder. A rerun never supersedes a later refusal.
func (s *service) SeedRegionalCheck(ctx context.Context, unit value.ID) error {
	actor, ok := tenancy.ActorFrom(ctx)
	if !s.local || !ok || actor.Kind != tenancy.ActorSystem || actor.Subject != "seeder" || !tenancy.IsConsole(ctx) {
		return tenancy.ErrForbidden
	}
	recorder, err := value.ParseID(tenancy.LocalSubject)
	if err != nil {
		return err
	}
	day, err := value.ParseDate("2026-01-01")
	if err != nil {
		return err
	}
	_, err = s.repo.RecordRegionalCheck(ctx, domain.RegionalCheck{UnitID: unit, CheckedOn: day, ReviewBy: day.AddDays(3650), Authority: "Dinas Pendidikan Contoh", Region: SeedRegion, Scope: domain.VoluntarySavings, Outcome: "no_ban_found", Sources: "Contoh aturan tabungan sukarela untuk data uji", RecordedBy: recorder}, "seed-regional-v1")
	return err
}

func newUsageStep(in accountInputs, homerooms roster.Homerooms) UsageStep {
	return func(ctx context.Context, consoleURL string) error {
		clock := value.FixedClock{T: in.Clock.Now()}
		units, err := entitlement.ActiveUnits(ctx, consoleURL, Name, value.Today(clock))
		if err != nil {
			return fmt.Errorf("finance activations: %w", err)
		}
		step := application.Usage{Clock: clock, Store: in.Repo, Roles: in.Access, Roster: homerooms, Settings: in.Setting}
		return step.Run(ctx, units)
	}
}

// sweeper hands the worker the module's private repository.
type sweeper struct{ *postgres.SavingsRepository }

// feeReminders sends overdue counts to the treasurers who may read the report (spec 0019, FR-017).
func feeReminders(ent entitlement.Service, flags *flag.Store, staff access.Service, units org.Service) postgres.FeeReminders {
	return postgres.FeeReminders{
		Entitlement: ent,
		Enabled: func(ctx context.Context, unit value.ID) (bool, error) {
			return flags.Enabled(ctx, application.FeesFlag, unit, false)
		},
		Treasurers: func(ctx context.Context) ([]value.ID, error) { return ReminderReaders(ctx, staff, units) },
	}
}

// ReminderReaders names the treasurers of the unit in scope who may read its overdue bills.
func ReminderReaders(ctx context.Context, staff access.Service, units org.Service) ([]value.ID, error) {
	// Access answers the system only for a scope that names the unit's foundation too.
	scope, _ := tenancy.From(ctx)
	unit, err := units.Unit(ctx, scope.Unit)
	if err != nil {
		return nil, fmt.Errorf("unit of a fee reminder: %w", err)
	}
	scope.Foundation = unit.FoundationID
	ctx = tenancy.With(ctx, scope)
	members, err := staff.MembersWithRole(ctx, "treasurer")
	if err != nil || len(members) == 0 {
		return nil, err
	}
	holders, err := staff.HoldersOf(ctx, "finance.fee_aging.read", access.Target{})
	return slices.DeleteFunc(members, func(id value.ID) bool { return !slices.Contains(holders, id) }), err
}

// Worker expires overdue requests independently of interactive traffic.
var Worker = fx.Invoke(func(lc fx.Lifecycle, log *slog.Logger, s sweeper, ent entitlement.Service, flags *flag.Store, staff access.Service, units org.Service) {
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		var run context.Context
		run, cancel = context.WithCancel(context.Background())
		go func() {
			defer close(done)
			tick := time.NewTicker(5 * time.Minute)
			defer tick.Stop()
			for {
				select {
				case <-run.Done():
					return
				case <-tick.C:
					if err := s.SweepReports(run, ent); err != nil {
						log.ErrorContext(run, "report sweep failed", "err", err)
					}
					if err := s.SweepDeductions(run); err != nil {
						log.ErrorContext(run, "deduction expiry failed", "err", err)
					}
					if err := s.SweepLeavers(run); err != nil {
						log.ErrorContext(run, "leaver sweep failed", "err", err)
					}
					if err := s.SweepFeeReminders(run, feeReminders(ent, flags, staff, units)); err != nil {
						log.ErrorContext(run, "fee reminder sweep failed", "err", err)
					}
				}
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
})

// policyKeys declares finance's rows of the spec 0010 policy registry with their launch defaults.
func policyKeys() fx.Option {
	const maxAmount = value.Rupiah(100_000_000)
	amount := func(key string, def setting.AmountLimit, noLimit bool) setting.KeyDef {
		return setting.KeyDef{Key: key, Module: Name, Type: "amount_limit", Default: def, MinAmount: 1, MaxAmount: maxAmount, NoLimitOK: noLimit, Money: true}
	}
	clock := func(key string, hour, latest int) setting.KeyDef {
		return setting.KeyDef{Key: key, Module: Name, Type: "time_of_day", Default: setting.TimeOfDay{Hour: hour},
			Earliest: setting.TimeOfDay{Hour: 6}, Latest: setting.TimeOfDay{Hour: latest}}
	}
	choices := func(key string, def, options []string, money bool) setting.KeyDef {
		return setting.KeyDef{Key: key, Module: Name, Type: "choices", Default: def, Options: options, MinItems: 1, MaxItems: 2, Money: money}
	}
	integer := func(key string, def, low, high int32, money bool) setting.KeyDef {
		return setting.KeyDef{Key: key, Module: Name, Type: "integer", Default: def, MinInteger: low, MaxInteger: high, Money: money}
	}
	note := func(v value.Rupiah) setting.Denomination { return setting.Denomination{Value: v, Form: "note"} }
	coin := func(v value.Rupiah) setting.Denomination { return setting.Denomination{Value: v, Form: "coin"} }
	return setting.ProvidePolicies(
		choices("finance.collection_channels", []string{"collective"}, []string{"collective", "teller"}, true),
		amount("finance.deposit_line_max_amount", setting.AmountLimit{Amount: maxAmount}, false),
		choices("finance.receipt_channels", []string{"print"}, []string{"print", "email"}, false),
		clock("finance.handover_due_time", 13, 20),
		clock("finance.day_close_time", 15, 23),
		amount("finance.deduction_max_amount", setting.AmountLimit{NoLimit: true}, true),
		amount("finance.withdrawal_max_amount", setting.AmountLimit{NoLimit: true}, true),
		setting.KeyDef{Key: "finance.cash_denominations", Module: Name, Type: "denominations", Money: true,
			MinItems: 1, MaxItems: 50, MinAmount: 1, MaxAmount: maxAmount,
			Default: []setting.Denomination{note(100000), note(50000), note(20000), note(10000), note(5000), note(2000), note(1000),
				coin(1000), coin(500), coin(200), coin(100)}},
		setting.KeyDef{Key: "finance.school_week", Module: Name, Type: "weekdays", Money: true, MinItems: 1, MaxItems: 7,
			Default: []int32{1, 2, 3, 4, 5, 6}},
		integer("finance.deduction_expiry_days", 14, 1, 60, true),
		setting.KeyDef{Key: "finance.withdrawals_enabled", Module: Name, Type: "boolean", Default: true, Money: true},
		integer("finance.dormant_after_days", 180, 30, 730, false),
		// Registered now, used from v0.5.0 (spec 0029): not listed until it does something.
		setting.KeyDef{Key: "finance.payout_dates", Module: Name, Type: "dates", Default: []value.Date{}, MaxItems: 12, Money: true, Unlisted: true},
	)
}

// ReconcileFees runs the nightly fee check of every unit under the reconcile login (spec 0019).
func ReconcileFees(ctx context.Context, pool *pgxpool.Pool, clock value.Clock, log *slog.Logger) error {
	return postgres.ReconcileFeesNightly(ctx, pool, clock, log)
}
