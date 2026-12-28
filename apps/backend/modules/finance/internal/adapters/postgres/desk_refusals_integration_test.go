//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

const deskPIN = "734219"

// deskFixture is a unit whose safe and one student's savings both hold Rp15.000.
type deskFixture struct {
	cashFixture
	guardian  value.ID
	safe      value.ID
	principal domain.CashActor
}

func deskSetup(t *testing.T) deskFixture {
	t.Helper()
	x := deskFixture{cashFixture: cashSetup(t), principal: domain.CashActor{Staff: value.NewID(), Principal: true}}
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	g := &deskPeople{guardian: value.NewID()}
	x.guardian, x.store.People, x.store.Numbers = g.guardian, g, &seqNumbers{}
	if err := x.owner.QueryRow(x.ctx, "SELECT id FROM finance.ledger_account WHERE holder_kind='safe'").Scan(&x.safe); err != nil {
		t.Fatal(err)
	}
	return x
}

func (x deskFixture) withdraw(key string, amount value.Rupiah) (application.Deduction, error) {
	d, _, err := x.store.Withdraw(x.ctx, x.counter, application.WithdrawCommand{Key: key, AccountID: x.account, PaidFromAccountID: x.safe, Amount: amount})
	return d, err
}

func (x deskFixture) decide(kind, action string, d application.Deduction, pin string) error {
	_, _, err := x.store.DecideDebit(x.ctx, x.holder, application.DeskCommand{Kind: kind, Action: action, GuardianID: x.guardian, ID: d.ID, Version: d.Version, Key: action + d.ID.String()}, pin)
	return err
}

func (x deskFixture) purpose(t *testing.T) application.DeductionPurpose {
	t.Helper()
	p, err := x.store.ChangePurpose(x.ctx, x.holder, application.PurposeCommand{Action: "create", Key: "purpose", Name: "Buku"})
	if err != nil {
		t.Fatal(err)
	}
	p, err = x.store.ChangePurpose(x.ctx, x.counter, application.PurposeCommand{ID: p.ID, Action: "approve", Version: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (x deskFixture) status(t *testing.T, id value.ID) string {
	t.Helper()
	var status string
	if err := x.owner.QueryRow(x.ctx, "SELECT status FROM finance.debit_request WHERE id=$1", id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func (x deskFixture) overdue(t *testing.T, id value.ID) {
	t.Helper()
	if _, err := x.owner.Exec(x.ctx, "UPDATE finance.debit_request SET requested_at=now()-interval '15 days',expires_at=now()-interval '1 minute' WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}
}

// failingPIN refuses every PIN with err.
type failingPIN struct {
	*deskPeople
	err error
}

func (p failingPIN) VerifyGuardianPINFor(context.Context, value.ID, string, people.Purpose) error {
	return p.err
}

// TestDeskPINFailures covers AC-010 and AC-029: a refused PIN keeps the request pending and leaves an audited failure
// that never holds the PIN.
func TestDeskPINFailures(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	log := &auditLog{}
	x.store.Audit = log
	d, err := x.withdraw("one", 1000)
	if err != nil {
		t.Fatal(err)
	}
	created := len(log.entries)
	const wrong = "918273"
	known := x.store.People.(*deskPeople)
	for _, c := range []struct {
		outcome string
		err     error
	}{
		{"incorrect", &people.ErrPINIncorrect{AttemptsLeft: 4}},
		{"locked", &people.ErrPINLocked{}},
		{"not_set", people.ErrPINNotSet},
	} {
		x.store.People = failingPIN{known, c.err}
		if err = x.decide("withdrawal", "approve", d, wrong); !errors.Is(err, c.err) {
			t.Fatalf("%s: %v", c.outcome, err)
		}
		var n int
		if err = x.owner.QueryRow(x.ctx, "SELECT count(*) FROM finance.pin_failure WHERE request_id=$1 AND guardian_id=$2 AND desk_staff_id=$3 AND outcome=$4", d.ID, x.guardian, x.holder.Staff, c.outcome).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d rows, %v", c.outcome, n, err)
		}
	}
	if got := x.status(t, d.ID); got != "pending_approval" {
		t.Fatal(got)
	}
	if len(log.entries) != created+3 {
		t.Fatalf("audit entries: %+v", log.entries)
	}
	for _, e := range log.entries[created:] {
		if e.Action != "finance.withdrawal.pin_failure" || e.TargetID != d.ID {
			t.Fatalf("audit entry: %+v", e)
		}
	}
	x.store.People = known
	if err = x.decide("withdrawal", "approve", d, deskPIN); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(log.entries)
	if err != nil {
		t.Fatal(err)
	}
	var stored string
	err = x.owner.QueryRow(x.ctx, `SELECT concat((SELECT json_agg(p) FROM finance.pin_failure p),(SELECT json_agg(a) FROM finance.debit_approval a),
(SELECT json_agg(o.payload) FROM finance.outbox o),(SELECT json_agg(i) FROM finance.idempotency i))`).Scan(&stored)
	if err != nil {
		t.Fatal(err)
	}
	// Quoted, so digits inside an ID or a timestamp never match.
	for _, pin := range []string{wrong, deskPIN} {
		if strings.Contains(string(raw)+stored, `"`+pin+`"`) {
			t.Fatal("a PIN was stored")
		}
	}
}

// TestDeskPurposeDeactivated covers the second half of AC-016.
func TestDeskPurposeDeactivated(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	p := x.purpose(t)
	b, err := x.store.CreateBatch(x.ctx, x.counter, application.BatchCommand{Key: "batch", PurposeID: p.ID, Amount: 5000, AccountIDs: []value.ID{x.account}})
	if err != nil {
		t.Fatal(err)
	}
	p, err = x.store.ChangePurpose(x.ctx, x.holder, application.PurposeCommand{ID: p.ID, Action: "deactivate", Version: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.store.ChangePurpose(x.ctx, x.counter, application.PurposeCommand{ID: p.ID, Action: "approve", Version: p.Version}); err != nil {
		t.Fatal(err)
	}
	if err = x.decide("deduction", "approve", b.Deductions[0], deskPIN); !errors.Is(err, application.ErrInactivePurpose) {
		t.Fatal(err)
	}
	if got := x.status(t, b.Deductions[0].ID); got != "pending_approval" {
		t.Fatal(got)
	}
}

type withdrawalSettings struct {
	setting.Service
	enabled bool
	limit   value.Rupiah
}

func (s withdrawalSettings) Policy(_ context.Context, key string, _ value.Date, out any) error {
	switch key {
	case "finance.withdrawals_enabled":
		*out.(*bool) = s.enabled
	case "finance.withdrawal_max_amount":
		*out.(*setting.AmountLimit) = setting.AmountLimit{Amount: s.limit}
	}
	return nil
}

// TestWithdrawalRules covers AC-021: the unit's limit and switch hold at the request and again at the desk, a closed
// account is refused, and the teller's custody never goes below zero.
func TestWithdrawalRules(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	x.store.Settings = withdrawalSettings{enabled: true, limit: 6000}
	if _, err := x.withdraw("above", 6001); !errors.Is(err, application.ErrWithdrawalLimit) {
		t.Fatal(err)
	}
	d, err := x.withdraw("within", 6000)
	if err != nil {
		t.Fatal(err)
	}
	x.store.Settings = withdrawalSettings{enabled: false, limit: 6000}
	if _, err = x.withdraw("off", 1000); !errors.Is(err, application.ErrWithdrawalOff) {
		t.Fatal(err)
	}
	if err = x.decide("withdrawal", "approve", d, deskPIN); !errors.Is(err, application.ErrWithdrawalOff) {
		t.Fatal(err)
	}
	x.store.Settings = withdrawalSettings{enabled: true, limit: 5999}
	if err = x.decide("withdrawal", "approve", d, deskPIN); !errors.Is(err, application.ErrWithdrawalLimit) {
		t.Fatal(err)
	}
	x.store.Settings = nil

	// The teller's own drawer is empty after the handover, so the student's balance covers the request and the cash does not.
	teller := domain.CashActor{Teller: true, Staff: x.holder.Staff}
	short, _, err := x.store.Withdraw(x.ctx, teller, application.WithdrawCommand{Key: "drawer", AccountID: x.account, PaidFromAccountID: x.cash, Amount: 1000})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = x.store.DecideDebit(x.ctx, x.counter, application.DeskCommand{Kind: "withdrawal", Action: "approve", GuardianID: x.guardian, ID: short.ID, Version: 1, Key: "short"}, deskPIN)
	if !errors.Is(err, application.ErrSafeBalance) {
		t.Fatal(err)
	}

	if _, err = x.owner.Exec(x.ctx, "UPDATE finance.savings_account SET status='frozen',frozen_reason='Periksa kembali' WHERE id=$1", x.account); err != nil {
		t.Fatal(err)
	}
	if _, err = x.withdraw("inactive", 1000); !errors.Is(err, application.ErrAccountInactive) {
		t.Fatal(err)
	}
}

// TestDebitExpiry covers AC-018 and AC-023: a late approval is refused before the job runs, and the job on the worker's
// login closes both kinds. Only a deduction has an expiry event.
func TestDebitExpiry(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	p := x.purpose(t)
	b, err := x.store.CreateBatch(x.ctx, x.counter, application.BatchCommand{Key: "batch", PurposeID: p.ID, Amount: 5000, AccountIDs: []value.ID{x.account}})
	if err != nil {
		t.Fatal(err)
	}
	w, err := x.withdraw("late", 5000)
	if err != nil {
		t.Fatal(err)
	}
	wib := time.FixedZone("WIB", 7*60*60)
	if want := w.RequestedAt.In(wib).Format(time.DateOnly); w.ExpiresAt.Add(-time.Second).In(wib).Format(time.DateTime) != want+" 23:59:59" {
		t.Fatalf("a withdrawal lasts until the day ends in Jakarta, not %v", w.ExpiresAt)
	}
	declined, err := x.withdraw("declined", 5000)
	if err != nil {
		t.Fatal(err)
	}
	if err = x.decide("withdrawal", "decline", declined, deskPIN); err != nil || x.status(t, declined.ID) != "declined" {
		t.Fatal("decline", err)
	}
	late := map[string]application.Deduction{"deduction": b.Deductions[0], "withdrawal": w}
	for kind, d := range late {
		x.overdue(t, d.ID)
		if err = x.decide(kind, "approve", d, deskPIN); !errors.Is(err, application.ErrRequestExpired) {
			t.Fatalf("%s: %v", kind, err)
		}
	}
	cfg := x.owner.Config()
	cfg.ConnConfig.User, cfg.ConnConfig.Password = testpg.WorkerRole, "worker_rw"
	cfg.ConnConfig.RuntimeParams["search_path"] = "finance"
	pool, err := pgxpool.NewWithConfig(x.ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	log := &auditLog{}
	worker := postgres.NewSavingsRepository(pool, value.SystemClock{})
	worker.Audit = log
	if err = worker.SweepDeductions(t.Context()); err != nil {
		t.Fatal(err)
	}
	for kind, d := range late {
		if got := x.status(t, d.ID); got != "expired" {
			t.Fatalf("%s: %s", kind, got)
		}
	}
	if len(log.entries) != 2 || len(outboxPayloads[domain.DebitDecidedV1](t, x.cashFixture, domain.DeductionExpired)) != 1 {
		t.Fatalf("audit %+v", log.entries)
	}
}

// TestDebitsNeverOverdraw covers AC-032 on the real ledger: whatever order requests and decisions come in, no account
// drops below zero, every journal sums to zero and every posted debit has its guardian's approval.
func TestDebitsNeverOverdraw(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	p := x.purpose(t)
	step := 0
	rapid.Check(t, func(r *rapid.T) {
		for range rapid.IntRange(1, 4).Draw(r, "steps") {
			step++
			key := fmt.Sprintf("step-%d", step)
			amount := value.Rupiah(rapid.Int64Range(1, 6000).Draw(r, "amount"))
			var err error
			switch rapid.SampledFrom([]string{"deposit", "deduction", "withdrawal", "payment"}).Draw(r, "operation") {
			case "deposit":
				d := deposit(key, []value.ID{x.account})
				d.Lines[0].Amount = amount
				_, err = x.pending.Submit(x.ctx, domain.Submission{CollectiveDeposit: d, Class: x.class})
			case "deduction":
				b, e := x.store.CreateBatch(x.ctx, x.counter, application.BatchCommand{Key: key, PurposeID: p.ID, Amount: amount, AccountIDs: []value.ID{x.account}})
				if e != nil {
					r.Fatal(e)
				}
				err = x.decide("deduction", rapid.SampledFrom([]string{"approve", "decline"}).Draw(r, "decision"), b.Deductions[0], deskPIN)
			case "withdrawal":
				d, e := x.withdraw(key, amount)
				if e != nil {
					r.Fatal(e)
				}
				err = x.decide("withdrawal", rapid.SampledFrom([]string{"approve", "decline"}).Draw(r, "decision"), d, deskPIN)
			case "payment":
				pay, _, e := x.store.Payment(x.ctx, x.counter, application.PaymentCommand{Action: "create", Key: key, PurposeID: p.ID, PaidFromAccountID: x.safe, Amount: amount, Recipient: "Penerbit", Reference: "Buku"})
				if e == nil {
					_, _, e = x.store.Payment(x.ctx, x.principal, application.PaymentCommand{ID: pay.ID, Key: key + "-approve", Action: "approve", Version: 1})
				}
				err = e
			}
			if err != nil && !errors.Is(err, application.ErrStudentBalance) && !errors.Is(err, application.ErrSafeBalance) && !errors.Is(err, application.ErrPayable) {
				r.Fatal(err)
			}
		}
		var negative, unbalanced, unapproved int
		if err := x.owner.QueryRow(x.ctx, `SELECT (SELECT count(*) FROM finance.ledger_account WHERE balance<0),
(SELECT count(*) FROM (SELECT 1 FROM finance.ledger_posting GROUP BY journal_id HAVING sum(amount)<>0) j),
(SELECT count(*) FROM finance.debit_request d WHERE d.journal_id IS NOT NULL AND NOT EXISTS
 (SELECT 1 FROM finance.debit_approval a WHERE a.request_id=d.id AND a.decision='approved'))`).Scan(&negative, &unbalanced, &unapproved); err != nil {
			r.Fatal(err)
		}
		if negative+unbalanced+unapproved != 0 {
			r.Fatalf("negative %d, unbalanced %d, unapproved %d", negative, unbalanced, unapproved)
		}
	})
}
