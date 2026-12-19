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

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "finance"

//go:embed migrations/*.sql
var migrations embed.FS

type rollout struct {
	fx.In
	Flags *flag.Store `optional:"true"`
}

// Module is the finance module. It needs access for the tenant scope of its
// routes.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(postgres.NewSavingsRepository, fx.As(new(application.SavingsRepository)), fx.As(fx.Self())),
		application.NewSavings,
		func(repo *postgres.SavingsRepository, s *application.Savings, c config.Config, flags rollout) *http.Savings {
			h := http.NewSavings(s)
			store := postgres.PendingStore{Repo: repo}
			if flags.Flags != nil {
				store.Flags = flags.Flags
			}
			h.Deposits = application.Deposits{Store: store}
			h.LocalDemo = c.IsLocal() && c.ClerkSecretKey == ""
			return h
		},
	),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)))),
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
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
)

// service implements Service on top of the use cases.
type service struct {
	savings *application.Savings
	local   bool
}

func newService(s *application.Savings, c config.Config) *service {
	return &service{savings: s, local: c.IsLocal()}
}

var errNotImplemented = errors.New("finance: not implemented")

func (s *service) SavingsBalance(ctx context.Context, account value.ID) (Balance, error) {
	acc, err := s.savings.Account(ctx, account)
	if err != nil {
		return Balance{}, err
	}
	return Balance{AccountID: acc.ID, StudentID: acc.StudentID, Amount: acc.Balance}, nil
}

func (s *service) SavingsAccountOf(context.Context, value.ID) (SavingsAccountInfo, error) {
	return SavingsAccountInfo{}, errNotImplemented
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

func (*service) RegionalClearance(context.Context, value.ID, value.Date) (value.ID, error) {
	return value.ID{}, errNotImplemented
}
func (*service) SavingsCleared(context.Context, value.ID) (bool, error) {
	return false, errNotImplemented
}

func (*service) BusinessDay(context.Context) (BusinessDay, error) {
	return BusinessDay{}, errNotImplemented
}
