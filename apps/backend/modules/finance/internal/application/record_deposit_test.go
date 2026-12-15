package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestDepositUpdatesBalances(t *testing.T) {
	t.Parallel()
	a := domain.Account{ID: value.NewID(), StudentID: value.NewID()}
	b := domain.Account{ID: value.NewID(), StudentID: value.NewID(), Balance: 10000}
	store := newMemStore(a, b)
	svc := application.NewSavings(store)

	rc, err := svc.Deposit(context.Background(), domain.CollectiveDeposit{
		Key:   "k1",
		Lines: []domain.DepositLine{{AccountID: a.ID, Amount: 5000}, {AccountID: b.ID, Amount: 2000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rc.Total != 7000 || rc.Count != 2 {
		t.Fatalf("unexpected receipt %+v", rc)
	}
	got, _ := svc.Account(context.Background(), b.ID)
	if got.Balance != 12000 {
		t.Fatalf("balance = %d, want 12000", got.Balance)
	}
}

func TestDepositIsIdempotent(t *testing.T) {
	t.Parallel()
	a := domain.Account{ID: value.NewID()}
	store := newMemStore(a)
	svc := application.NewSavings(store)
	d := domain.CollectiveDeposit{Key: "same", Lines: []domain.DepositLine{{AccountID: a.ID, Amount: 1000}}}

	first, err := svc.Deposit(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Deposit(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if first.BatchID != second.BatchID {
		t.Fatal("retry should return the same batch")
	}
	if got, _ := svc.Account(context.Background(), a.ID); got.Balance != 1000 {
		t.Fatalf("balance = %d, want 1000", got.Balance)
	}
	if _, err := svc.Deposit(context.Background(), domain.CollectiveDeposit{
		Key:   "same",
		Lines: []domain.DepositLine{{AccountID: a.ID, Amount: 2000}},
	}); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Fatalf("reused key with different body: got %v, want ErrIdempotencyKeyReused", err)
	}
}

func TestDepositValidation(t *testing.T) {
	t.Parallel()
	id := value.NewID()
	tests := []struct {
		name  string
		lines []domain.DepositLine
		want  error
	}{
		{"empty", nil, domain.ErrEmptyDeposit},
		{"zero amount", []domain.DepositLine{{AccountID: id, Amount: 0}}, value.ErrNegativeAmount},
		{"exceeds max amount", []domain.DepositLine{{AccountID: id, Amount: domain.MaxLineAmount + 1}}, domain.ErrAmountTooLarge},
		{"duplicate", []domain.DepositLine{{AccountID: id, Amount: 1}, {AccountID: id, Amount: 1}}, domain.ErrDuplicateAccount},
		{"too many", make([]domain.DepositLine, domain.MaxLinesPerDeposit+1), domain.ErrTooManyLines},
	}
	svc := application.NewSavings(newMemStore())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := svc.Deposit(context.Background(), domain.CollectiveDeposit{Key: tc.name, Lines: tc.lines})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestEnsureAccountsIsIdempotent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := application.NewSavings(newMemStore())
	accs := []domain.Account{
		{ID: value.NewID(), StudentID: value.NewID()},
		{ID: value.NewID(), StudentID: value.NewID()},
	}
	created, err := svc.EnsureAccounts(ctx, accs)
	if err != nil || created != 2 {
		t.Fatalf("first EnsureAccounts: created=%d err=%v, want 2/nil", created, err)
	}
	created, err = svc.EnsureAccounts(ctx, accs)
	if err != nil || created != 0 {
		t.Fatalf("second EnsureAccounts: created=%d err=%v, want 0/nil", created, err)
	}
	if _, err := svc.EnsureAccounts(ctx, []domain.Account{{}}); !errors.Is(err, application.ErrInvalidAccount) {
		t.Fatalf("nil id: got %v, want ErrInvalidAccount", err)
	}
}
