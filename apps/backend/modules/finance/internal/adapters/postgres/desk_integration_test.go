//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type deskPeople struct {
	people.Service
	guardian value.ID
	calls    atomic.Int32
}

func (p *deskPeople) Student(ctx context.Context, id value.ID) (people.StudentInfo, error) {
	scope, _ := tenancy.From(ctx)
	return people.StudentInfo{ID: id, UnitID: scope.Unit, FullName: "Murid Uji", Status: "active"}, nil
}
func (p *deskPeople) GuardianAuthority(_ context.Context, _, g value.ID, on value.Date) (value.ID, value.Date, *value.Date, error) {
	if g != p.guardian {
		return value.ID{}, on, nil, people.ErrNotFound
	}
	return g, on, nil, nil
}
func (p *deskPeople) VerifyGuardianPINFor(_ context.Context, _ value.ID, pin string, _ people.Purpose) error {
	p.calls.Add(1)
	if pin != "734219" {
		return &people.ErrPINIncorrect{AttemptsLeft: 4}
	}
	return nil
}
func TestDeskWithdrawal(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	g := &deskPeople{guardian: value.NewID()}
	x.store.People = g
	x.store.Numbers = &seqNumbers{}
	var safe value.ID
	if err := x.owner.QueryRow(x.ctx, "SELECT id FROM finance.ledger_account WHERE holder_kind='safe'").Scan(&safe); err != nil {
		t.Fatal(err)
	}
	create := func(key string) application.DeskCommand {
		d, _, err := x.store.Withdraw(x.ctx, x.counter, application.WithdrawCommand{Key: key, AccountID: x.account, PaidFromAccountID: safe, Amount: 15000})
		if err != nil {
			t.Fatal(err)
		}
		return application.DeskCommand{Kind: "withdrawal", Action: "approve", GuardianID: g.guardian, ID: d.ID, Version: 1, Key: key + "decision"}
	}
	if _, _, e := x.store.Withdraw(x.ctx, domain.CashActor{Teller: true, Staff: x.holder.Staff}, application.WithdrawCommand{Key: "wrong-source", AccountID: x.account, PaidFromAccountID: safe, Amount: 1}); !errors.Is(e, application.ErrSource) {
		t.Fatalf("teller safe: %v", e)
	}
	a, b := create("a"), create("b")
	revoked := x.store
	revoked.Entitlement = revokedFinance{}
	if _, _, e := revoked.DecideDebit(x.ctx, x.holder, a, "734219"); !errors.Is(e, domain.ErrForbidden) {
		t.Fatalf("revoked: %v", e)
	}
	if _, _, err := x.store.DecideDebit(x.ctx, x.counter, a, "734219"); !errors.Is(err, application.ErrMaker) {
		t.Fatal(err)
	}
	other := a
	other.GuardianID = value.NewID()
	if _, _, err := x.store.DecideDebit(x.ctx, x.holder, other, "734219"); !errors.Is(err, application.ErrGuardian) || g.calls.Load() != 0 {
		t.Fatal(err)
	}
	if _, _, err := x.store.DecideDebit(x.ctx, x.holder, a, "000000"); err == nil {
		t.Fatal("wrong PIN")
	}
	if _, e := x.owner.Exec(x.ctx, "UPDATE finance.savings_account SET status='frozen',frozen_reason='Periksa kembali' WHERE id=$1", x.account); e != nil {
		t.Fatal(e)
	}
	if _, _, e := x.store.DecideDebit(x.ctx, x.holder, a, "734219"); !errors.Is(e, application.ErrAccountInactive) {
		t.Fatalf("frozen: %v", e)
	}
	if _, e := x.owner.Exec(x.ctx, "UPDATE finance.savings_account SET status='active',frozen_reason=NULL WHERE id=$1", x.account); e != nil {
		t.Fatal(e)
	}
	results := make(chan error, 2)
	for _, c := range []application.DeskCommand{a, b} {
		go func() {
			d, _, err := x.store.DecideDebit(x.ctx, x.holder, c, "734219")
			if err == nil {
				again, replayed, e := x.store.DecideDebit(x.ctx, x.holder, c, "734219")
				if e != nil || !replayed || again.ID != d.ID || d.Status != "approved" || d.ReceiptNumber == "" {
					err = errors.New("receipt replay failed")
				}
			}
			results <- err
		}()
	}
	e1, e2 := <-results, <-results
	if e1 == nil {
		e1, e2 = e2, e1
	}
	if e2 != nil || (!errors.Is(e1, application.ErrStudentBalance) && !errors.Is(e1, application.ErrSafeBalance)) {
		t.Fatal(e1, e2)
	}
	if len(outboxPayloads[domain.WithdrawalRequestedV1](t, x, domain.WithdrawalRequested)) != 2 || len(outboxPayloads[domain.DebitDecidedV1](t, x, domain.WithdrawalPaid)) != 1 {
		t.Fatal("withdrawal events")
	}
	for _, name := range []string{"debit_approval", "pin_failure"} {
		assertCashIsolation(t, x, name)
	}
}

func TestDeskPayment(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	g := &deskPeople{guardian: value.NewID()}
	x.store.People = g
	x.store.Numbers = &seqNumbers{}
	var safe value.ID
	if err := x.owner.QueryRow(x.ctx, "SELECT id FROM finance.ledger_account WHERE holder_kind='safe'").Scan(&safe); err != nil {
		t.Fatal(err)
	}
	p, err := x.store.ChangePurpose(x.ctx, x.holder, application.PurposeCommand{Action: "create", Key: "purpose", Name: "Buku"})
	if err != nil {
		t.Fatal(err)
	}
	p, err = x.store.ChangePurpose(x.ctx, x.counter, application.PurposeCommand{ID: p.ID, Action: "approve", Version: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	batch := application.BatchCommand{Key: "batch", PurposeID: p.ID, Amount: 5000, AccountIDs: []value.ID{x.account}}
	b, err := x.store.CreateBatch(x.ctx, x.counter, batch)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.store.CreateBatch(x.ctx, x.counter, batch); err != nil {
		t.Fatal(err)
	}
	d := b.Deductions[0]

	for _, action := range []string{"approve", "decline"} {
		if action == "decline" {
			batch.Key = "second"
			b, err = x.store.CreateBatch(x.ctx, x.counter, batch)
			if err != nil {
				t.Fatal(err)
			}
			d = b.Deductions[0]
		}
		_, _, err = x.store.DecideDebit(x.ctx, x.holder, application.DeskCommand{Kind: "deduction", Action: action, GuardianID: g.guardian, ID: d.ID, Version: 1, Key: "decision" + action}, "734219")
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{domain.DeductionApproved, domain.DeductionDeclined} {
		if len(outboxPayloads[domain.DebitDecidedV1](t, x, name)) != 1 {
			t.Fatal(name)
		}
	}
	principal := domain.CashActor{Staff: value.NewID(), Principal: true}
	for _, key := range []string{"first", "second"} {
		payment, _, err := x.store.Payment(x.ctx, x.counter, application.PaymentCommand{Action: "create", Key: key + "payment", PurposeID: p.ID, PaidFromAccountID: safe, Amount: 5000, Recipient: "Penerbit", Reference: "Buku"})
		if err != nil {
			t.Fatal(err)
		}
		cmd := application.PaymentCommand{ID: payment.ID, Key: key + "approve", Action: "approve", Version: 1}
		maker := x.counter
		maker.Principal = true
		if _, _, e := x.store.Payment(x.ctx, maker, cmd); !errors.Is(e, application.ErrMaker) {
			t.Fatal(e)
		}
		_, _, err = x.store.Payment(x.ctx, principal, cmd)
		if key == "second" {
			if !errors.Is(err, application.ErrPayable) {
				t.Fatal(err)
			}
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, replayed, e := x.store.Payment(x.ctx, principal, cmd); e != nil || !replayed {
			t.Fatal("payment replay", e)
		}
	}
	if len(outboxPayloads[domain.PurposePaymentPaidV1](t, x, domain.PurposePaymentPaid)) != 1 {
		t.Fatal("payment events")
	}
	assertCashIsolation(t, x, "purpose_payment")
}

type revokedFinance struct{ cashAccess }

func (revokedFinance) Check(context.Context, string, bool) error { return domain.ErrForbidden }

func TestDeskConcurrentDecision(t *testing.T) {
	t.Parallel()

	x := cashSetup(t)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	g := &deskPeople{guardian: value.NewID()}
	x.store.People = g
	x.store.Numbers = &seqNumbers{}
	var safe value.ID
	if err := x.owner.QueryRow(x.ctx, "SELECT id FROM finance.ledger_account WHERE holder_kind='safe'").Scan(&safe); err != nil {
		t.Fatal(err)
	}
	create := func(key string) application.DeskCommand {
		d, _, err := x.store.Withdraw(x.ctx, x.counter, application.WithdrawCommand{Key: key, AccountID: x.account, PaidFromAccountID: safe, Amount: 15000})
		if err != nil {
			t.Fatal(err)
		}
		return application.DeskCommand{Kind: "withdrawal", Action: "approve", GuardianID: g.guardian, ID: d.ID, Version: 1, Key: key + "decision"}
	}

	cmd := create("race")
	results := make(chan error, 2)
	for _, key := range []string{"desk-a", "desk-b"} {
		go func() {
			c := cmd
			c.Key = key
			desk := domain.CashActor{Teller: true, Staff: value.NewID()}
			_, _, err := x.store.DecideDebit(x.ctx, desk, c, "734219")
			results <- err
		}()
	}
	first, second := <-results, <-results
	if first == nil {
		first, second = second, first
	}
	if !errors.Is(first, application.ErrRequestClosed) || second != nil || g.calls.Load() != 1 {
		t.Fatal(first, second)
	}
	if len(outboxPayloads[domain.DebitDecidedV1](t, x, domain.WithdrawalPaid)) != 1 {
		t.Fatal("duplicate payment")
	}
}
