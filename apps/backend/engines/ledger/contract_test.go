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
		{ledger.KindDepositClearing, ledger.Credit},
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
		{"clearing/unit", ledger.AccountSpec{Kind: ledger.KindDepositClearing, Holder: ledger.HolderUnit}, true},
		{"clearing/staff", ledger.AccountSpec{Kind: ledger.KindDepositClearing, Holder: ledger.HolderStaff, HolderID: id}, false},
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
	if !strings.Contains(target.Error(), "Rp 5.000") || !strings.Contains(target.Error(), "Rp 2.000") {
		t.Fatalf("unexpected Error(): %q", target.Error())
	}
}

func TestBookRefusesBeforeIO(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	book := ledger.NewBook(nil, value.SystemClock{})
	id := value.NewID()
	day, _ := value.ParseDate("2027-01-11")

	if _, err := book.EnsureAccount(ctx, nil, ledger.AccountSpec{}); err == nil {
		t.Error("EnsureAccount accepted an invalid spec")
	}
	if _, err := book.Post(ctx, nil, ledger.Journal{}); err == nil {
		t.Error("Post accepted an empty journal")
	}
	if _, err := book.Reverse(ctx, nil, id, "reason", day, ledger.Approval{}); err == nil {
		t.Error("Reverse accepted an invalid approval")
	}
	if err := book.LockThrough(ctx, nil, value.Date{}); err == nil {
		t.Error("LockThrough accepted a zero day")
	}
	if _, err := book.AccountFor(ctx, nil, ledger.AccountSpec{}); err == nil {
		t.Error("AccountFor accepted an invalid spec")
	}
	if _, err := book.Movements(ctx, nil, id, day, day, ledger.Page{Limit: 201}); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Errorf("Movements accepted limit 201: %v", err)
	}
	if _, err := book.Movements(ctx, nil, id, day, day, ledger.Page{Cursor: "not-a-cursor"}); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Errorf("Movements accepted a foreign cursor: %v", err)
	}
	if _, err := book.Movements(ctx, nil, id, day.AddDays(1), day, ledger.Page{}); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Errorf("Movements accepted a reversed day range: %v", err)
	}
	if _, err := book.Balance(ctx, id, value.Date{}); err == nil {
		t.Error("Balance accepted a zero day")
	}
	if _, err := book.Balance(ctx, id, day); err == nil {
		t.Error("Balance read without a tenant scope")
	}
	if _, err := ledger.Reconcile(ctx, nil, id); err == nil {
		t.Error("Reconcile ran without a transaction")
	}
}
