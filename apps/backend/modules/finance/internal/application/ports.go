// Package application holds finance's use cases, one file per command or
// query. A use case takes domain values, applies the domain rules and
// persists through the ports declared here, which module.go binds to the
// adapters. It imports no HTTP or database package, so it is unit tested with
// in-memory fakes.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// SavingsRepository persists savings. Each call is atomic; tests use an
// in-memory fake.
type SavingsRepository interface {
	Account(ctx context.Context, id value.ID) (domain.Account, error)
	// EnsureAccounts creates any missing savings accounts in the current unit
	// and returns the number of rows created.
	EnsureAccounts(ctx context.Context, accounts []domain.Account) (int, error)
	// RecordDeposit writes all lines and the domain.DepositCreated event
	// atomically and returns the batch ID. If the idempotency key was seen
	// before it returns the earlier batch ID and replayed = true without
	// writing anything.
	RecordDeposit(ctx context.Context, d domain.CollectiveDeposit) (batch value.ID, replayed bool, err error)
}

// Savings holds the savings use cases.
type Savings struct {
	Clearance func(context.Context) error
	repo      SavingsRepository
}

// NewSavings returns the savings use cases backed by repo.
func NewSavings(repo SavingsRepository) *Savings { return &Savings{repo: repo} }
