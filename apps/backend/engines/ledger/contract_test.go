package ledger_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestKindRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		kind ledger.Kind
		side ledger.Side
	}{
		{ledger.KindStudentSavings, ledger.Credit},
		{ledger.KindCustodyCash, ledger.Debit},
		{ledger.KindBank, ledger.Debit},
		{ledger.KindSuspense, ledger.Credit},
		{ledger.KindStaffReceivable, ledger.Debit},
		{ledger.KindPayableRecipient, ledger.Credit},
	}
	for _, tc := range tests {
		if !tc.kind.Valid() {
			t.Errorf("%q should be valid", tc.kind)
		}
		if got := tc.kind.NormalSide(); got != tc.side {
			t.Errorf("%q.NormalSide() = %q, want %q", tc.kind, got, tc.side)
		}
		if tc.kind.AllowsNegative() {
			t.Errorf("%q.AllowsNegative() should be false in v0.2.0", tc.kind)
		}
	}

	unknown := ledger.Kind("interest")
	if unknown.Valid() || unknown.NormalSide() != "" {
		t.Fatalf("unknown kind returned valid=%t side=%q", unknown.Valid(), unknown.NormalSide())
	}
}

func TestAccountSpecValid(t *testing.T) {
	t.Parallel()
	id := value.NewID()
	tests := []struct {
		name string
		spec ledger.AccountSpec
		want bool
	}{
		{"student_savings/student", ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: id}, true},
		{"student_savings missing id", ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent}, false},
		{"student_savings wrong holder", ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStaff, HolderID: id}, false},
		{"custody_cash/staff", ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: id}, true},
		{"custody_cash/safe", ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe}, true},
		{"custody_cash/safe with id", ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe, HolderID: id}, false},
		{"bank/bank_account", ledger.AccountSpec{Kind: ledger.KindBank, Holder: ledger.HolderBankAccount, HolderID: id}, true},
		{"suspense/unit", ledger.AccountSpec{Kind: ledger.KindSuspense, Holder: ledger.HolderUnit}, true},
		{"suspense/unit with id", ledger.AccountSpec{Kind: ledger.KindSuspense, Holder: ledger.HolderUnit, HolderID: id}, false},
		{"staff_receivable/staff", ledger.AccountSpec{Kind: ledger.KindStaffReceivable, Holder: ledger.HolderStaff, HolderID: id}, true},
		{"payable_recipient/recipient", ledger.AccountSpec{Kind: ledger.KindPayableRecipient, Holder: ledger.HolderRecipient, HolderID: id}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.spec.Valid(); got != tc.want {
				t.Fatalf("Valid() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestInsufficientBalanceError(t *testing.T) {
	t.Parallel()
	id := value.NewID()
	err := fmt.Errorf("post: %w", &ledger.InsufficientBalanceError{Account: id, Balance: 5000, Shortfall: 2000})
	var target *ledger.InsufficientBalanceError
	if !errors.As(err, &target) {
		t.Fatal("errors.As did not find InsufficientBalanceError")
	}
	if target.Account != id || target.Balance != 5000 || target.Shortfall != 2000 {
		t.Fatalf("unexpected fields: %+v", target)
	}
	if !strings.Contains(target.Error(), "Rp5.000") || !strings.Contains(target.Error(), "Rp2.000") {
		t.Fatalf("unexpected Error(): %q", target.Error())
	}
}

func TestBookAndReconcileStubsReturnError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	book := ledger.NewBook(nil, value.SystemClock{})
	id := value.NewID()
	day, _ := value.ParseDate("2027-01-11")

	if _, err := book.EnsureAccount(ctx, nil, ledger.AccountSpec{}); err == nil {
		t.Error("EnsureAccount stub returned nil error")
	}
	if err := book.CloseAccount(ctx, nil, id); err == nil {
		t.Error("CloseAccount stub returned nil error")
	}
	if _, err := book.Post(ctx, nil, ledger.Journal{}); err == nil {
		t.Error("Post stub returned nil error")
	}
	if _, err := book.Reverse(ctx, nil, id, "reason", day, ledger.Approval{}); err == nil {
		t.Error("Reverse stub returned nil error")
	}
	if err := book.LockThrough(ctx, nil, day); err == nil {
		t.Error("LockThrough stub returned nil error")
	}
	if _, err := book.OpenDay(ctx, nil); err == nil {
		t.Error("OpenDay stub returned nil error")
	}
	if _, _, err := book.LockedThrough(ctx, nil); err == nil {
		t.Error("LockedThrough stub returned nil error")
	}
	if _, err := book.Account(ctx, nil, id); err == nil {
		t.Error("Account stub returned nil error")
	}
	if _, err := book.AccountFor(ctx, nil, ledger.AccountSpec{}); err == nil {
		t.Error("AccountFor stub returned nil error")
	}
	if _, err := book.Journal(ctx, nil, id); err == nil {
		t.Error("Journal stub returned nil error")
	}
	if _, err := book.JournalBySource(ctx, nil, ledger.SourceTellerDeposit, id); err == nil {
		t.Error("JournalBySource stub returned nil error")
	}
	if _, err := book.Movements(ctx, nil, id, day, day, ledger.Page{}); err == nil {
		t.Error("Movements stub returned nil error")
	}
	if _, err := book.Balance(ctx, id, day); err == nil {
		t.Error("Balance stub returned nil error")
	}
	if _, err := ledger.Reconcile(ctx, nil, id); err == nil {
		t.Error("Reconcile stub returned nil error")
	}
}
