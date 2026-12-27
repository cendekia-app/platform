//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// classRoster places each student in one class on every day.
type classRoster map[value.ID]value.ID

func (r classRoster) StudentsIn(_ context.Context, class value.ID, _ value.Date) ([]value.ID, error) {
	var out []value.ID
	for student, c := range r {
		if c == class {
			out = append(out, student)
		}
	}
	return out, nil
}

func (r classRoster) ClassGroupOf(_ context.Context, student value.ID, _ value.Date) (value.ID, error) {
	class, ok := r[student]
	if !ok {
		return class, roster.ErrNotFound
	}
	return class, nil
}

type payoutFixture struct {
	cashFixture
	clock     *stepClock
	guardian  *deskPeople
	principal domain.CashActor
	teller    domain.CashActor
	student   value.ID
	safe      value.ID
	places    classRoster
}

// payoutSetup starts with Rp15.000 in one pupil's savings and in the safe.
func payoutSetup(t *testing.T) payoutFixture {
	t.Helper()
	clock := &stepClock{now: time.Date(2027, 6, 14, 3, 0, 0, 0, time.UTC)}
	x := payoutFixture{cashFixture: cashSetupClock(t, clock), clock: clock, guardian: &deskPeople{guardian: value.NewID()}, principal: domain.CashActor{Staff: value.NewID(), Principal: true}}
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	if err := x.owner.QueryRow(x.ctx, `SELECT (SELECT id FROM finance.ledger_account WHERE holder_kind='safe'),student_id FROM finance.savings_account WHERE id=$1`, x.account).Scan(&x.safe, &x.student); err != nil {
		t.Fatal(err)
	}
	x.places = classRoster{x.student: x.class}
	x.store.People, x.store.Roster, x.store.Numbers = x.guardian, x.places, &seqNumbers{}
	x.teller = domain.CashActor{Staff: x.holder.Staff, Teller: true}
	return x
}

func (x payoutFixture) today() value.Date { return value.Today(x.clock) }

func (x payoutFixture) plan(t *testing.T, key string, on value.Date) domain.PayoutBatch {
	t.Helper()
	b, _, err := x.store.PlanPayout(x.ctx, x.counter, domain.PayoutPlan{Key: key, PayOn: on, Classes: []value.ID{x.class}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (x payoutFixture) open(t *testing.T, key string) domain.PayoutBatch {
	t.Helper()
	b := x.plan(t, key, x.today())
	b, err := x.store.DecidePayout(x.ctx, x.principal, domain.PayoutDecision{ID: b.ID, Version: b.Version, Action: "approve"})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (x payoutFixture) due(t *testing.T) []domain.DuePayout {
	t.Helper()
	due, err := x.store.DuePayouts(x.ctx, application.EveryPayout())
	if err != nil {
		t.Fatal(err)
	}
	return due
}

func (x payoutFixture) command(key string) domain.PayCommand {
	return domain.PayCommand{Key: key, Account: x.account, PaidFrom: x.safe, Guardian: x.guardian.guardian, Amount: 15000}
}

func (x payoutFixture) balances(t *testing.T) (savings, safe, desk value.Rupiah, status string) {
	t.Helper()
	if err := x.owner.QueryRow(x.ctx, `SELECT l.balance,(SELECT balance FROM finance.ledger_account WHERE id=$2),(SELECT balance FROM finance.ledger_account WHERE id=$3),a.status
 FROM finance.savings_account a JOIN finance.ledger_account l ON l.id=a.ledger_account_id WHERE a.id=$1`, x.account, x.safe, x.cash).Scan(&savings, &safe, &desk, &status); err != nil {
		t.Fatal(err)
	}
	return savings, safe, desk, status
}

func (x payoutFixture) untouched(t *testing.T, why string) {
	t.Helper()
	var paid int
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.payout`).Scan(&paid); err != nil {
		t.Fatal(err)
	}
	if savings, safe, _, _ := x.balances(t); savings != 15000 || safe != 15000 || paid != 0 {
		t.Fatalf("%s moved money: savings %d safe %d payouts %d", why, savings, safe, paid)
	}
}

func (x payoutFixture) emit(t *testing.T, name string, payload any) {
	t.Helper()
	unit := mustUnit(x.ctx)
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	e := event.Event{ID: value.NewID(), Name: name, UnitID: unit, Payload: raw}
	l := postgres.Leavers{Repo: x.store.Repo, Roster: x.places}
	handle := l.StatusChanged
	if name == people.StudentTransferred {
		handle = l.Transferred
	}
	for range 2 { // The relay may deliver twice.
		if err = handle(x.ctx, e); err != nil {
			t.Fatal(err)
		}
	}
}

func mustUnit(ctx context.Context) value.ID {
	scope, _ := tenancy.From(ctx)
	return scope.Unit
}

func (x payoutFixture) leave(t *testing.T, how string) value.ID {
	t.Helper()
	entry := value.NewID()
	x.emit(t, people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Event: how, EffectiveOn: x.today(), StatusEntryID: entry})
	return entry
}

// AC-001 and AC-002.
func TestPayoutPlanAndApproval(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	empty := value.NewID()
	for name, tt := range map[string]struct {
		plan domain.PayoutPlan
		want error
	}{
		"yesterday":  {domain.PayoutPlan{PayOn: x.today().AddDays(-1), Classes: []value.ID{x.class}}, domain.ErrPayoutDatePast},
		"no savings": {domain.PayoutPlan{PayOn: x.today(), Classes: []value.ID{empty}}, domain.ErrPayoutNothing},
	} {
		tt.plan.Key = "refused"
		if _, _, err := x.store.PlanPayout(x.ctx, x.counter, tt.plan); !errors.Is(err, tt.want) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	tomorrow := x.today().AddDays(1)
	b := x.plan(t, "plan", tomorrow)
	if again := x.plan(t, "plan", tomorrow); again.ID != b.ID {
		t.Fatal("the same request planned a second payout")
	}
	if len(b.Classes) != 1 || b.Classes[0].Remaining != 1 || b.Classes[0].RemainingAmount != 15000 {
		t.Fatalf("plan shows %+v", b.Classes)
	}
	if _, _, err := x.store.PlanPayout(x.ctx, x.counter, domain.PayoutPlan{Key: "busy", PayOn: tomorrow, Classes: []value.ID{x.class}}); !errors.Is(err, domain.ErrPayoutClassBusy) {
		t.Fatalf("class planned twice: %v", err)
	}
	maker := x.counter
	maker.Principal = true
	approve := domain.PayoutDecision{ID: b.ID, Version: 1, Action: "approve"}
	if _, err := x.store.DecidePayout(x.ctx, maker, approve); !errors.Is(err, domain.ErrPayoutMaker) {
		t.Fatalf("maker approved: %v", err)
	}
	if _, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("waiting"), "734219"); !errors.Is(err, domain.ErrPayoutNotDue) {
		t.Fatalf("paid before approval: %v", err)
	}
	tasks, err := x.store.Tasks(x.ctx, x.principal, application.TaskFilter{Limit: 10})
	if err != nil || len(tasks) != 1 || tasks[0].Kind != "payout_awaiting_approval" || *tasks[0].Target != b.ID {
		t.Fatalf("principal's tasks %+v %v", tasks, err)
	}
	if _, err := x.store.DecidePayout(x.ctx, x.principal, approve); err != nil {
		t.Fatal(err)
	}
	if n := len(x.due(t)); n != 0 {
		t.Fatalf("%d pupils listed before the day", n)
	}
	x.clock.set(x.clock.Now().Add(24 * time.Hour))
	due := x.due(t)
	if len(due) != 1 || due[0].Balance != 15000 || due[0].Reason != domain.PayoutScheduled || *due[0].Class != x.class || *due[0].Batch != b.ID {
		t.Fatalf("due on the day %+v", due)
	}
	if _, _, err = x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219"); err != nil {
		t.Fatal(err)
	}
	if _, err = x.store.DecidePayout(x.ctx, x.counter, domain.PayoutDecision{ID: b.ID, Version: 2, Action: "cancel", Reason: "Salah rombel"}); !errors.Is(err, domain.ErrPayoutPaid) {
		t.Fatalf("cancelled after a payment: %v", err)
	}
	if len(outboxPayloads[domain.PayoutRequestedV1](t, x.cashFixture, domain.PayoutRequested)) != 1 {
		t.Fatal("the principal was not told once")
	}
}

// AC-003 and AC-009: a teller pays from their own cash, once, however often the desk sends it.
func TestPayoutFromTellerCash(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.deposit(t, "float", 20000) // Not counted yet, so it is in the teller's hands and not in the balance.
	b := x.open(t, "day")
	c := x.command("pay")
	if _, _, err := x.store.PayPayout(x.ctx, x.teller, c, "734219"); !errors.Is(err, application.ErrSource) {
		t.Fatalf("teller opened the safe: %v", err)
	}
	c.PaidFrom = x.cash
	other := c
	other.Key = "second-desk"
	results := make(chan error, 2)
	for _, cmd := range []domain.PayCommand{c, other} {
		go func() {
			_, _, err := x.store.PayPayout(x.ctx, x.teller, cmd, "734219")
			results <- err
		}()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, domain.ErrPayoutNotDue) {
		t.Fatalf("two desks: %v and %v", first, second)
	}
	savings, safe, desk, status := x.balances(t)
	if savings != 0 || safe != 15000 || desk != 5000 || status != "active" {
		t.Fatalf("savings %d safe %d desk %d %s", savings, safe, desk, status)
	}
	paid, err := x.store.Payouts(x.ctx, application.PayoutFilter{Scope: access.Filter{All: true}, Batch: b.ID, Limit: 10})
	if err != nil || len(paid) != 1 || paid[0].Amount != 15000 || paid[0].ReceiptNumber == "" || paid[0].Guardian != x.guardian.guardian || paid[0].PaidBy != x.teller.Staff || paid[0].ClosedAccount {
		t.Fatalf("payment %+v %v", paid, err)
	}
	batches, err := x.store.PayoutBatches(x.ctx, application.EveryPayout())
	if err != nil || len(batches) != 1 || batches[0].Classes[0].Paid != 1 || batches[0].Classes[0].PaidAmount != 15000 || batches[0].Classes[0].Remaining != 0 {
		t.Fatalf("progress %+v %v", batches, err)
	}
	events := outboxPayloads[domain.SavingsPaidOutV1](t, x.cashFixture, domain.SavingsPaidOut)
	if len(events) != 1 || events[0].Amount != 15000 || events[0].Closed {
		t.Fatalf("events %+v", events)
	}
	for _, table := range []string{"payout_batch", "payout_batch_class", "payout"} {
		assertCashIsolation(t, x.cashFixture, table)
	}
}

// Money paid from the teller's own cash leaves less to hand over than the slips say; every slip is still credited.
func TestHandoverAfterPayingFromOwnCash(t *testing.T) {
	t.Parallel()
	for name, deposited := range map[string]value.Rupiah{"some cash left": 20000, "no cash left": 15000} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			x := payoutSetup(t)
			x.deposit(t, "float", deposited)
			x.open(t, "day")
			c := x.command("pay")
			c.PaidFrom = x.cash
			if _, _, err := x.store.PayPayout(x.ctx, x.teller, c, "734219"); err != nil {
				t.Fatal(err)
			}
			x.closeHandover(t, "after")
			if savings, safe, desk, _ := x.balances(t); savings != deposited || desk != 0 || safe != deposited {
				t.Fatalf("savings %d safe %d desk %d", savings, safe, desk)
			}
			if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "empty", Cash: x.cash}); !errors.Is(err, domain.ErrNothing) {
				t.Fatalf("nothing left: %v", err)
			}
		})
	}
}

func TestPayoutReplay(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.open(t, "day")
	first, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
	if err != nil {
		t.Fatal(err)
	}
	again, replayed, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
	if err != nil || !replayed || again.ID != first.ID || again.ReceiptNumber != first.ReceiptNumber {
		t.Fatalf("replay %+v %v %v", again, replayed, err)
	}
}

// AC-004.
func TestPayoutRefusals(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.open(t, "day")
	refuse := func(why string, want error, change func(*domain.PayCommand), pin string) {
		t.Helper()
		c := x.command("refused")
		if change != nil {
			change(&c)
		}
		if _, _, err := x.store.PayPayout(x.ctx, x.counter, c, pin); !errors.Is(err, want) {
			t.Fatalf("%s: %v", why, err)
		}
		x.untouched(t, why)
	}
	refuse("another amount", domain.ErrPayoutAmount, func(c *domain.PayCommand) { c.Amount = 14000 }, "734219")
	refuse("another guardian", application.ErrGuardian, func(c *domain.PayCommand) { c.Guardian = value.NewID() }, "734219")
	refuse("unknown account", domain.ErrCashMissing, func(c *domain.PayCommand) { c.Account = value.NewID() }, "734219")
	if n := x.guardian.calls.Load(); n != 0 {
		t.Fatalf("PIN asked %d times before the payment was allowed", n)
	}
	var wrong *people.ErrPINIncorrect
	if _, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pin"), "000000"); !errors.As(err, &wrong) {
		t.Fatalf("wrong PIN: %v", err)
	}
	x.untouched(t, "wrong PIN")
	assertCashIsolation(t, x.cashFixture, "payout_pin_failure")

	if _, err := x.owner.Exec(x.ctx, `UPDATE finance.savings_account SET status='frozen',frozen_reason='Periksa kembali' WHERE id=$1`, x.account); err != nil {
		t.Fatal(err)
	}
	refuse("frozen", domain.ErrAccountFrozen, nil, "734219")
	if _, err := x.owner.Exec(x.ctx, `UPDATE finance.savings_account SET status='active',frozen_reason=NULL WHERE id=$1`, x.account); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.store.Withdraw(x.ctx, x.counter, application.WithdrawCommand{Key: "debit", AccountID: x.account, PaidFromAccountID: x.safe, Amount: 1000}); err != nil {
		t.Fatal(err)
	}
	refuse("a waiting debit", domain.ErrDebitPending, nil, "734219")
	off := x.store
	off.Flags = cashFlags{}
	if _, _, err := off.PayPayout(x.ctx, x.counter, x.command("off"), "734219"); !errors.Is(err, domain.ErrCustodyDisabled) {
		t.Fatalf("flag off: %v", err)
	}
}

func TestPayoutNeedsEnoughCash(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.deposit(t, "float", 5000)
	x.open(t, "day")
	c := x.command("pay")
	c.PaidFrom = x.cash
	if _, _, err := x.store.PayPayout(x.ctx, x.teller, c, "734219"); !errors.Is(err, application.ErrSafeBalance) {
		t.Fatal(err)
	}
	x.untouched(t, "short cash")
}

// AC-007 and BR-004.
func TestPayoutEndKeepsUncollected(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	b := x.open(t, "day")
	ended, err := x.store.DecidePayout(x.ctx, x.counter, domain.PayoutDecision{ID: b.ID, Version: b.Version, Action: "close"})
	if err != nil || ended.Status != "closed" {
		t.Fatalf("end %+v %v", ended, err)
	}
	x.untouched(t, "ending")
	if len(x.due(t)) != 0 {
		t.Fatal("an ended payout still lists pupils")
	}
	x.open(t, "next") // The class is free for another day.
}

// AC-005 and AC-006.
func TestPayoutWhenPupilLeaves(t *testing.T) {
	t.Parallel()
	for _, how := range []string{domain.LeftGraduated, domain.LeftWithdrawn} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			x := payoutSetup(t)
			entry := x.leave(t, how)
			due := x.due(t)
			if len(due) != 1 || due[0].Reason != how || due[0].Batch != nil || *due[0].Class != x.class || !due[0].Left() {
				t.Fatalf("due %+v", due)
			}
			tasks, err := x.store.Tasks(x.ctx, x.counter, application.TaskFilter{Limit: 10})
			if err != nil || len(tasks) == 0 || tasks[len(tasks)-1].Kind != "leaver_savings" || *tasks[len(tasks)-1].Amount != 15000 {
				t.Fatalf("treasurer's tasks %+v %v", tasks, err)
			}
			if _, err = x.owner.Exec(x.ctx, `INSERT INTO finance.savings_card(id,unit_id,account_id,code,issue_key,issued_at) VALUES($1,$2,$3,$4,'card',now())`, value.NewID(), mustUnit(x.ctx), x.account, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"); err != nil {
				t.Fatal(err)
			}
			paid, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
			if err != nil || !paid.ClosedAccount {
				t.Fatalf("pay %+v %v", paid, err)
			}
			var card string
			if err = x.owner.QueryRow(x.ctx, `SELECT status FROM finance.savings_card`).Scan(&card); err != nil {
				t.Fatal(err)
			}
			if savings, _, _, status := x.balances(t); savings != 0 || status != "closed" || card != "blocked" {
				t.Fatalf("savings %d %s card %s", savings, status, card)
			}
			// The school made a mistake: the pupil never left, so the account opens again.
			x.emit(t, people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Event: "reinstated", StatusEntryID: value.NewID(), ReversesEntryID: &entry})
			if _, _, _, status := x.balances(t); status != "active" {
				t.Fatalf("account of a returned pupil is %s", status)
			}
			x.deposit(t, "after", 1000)
		})
	}
}

func TestPayoutPupilComesBackUnpaid(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	entry := x.leave(t, domain.LeftWithdrawn)
	other := value.NewID()
	back := func(reverses *value.ID) {
		x.emit(t, people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Event: "reinstated", StatusEntryID: value.NewID(), ReversesEntryID: reverses})
	}
	back(&other)
	if len(x.due(t)) != 1 {
		t.Fatal("reversing another entry took the pupil off the list")
	}
	back(&entry)
	if len(x.due(t)) != 0 {
		t.Fatal("a returned pupil is still listed")
	}
	x.untouched(t, "returning")
}

func TestPayoutLeaverWithoutSavings(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.open(t, "day")
	if _, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219"); err != nil {
		t.Fatal(err)
	}
	waiting := x.deposit(t, "late", 2000)
	x.emit(t, people.StudentTransferred, people.StudentTransferredV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Direction: "in", EffectiveOn: x.today(), StatusEntryID: value.NewID()})
	x.emit(t, people.StudentTransferred, people.StudentTransferredV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Direction: "out", EffectiveOn: x.today(), StatusEntryID: value.NewID()})
	if _, _, _, status := x.balances(t); status != "active" {
		t.Fatalf("account closed over deposit %s", waiting)
	}

	y := payoutSetup(t)
	y.open(t, "day")
	if _, _, err := y.store.PayPayout(y.ctx, y.counter, y.command("pay"), "734219"); err != nil {
		t.Fatal(err)
	}
	y.leave(t, domain.LeftGraduated)
	if _, _, _, status := y.balances(t); status != "closed" {
		t.Fatalf("empty account of a graduate is %s", status)
	}
}

// AC-008.
func TestPayoutScope(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.open(t, "day")
	own := application.PayoutFilter{Scope: access.Filter{ClassGroups: []value.ID{x.class}}, Limit: 10}
	other := application.PayoutFilter{Scope: access.Filter{ClassGroups: []value.ID{value.NewID()}}, Limit: 10}
	for _, tt := range []struct {
		name string
		ctx  context.Context
		q    application.PayoutFilter
		want int
	}{
		{"own class", x.ctx, own, 1},
		{"another class", x.ctx, other, 0},
		{"another unit", tenancy.With(x.ctx, tenancy.Scope{Unit: value.NewID(), Write: true}), application.EveryPayout(), 0},
		{"read only", tenancy.With(x.ctx, tenancy.Scope{Unit: mustUnit(x.ctx)}), application.EveryPayout(), 1},
	} {
		batches, err := x.store.PayoutBatches(tt.ctx, tt.q)
		if err != nil || len(batches) != tt.want {
			t.Errorf("%s: %d payouts %v", tt.name, len(batches), err)
		}
		if tt.want == 1 && err == nil && len(batches) == 1 && batches[0].Classes[0].Remaining != 1 {
			t.Errorf("%s: %+v", tt.name, batches[0].Classes)
		}
		due, err := x.store.DuePayouts(tt.ctx, tt.q)
		if err != nil || len(due) != tt.want {
			t.Errorf("%s: %d due %v", tt.name, len(due), err)
		}
	}
}

// AC-010 and AC-001 of the reports: the close expects the money the safe paid out, and the balance report names it.
func TestPayoutInDayCloseAndReport(t *testing.T) {
	t.Parallel()
	x := payoutSetup(t)
	x.open(t, "day")
	if _, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219"); err != nil {
		t.Fatal(err)
	}
	x.store.Numbers = &seqNumbers{n: 10}
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close-day", Date: x.today(), Counts: closeCounts(0)})
	if d.Expected != 0 || len(d.Lines) != 2 || d.Difference() != 0 {
		t.Fatalf("close %+v", d)
	}
	var out bool
	for _, line := range d.Lines {
		out = out || line == domain.CloseLine{Kind: "payout_out", Amount: 15000, Count: 1}
	}
	if !out {
		t.Fatalf("lines %+v", d.Lines)
	}
	rows, err := x.store.Repo.ReportAccounts(x.ctx, application.ReportPeriod{From: x.today(), To: x.today()}, x.account, nil)
	if err != nil || len(rows) != 1 || rows[0].Totals.Payouts != 15000 || rows[0].Totals.Closing != 0 {
		t.Fatalf("report %+v %v", rows, err)
	}
}
