//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type cashAudit struct {
	audit.Service
	err error
}

func (f cashAudit) Record(context.Context, pgx.Tx, audit.Entry) error { return f.err }

type cashAccess struct{ entitlement.Service }

func (cashAccess) Check(context.Context, string, bool) error { return nil }

type cashFlags struct{ on bool }

func (f cashFlags) Enabled(context.Context, string, value.ID, bool) (bool, error) { return f.on, nil }

type cashFixture struct {
	ctx             context.Context
	owner           *pgxpool.Pool
	store           postgres.CashStore
	holder, counter domain.CashActor
	cash, line      value.ID
	pending         postgres.PendingStore
	account         value.ID
	class           value.ID
}

// deposit records one more pending deposit for the holder and returns its line.
func (x *cashFixture) deposit(t *testing.T, key string, amount value.Rupiah) value.ID {
	t.Helper()
	d := domain.Submission{CollectiveDeposit: deposit(key, []value.ID{x.account}), Class: x.class}
	d.Lines[0].Amount = amount
	if _, err := x.pending.Submit(x.ctx, d); err != nil {
		t.Fatal(err)
	}
	var line value.ID
	if err := x.owner.QueryRow(x.ctx, `SELECT id FROM finance.deposit_line ORDER BY id DESC LIMIT 1`).Scan(&line); err != nil {
		t.Fatal(err)
	}
	return line
}

func cashSetup(t *testing.T) cashFixture { return cashSetupClock(t, value.SystemClock{}) }

func cashSetupClock(t *testing.T, clock value.Clock) cashFixture {
	t.Helper()
	ctx, r, _, owner, _ := setupClock(t, 0, clock)
	a, err := r.Open(ctx, value.NewID(), value.Today(clock), "linked")
	if err != nil {
		t.Fatal(err)
	}
	f := &directory{staff: value.NewID(), class: value.NewID(), failAt: -1}
	pending := postgres.PendingStore{ReceiptNames: receiptNames, Repo: r, Directory: f, Numbers: f}
	d := domain.Submission{CollectiveDeposit: deposit("pending", []value.ID{a.ID}), Class: f.class}
	d.Lines[0].Amount = 15000
	if _, err = pending.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
	x := cashFixture{ctx: ctx, owner: owner, store: postgres.CashStore{Repo: r, Roster: classRoster{a.StudentID: f.class}, Clearance: r.RequireClearance, Audit: cashAudit{}, Entitlement: cashAccess{}, Flags: cashFlags{on: true}}, pending: pending, account: a.ID, class: f.class, holder: domain.CashActor{Staff: f.staff}, counter: domain.CashActor{Staff: value.NewID(), Treasurer: true}}
	if err = owner.QueryRow(ctx, `SELECT id,(SELECT id FROM finance.deposit_line) FROM finance.ledger_account WHERE kind='custody_cash' AND holder_kind='staff'`).Scan(&x.cash, &x.line); err != nil {
		t.Fatal(err)
	}
	return x
}
func (x cashFixture) submit(t *testing.T) domain.Handover {
	t.Helper()
	h := x.submit0(t)
	if h.Expected != 15000 {
		t.Fatalf("expected %d", h.Expected)
	}
	return h
}

func (x cashFixture) submit0(t *testing.T) domain.Handover {
	t.Helper()
	h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "first", Cash: x.cash})
	if err != nil || h.State != "open" {
		t.Fatalf("submit %+v %v", h, err)
	}
	return h
}
func TestHandoverCorrection(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "again", Cash: x.cash}); !errors.Is(err, domain.ErrAlreadyOpen) {
		t.Fatal(err)
	}
	count := domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: 1}
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, count)
	if err != nil || h.State != "disputed" {
		t.Fatalf("count %+v %v", h, err)
	}
	for _, actor := range []domain.CashActor{x.holder, x.counter} {
		rows, readErr := x.store.Handovers(x.ctx, actor, application.CashFilter{ID: h.ID, Limit: 1})
		if readErr != nil || len(rows) != 1 {
			t.Fatalf("read dispute: %v", readErr)
		}
		if names := rows[0].ClassNames; len(names) != 1 || names[0] != "7A" {
			t.Fatalf("wrong class labels %v", names)
		}
		lines := rows[0].CorrectionLines
		if actor.Staff == h.Holder {
			if len(lines) != 1 || lines[0].ID != x.line || lines[0].Receipt == "" || lines[0].Amount != 15000 {
				t.Fatalf("wrong correction lines: %+v", lines)
			}
		} else if len(lines) != 0 {
			t.Fatal("counter received deposit lines")
		}
	}
	fix := domain.HandoverCommand{Action: "correct", Key: "fix", ID: h.ID, Line: x.line, Amount: 5000, Note: "Jumlah keliru", Version: 2}
	failed := x.store
	failed.Audit = cashAudit{err: domain.ErrUnavailable}
	if _, _, err = failed.ChangeHandover(x.ctx, x.holder, fix); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	for _, want := range []bool{false, true} {
		h, replay, err := x.store.ChangeHandover(x.ctx, x.holder, fix)
		if err != nil || h.State != "closed" || h.Expected != 5000 || replay != want {
			t.Fatalf("correct %+v replay=%v %v", h, replay, err)
		}
	}
	fix.Amount++
	if _, _, err = x.store.ChangeHandover(x.ctx, x.holder, fix); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Fatal(err)
	}
	var correct bool
	err = x.owner.QueryRow(x.ctx, `SELECT (SELECT balance FROM finance.ledger_account WHERE kind='deposit_clearing')=0
 AND (SELECT balance FROM finance.ledger_account WHERE holder_kind='staff')=0
 AND (SELECT balance FROM finance.ledger_account WHERE holder_kind='safe')=5000
 AND (SELECT balance FROM finance.ledger_account WHERE kind='student_savings')=5000
 AND (SELECT amount=5000 AND status='credited' FROM finance.effective_deposit_line)
 AND (SELECT amount FROM finance.deposit_line)=15000
 AND (SELECT count(*) FROM finance.outbox WHERE payload->>'old_amount'='15000' AND payload->>'new_amount'='5000')=1`).Scan(&correct)
	if err != nil || !correct {
		t.Fatalf("balances and event: %v %v", correct, err)
	}
	history, err := x.store.Repo.DepositPage(x.ctx, application.DepositFilter{Scope: access.Filter{All: true}, Limit: 2})
	if err != nil || len(history) != 1 || len(history[0].Lines) != 1 || history[0].Lines[0].Status != "credited" || history[0].Lines[0].Amount != 5000 {
		t.Fatalf("history must show the corrected and credited amount: %v", err)
	}
	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	rows, err := x.store.Handovers(foreign, x.counter, application.CashFilter{Limit: 2})
	if err != nil || len(rows) != 0 {
		t.Fatalf("foreign rows %v %v", rows, err)
	}
	for _, table := range []string{"handover", "handover_line", "handover_credit", "handover_correction", "handover_count"} {
		t.Run(table, func(t *testing.T) { assertCashIsolation(t, x, table) })
	}
}

// Each generated isolation case runs against a populated table in the same database.
func assertCashIsolation(t *testing.T, x cashFixture, table string) {
	t.Helper()
	ctx := x.ctx
	name := pgx.Identifier{"finance", table}.Sanitize()
	var forced bool
	if err := x.owner.QueryRow(ctx, `SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid=$1::regclass`, name).Scan(&forced); err != nil || !forced {
		t.Fatalf("force RLS %v %v", forced, err)
	}
	tx, err := x.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	scope, _ := tenancy.From(ctx)
	for _, unit := range []value.ID{scope.Unit, value.NewID()} {
		if _, err = tx.Exec(ctx, `SELECT set_config('app.unit_id',$1,true)`, unit.String()); err != nil {
			t.Fatal(err)
		}
		var n int
		if err = tx.QueryRow(ctx, "SELECT count(*) FROM "+name).Scan(&n); err != nil || (n > 0) != (unit == scope.Unit) {
			t.Fatalf("visible rows %d %v", n, err)
		}
	}
	_, err = tx.Exec(ctx, "INSERT INTO "+name+" (unit_id) VALUES ($1)", scope.Unit)
	var e *pgconn.PgError
	if !errors.As(err, &e) || e.Code != "42501" {
		t.Fatalf("expected RLS denial, got %v", err)
	}
}

func TestHandoverRaces(t *testing.T) {
	t.Parallel()
	for _, second := range []string{"count", "cancel"} {
		t.Run(second, func(t *testing.T) {
			x := cashSetup(t)
			h := x.submit(t)
			var wg sync.WaitGroup
			results := make(chan error, 2)
			for i, action := range []string{"count", second} {
				wg.Go(func() {
					actor, key := x.counter, []string{"one", "two"}[i]
					if action == "cancel" {
						actor, key = x.holder, ""
					}
					_, _, err := x.store.ChangeHandover(x.ctx, actor, domain.HandoverCommand{Action: action, ID: h.ID, Version: 1, Key: key, Amount: 15000})
					results <- err
				})
			}
			wg.Wait()
			a, b := <-results, <-results
			if a == nil {
				a, b = b, a
			}
			if !errors.Is(a, domain.ErrStaleVersion) || b != nil {
				t.Fatalf("race %v %v", a, b)
			}
			rows, err := x.store.Handovers(x.ctx, x.counter, application.CashFilter{ID: h.ID, Limit: 1})
			if err != nil || len(rows) != 1 || rows[0].Version != 2 {
				t.Fatalf("rows %v %v", rows, err)
			}
			if rows[0].State == "cancelled" {
				if _, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Cash: x.cash, Key: "retry"}); err != nil {
					t.Fatal(err)
				}
			} else if rows[0].State != "closed" || len(rows[0].Counts) != 1 {
				t.Fatal(rows)
			}
		})
	}
}

func TestHandoverSubmitAndRecount(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	type outcome struct {
		h   domain.Handover
		err error
	}
	results := make(chan outcome, 2)
	for _, key := range []string{"first", "second"} {
		go func() {
			h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: key, Cash: x.cash})
			results <- outcome{h, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil {
		a, b = b, a
	}
	if a.err != nil || !errors.Is(b.err, domain.ErrAlreadyOpen) {
		t.Fatalf("concurrent submissions %v %v", a.err, b.err)
	}
	h := a.h
	for i, amount := range []value.Rupiah{10000, 15000} {
		next, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: []string{"short", "match"}[i], ID: h.ID, Version: h.Version, Amount: amount})
		if err != nil || len(next.Counts) != i+1 || next.State != []string{"disputed", "closed"}[i] {
			t.Fatalf("count %v %v", next, err)
		}
		h = next
	}
	if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "empty", Cash: x.cash}); !errors.Is(err, domain.ErrNothing) {
		t.Fatal(err)
	}
}

func TestHandoverCancelAndRetry(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	c := domain.HandoverCommand{Action: "cancel", ID: h.ID, Version: 1}
	if _, _, err := x.store.ChangeHandover(x.ctx, domain.CashActor{Staff: value.NewID(), Collector: true}, c); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
	cancelled, _, err := x.store.ChangeHandover(x.ctx, x.holder, c)
	if err != nil || cancelled.State != "cancelled" {
		t.Fatal(cancelled, err)
	}
	var unchanged bool
	if err = x.owner.QueryRow(x.ctx, `SELECT (SELECT count(*) FROM finance.ledger_journal)=1 AND (SELECT status='pending' FROM finance.effective_deposit_line)`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal(unchanged, err)
	}
	h, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "retry", Cash: x.cash})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	var amount int
	if err = x.owner.QueryRow(x.ctx, `SELECT balance FROM finance.ledger_account WHERE kind='student_savings'`).Scan(&amount); err != nil || amount != 15000 {
		t.Fatal(amount, err)
	}
}

// AC-017: a line that is not part of the handover is refused and posts nothing.
func TestHandoverCorrectionRefusesForeignLine(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: h.Version})
	if err != nil || h.State != "disputed" {
		t.Fatalf("count %+v %v", h, err)
	}
	var before int
	if err = x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.ledger_journal`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	fix := domain.HandoverCommand{Action: "correct", Key: "foreign", ID: h.ID, Line: value.NewID(), Amount: 5000, Note: "Jumlah keliru", Version: h.Version}
	if _, _, err = x.store.ChangeHandover(x.ctx, x.holder, fix); !errors.Is(err, domain.ErrWrongLine) {
		t.Fatal(err)
	}
	var after int
	if err = x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.ledger_journal`).Scan(&after); err != nil || after != before {
		t.Fatalf("journals %d -> %d %v", before, after, err)
	}
}

func (x cashFixture) conserved(t *testing.T, step string) {
	t.Helper()
	var ok bool
	err := x.owner.QueryRow(x.ctx, `SELECT
 (SELECT coalesce(sum(balance),0) FROM finance.ledger_account WHERE kind='custody_cash' AND holder_kind='staff')
   = (SELECT coalesce(sum(amount),0) FROM finance.effective_deposit_line WHERE status='pending')
 AND (SELECT coalesce(sum(balance),0) FROM finance.ledger_account WHERE kind='deposit_clearing')
   = (SELECT coalesce(sum(amount),0) FROM finance.effective_deposit_line WHERE status='pending')
 AND (SELECT coalesce(sum(balance),0) FROM finance.ledger_account WHERE kind='custody_cash' AND holder_kind='safe')
   = (SELECT coalesce(sum(amount),0) FROM finance.effective_deposit_line WHERE status='credited')
 AND (SELECT coalesce(sum(balance),0) FROM finance.ledger_account WHERE kind='student_savings')
   = (SELECT coalesce(sum(amount),0) FROM finance.effective_deposit_line WHERE status='credited')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("custody, safe, clearing and savings drifted after %s: %v", step, err)
	}
}

func (x cashFixture) pendingOf(t *testing.T) value.Rupiah {
	t.Helper()
	rows, err := x.store.Repo.FindAccounts(x.ctx, application.AccountFilter{ID: x.account})
	if err != nil || len(rows) != 1 {
		t.Fatalf("account %v %v", rows, err)
	}
	return rows[0].Pending
}

// A corrected or credited line is read at its current amount, and the money under an open count is not shown
// (FR-007, BR-002).
func TestHandoverPendingReads(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	if got := x.pendingOf(t); got != 15000 {
		t.Fatalf("pending before handover %d", got)
	}
	h := x.submit(t)
	if got := x.pendingOf(t); got != 0 {
		t.Fatalf("an open handover leaks %d through pending", got)
	}
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: h.Version})
	if err != nil || h.State != "disputed" {
		t.Fatalf("count %+v %v", h, err)
	}
	if got := x.pendingOf(t); got != 15000 {
		t.Fatalf("pending while disputed %d", got)
	}
	fix := domain.HandoverCommand{Action: "correct", Key: "fix", ID: h.ID, Line: x.line, Amount: 9000, Note: "Jumlah keliru", Version: h.Version}
	if h, _, err = x.store.ChangeHandover(x.ctx, x.holder, fix); err != nil || h.State != "disputed" {
		t.Fatalf("correct %+v %v", h, err)
	}
	if got := x.pendingOf(t); got != 9000 {
		t.Fatalf("pending after correction %d, want the corrected amount", got)
	}
	x.conserved(t, "downward correction")
	if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "match", ID: h.ID, Amount: 9000, Version: h.Version}); err != nil || h.State != "closed" {
		t.Fatalf("recount %+v %v", h, err)
	}
	if got := x.pendingOf(t); got != 0 {
		t.Fatalf("pending after closure %d", got)
	}
	x.conserved(t, "closure")
}

// Seeded rounds of deposit, count, correction in both directions and closure keep every rupiah accounted for.
func TestCustodyConservation(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	rng := rand.New(rand.NewPCG(7, 11))
	line := x.line
	for round := range 12 {
		if round > 0 {
			line = x.deposit(t, fmt.Sprintf("round-%d", round), value.Rupiah(1+rng.IntN(40))*500)
		}
		x.conserved(t, "deposit")
		h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: fmt.Sprintf("create-%d", round), Cash: x.cash})
		if err != nil {
			t.Fatal(err)
		}
		if rng.IntN(2) == 0 {
			if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: fmt.Sprintf("short-%d", round), ID: h.ID, Version: h.Version, Amount: h.Expected / 2}); err != nil || h.State != "disputed" {
				t.Fatalf("short count %+v %v", h, err)
			}
			x.conserved(t, "dispute")
			amount := min(h.Expected, value.Rupiah(1+rng.IntN(60))*500)
			if h, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: fmt.Sprintf("fix-%d", round), ID: h.ID, Line: line, Amount: amount, Note: "Jumlah keliru", Version: h.Version}); err != nil && !errors.Is(err, domain.ErrUnchanged) {
				t.Fatalf("correct %+v %v", h, err)
			}
			x.conserved(t, "correction")
			if h.State == "disputed" {
				rows, err := x.store.Handovers(x.ctx, x.counter, application.CashFilter{ID: h.ID, Limit: 1})
				if err != nil || len(rows) != 1 {
					t.Fatal(rows, err)
				}
				h = rows[0]
			}
		}
		if h.State != "closed" {
			if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: fmt.Sprintf("match-%d", round), ID: h.ID, Version: h.Version, Amount: h.Expected}); err != nil || h.State != "closed" {
				t.Fatalf("closing count %+v %v", h, err)
			}
		}
		x.conserved(t, "closure")
	}
}

func TestHandoverUpwardCorrection(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "over", ID: h.ID, Amount: 12000, Version: h.Version})
	if err != nil || h.State != "disputed" {
		t.Fatalf("count %+v %v", h, err)
	}
	h, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: "down", ID: h.ID, Line: x.line, Amount: 10000, Note: "Jumlah keliru", Version: h.Version})
	if err != nil || h.State != "disputed" {
		t.Fatalf("first correction %+v %v", h, err)
	}
	h, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: "up", ID: h.ID, Line: x.line, Amount: 12000, Note: "Jumlah keliru", Version: h.Version})
	if err != nil || h.State != "closed" || h.Expected != 12000 {
		t.Fatalf("upward correction %+v %v", h, err)
	}
	x.conserved(t, "upward correction")
}

// A count and a correction on the same version: one wins, the other must read the handover again.
func TestHandoverCountRacesCorrection(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: h.Version})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	wg.Go(func() {
		_, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "again", ID: h.ID, Amount: 6000, Version: h.Version})
		results <- err
	})
	wg.Go(func() {
		_, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: "fix", ID: h.ID, Line: x.line, Amount: 5000, Note: "Jumlah keliru", Version: h.Version})
		results <- err
	})
	wg.Wait()
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	if !errors.Is(a, domain.ErrStaleVersion) || b != nil {
		t.Fatalf("race %v %v", a, b)
	}
	x.conserved(t, "count racing correction")
}

// Two requests with one key run once; the second reads the first's answer.
func TestHandoverSameKeyRunsOnce(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	type outcome struct {
		h      domain.Handover
		replay bool
		err    error
	}
	results := make(chan outcome, 2)
	for range 2 {
		go func() {
			h, replay, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "same", Cash: x.cash})
			results <- outcome{h, replay, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.h.ID != b.h.ID || a.replay == b.replay {
		t.Fatalf("same key %+v %+v", a, b)
	}
	var n int
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.handover`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("handovers %d %v", n, err)
	}
}

// Without entitlement, audit, clearance or the flag, a write is refused and nothing is posted.
func TestHandoverFailsClosed(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	create := domain.HandoverCommand{Action: "create", Key: "k", Cash: x.cash}
	for name, mutate := range map[string]func(*postgres.CashStore){
		"entitlement": func(s *postgres.CashStore) { s.Entitlement = nil },
		"audit":       func(s *postgres.CashStore) { s.Audit = nil },
		"clearance":   func(s *postgres.CashStore) { s.Clearance = nil },
		"flags":       func(s *postgres.CashStore) { s.Flags = nil },
	} {
		t.Run(name, func(t *testing.T) {
			s := x.store
			mutate(&s)
			if _, _, err := s.ChangeHandover(x.ctx, x.holder, create); !errors.Is(err, domain.ErrUnavailable) {
				t.Fatal(err)
			}
		})
	}
	off := x.store
	off.Flags = cashFlags{}
	if _, _, err := off.ChangeHandover(x.ctx, x.holder, create); !errors.Is(err, domain.ErrCustodyDisabled) {
		t.Fatalf("flag off: %v", err)
	}
	var n int
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.handover`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("handovers %d %v", n, err)
	}
}

// BR-001 at the store: the holder never counts their own handover, even as treasurer.
func TestHandoverHolderCannotCount(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	x.holder.Treasurer = true
	h := x.submit(t)
	c := domain.HandoverCommand{Action: "count", Key: "self", ID: h.ID, Amount: 15000, Version: h.Version}
	if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, c); !errors.Is(err, domain.ErrSelfCount) {
		t.Fatal(err)
	}
	if _, _, err := x.store.ChangeHandover(x.ctx, domain.CashActor{Staff: value.NewID(), Principal: true}, domain.HandoverCommand{Action: "count", Key: "principal", ID: h.ID, Amount: 15000, Version: h.Version}); err != nil {
		t.Fatalf("principal count: %v", err)
	}
}

// A count that cannot move the cash leaves the handover open and writes nothing.
func TestHandoverShortCustodyStaysOpen(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	// Move most of the cash out of the holder's custody by a journal of its own.
	scope, _ := tenancy.From(x.ctx)
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, `SELECT set_config('app.unit_id',$1,true), set_config('search_path','finance',true)`, scope.Unit.String()); err != nil {
		t.Fatal(err)
	}
	book := ledger.NewBook(x.owner, value.SystemClock{})
	safe, err := book.EnsureAccount(x.ctx, tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = book.Post(x.ctx, tx, ledger.Journal{Source: ledger.SourceHandoverCorrection, SourceRef: value.NewID(), RecordedBy: value.NewID(), On: value.Today(value.SystemClock{}),
		Postings: []ledger.Posting{{Account: x.cash, Amount: -14000}, {Account: safe, Amount: 14000}}}); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(x.ctx); err != nil {
		t.Fatal(err)
	}
	_, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "close", ID: h.ID, Amount: 15000, Version: h.Version})
	if !errors.Is(err, domain.ErrCashShort) {
		t.Fatal(err)
	}
	var open bool
	if err = x.owner.QueryRow(x.ctx, `SELECT (SELECT status='open' AND version=1 FROM finance.handover) AND (SELECT count(*)=0 FROM finance.handover_count)`).Scan(&open); err != nil || !open {
		t.Fatalf("handover advanced: %v %v", open, err)
	}
}

// A treasurer cancels any open handover; another collector cannot.
func TestHandoverTreasurerCancels(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	other := domain.CashActor{Staff: value.NewID(), Collector: true}
	if _, _, err := x.store.ChangeHandover(x.ctx, other, domain.HandoverCommand{Action: "cancel", ID: h.ID, Version: h.Version}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
	if h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "cancel", ID: h.ID, Version: h.Version}); err != nil || h.State != "cancelled" {
		t.Fatalf("treasurer cancel %+v %v", h, err)
	}
}

// Each credit event carries the amount of its own chunk of lines, so the events add up to the credit.
func TestHandoverCreditEventsPerChunk(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	for i := range 200 {
		x.deposit(t, fmt.Sprintf("many-%d", i), 100)
	}
	h := x.submit0(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "all", ID: h.ID, Amount: h.Expected, Version: h.Version}); err != nil {
		t.Fatal(err)
	}
	var events int
	var sum, total value.Rupiah
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*),coalesce(sum((payload->>'amount')::bigint),0),(SELECT sum(amount) FROM finance.effective_deposit_line)
 FROM finance.outbox WHERE name='finance.deposit_credited'`).Scan(&events, &sum, &total); err != nil {
		t.Fatal(err)
	}
	if events != 2 || sum != total {
		t.Fatalf("%d credit events add up to %d, want 2 adding up to %d", events, sum, total)
	}
}

func TestHandoverRestrictedCredit(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"frozen", "closed"} {
		t.Run(status, func(t *testing.T) {
			x := cashSetup(t)
			h := x.submit(t)
			if _, err := x.owner.Exec(x.ctx, `UPDATE finance.savings_account SET status=$1,frozen_reason=CASE WHEN $1='frozen' THEN 'Periksa kembali' END,closed_on=CASE WHEN $1='closed' THEN current_date END WHERE id=$2`, status, x.account); err != nil {
				t.Fatal(err)
			}
			result, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "count", Version: h.Version, Amount: h.Expected})
			wantLine := "pending"
			if status == "frozen" {
				if err != nil || result.State != "closed" || result.Expected != h.Expected {
					t.Fatalf("frozen account credit: state %s, expected %d, error %v", result.State, result.Expected, err)
				}
				wantLine = "credited"
			} else if !errors.Is(err, domain.ErrClosed) {
				t.Fatalf("restricted credit: %v", err)
			}
			var matches bool
			if err := x.owner.QueryRow(x.ctx, `SELECT a.status=$2 AND l.status=$3 AND l.amount=$4
 FROM finance.savings_account a JOIN finance.effective_deposit_line l ON l.account_id=a.id WHERE l.id=$1`, x.line, status, wantLine, h.Expected).Scan(&matches); err != nil || !matches {
				t.Fatalf("expected %s account and %s line at full amount: %v", status, wantLine, err)
			}
			x.conserved(t, status+" account credit")

		})
	}
}
func TestHandoverOriginalCap(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "count", Version: h.Version, Amount: 20000})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", ID: h.ID, Key: "fix", Version: h.Version, Line: x.line, Amount: 20000, Note: "Jumlah keliru"})
	if !errors.Is(err, domain.ErrCashInvalid) {
		t.Fatalf("above original: %v", err)
	}
	x.conserved(t, "refused correction")
}

func TestHandoverDisputedOutboxHasNoAmounts(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "dispute", Version: h.Version, Amount: 10000})
	if err != nil || h.State != "disputed" {
		t.Fatalf("dispute: %+v %v", h, err)
	}
	var leaked bool
	err = x.owner.QueryRow(x.ctx, `SELECT payload ? 'expected_amount' OR payload ? 'counted_amount'
 FROM finance.outbox WHERE name='finance.handover_disputed' AND payload->>'handover_id'=$1`, h.ID.String()).Scan(&leaked)
	if err != nil {
		t.Fatalf("read outbox: %v", err)
	}
	if leaked {
		t.Fatal("finance.handover_disputed outbox payload leaked expected_amount or counted_amount")
	}
}

func TestHandoverCreatorCannotResolve(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	creator := domain.CashActor{Staff: value.NewID(), Treasurer: true}
	h, _, err := x.store.ChangeHandover(x.ctx, creator, domain.HandoverCommand{Action: "create", Key: "by-creator", Cash: x.cash})
	if err != nil || h.Creator != creator.Staff {
		t.Fatalf("submit by creator: %+v %v", h, err)
	}
	h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "short", Version: h.Version, Amount: 10000})
	if err != nil || h.State != "disputed" {
		t.Fatalf("count: %+v %v", h, err)
	}
	if _, _, err := x.store.ChangeHandover(x.ctx, creator, domain.HandoverCommand{Action: "resolve", ID: h.ID, Key: "creator-resolve", Version: h.Version, Note: "Selisih sudah diperiksa"}); !errors.Is(err, domain.ErrSelfCount) {
		t.Fatalf("creator resolved own handover: %v, want %v", err, domain.ErrSelfCount)
	}
	if h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "resolve", ID: h.ID, Key: "other-resolve", Version: h.Version, Note: "Selisih sudah diperiksa"}); err != nil || h.State != "closed_short" {
		t.Fatalf("independent treasurer resolve: %+v %v", h, err)
	}
}
