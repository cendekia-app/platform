//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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

type cashFixture struct {
	ctx             context.Context
	owner           *pgxpool.Pool
	store           postgres.CashStore
	holder, counter domain.CashActor
	cash, line      value.ID
}

func cashSetup(t *testing.T) cashFixture {
	t.Helper()
	ctx, r, _, owner, _ := setup(t, 0)
	a, err := r.Open(ctx, value.NewID(), value.Today(value.SystemClock{}), "linked")
	if err != nil {
		t.Fatal(err)
	}
	f := &directory{staff: value.NewID(), class: value.NewID(), failAt: -1}
	pending := postgres.PendingStore{Repo: r, Directory: f, Numbers: f}
	d := domain.Submission{CollectiveDeposit: deposit("pending", []value.ID{a.ID}), Class: f.class}
	d.Lines[0].Amount = 15000
	if _, err = pending.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
	x := cashFixture{ctx: ctx, owner: owner, store: postgres.CashStore{Repo: r, Clearance: func(context.Context, value.ID, value.Date) error { return nil }, Audit: cashAudit{}, Entitlement: cashAccess{}}, holder: domain.CashActor{Staff: f.staff}, counter: domain.CashActor{Staff: value.NewID(), Treasurer: true}}
	if err = owner.QueryRow(ctx, `SELECT id,(SELECT id FROM finance.deposit_line) FROM finance.ledger_account WHERE kind='custody_cash' AND holder_kind='staff'`).Scan(&x.cash, &x.line); err != nil {
		t.Fatal(err)
	}
	return x
}
func (x cashFixture) submit(t *testing.T) domain.Handover {
	t.Helper()
	h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "first", Cash: x.cash})
	if err != nil || h.State != "open" || h.Expected != 15000 {
		t.Fatalf("submit %+v %v", h, err)
	}
	return h
}
func TestHandoverCorrection(t *testing.T) {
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
	x := cashSetup(t)
	h := x.submit(t)
	c := domain.HandoverCommand{Action: "cancel", ID: h.ID, Version: 1}
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, c); !errors.Is(err, domain.ErrForbidden) {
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
