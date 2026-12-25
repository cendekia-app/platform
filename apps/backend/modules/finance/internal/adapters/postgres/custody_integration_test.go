//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestCustodyActivation(t *testing.T) {
	t.Parallel()
	ctx, r, _, owner, _ := setup(t, 0)
	scope, _ := tenancy.From(ctx)
	e, err := event.New(entitlement.ModuleActivated, scope.Unit, value.SystemClock{}.Now(), entitlement.ModuleActivatedV1{UnitID: scope.Unit, Module: "finance"})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = r.ActivateCustody(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err = owner.QueryRow(ctx, `SELECT (SELECT count(*)=1 FROM finance.ledger_account WHERE holder_kind='safe')
 AND (SELECT count(*)=1 FROM finance.ledger_account WHERE kind='suspense')
 AND (SELECT count(*)=1 FROM finance.ledger_period)`).Scan(&ok); err != nil || !ok {
		t.Fatalf("activation: %v", err)
	}
}

func (x cashFixture) custodyAccount(t *testing.T, a domain.CashActor, kind string) domain.CustodyAccount {
	t.Helper()
	rows, err := x.store.Accounts(x.ctx, a, application.CustodyFilter{Kind: kind, Limit: 5})
	if err != nil || len(rows) != 1 {
		t.Fatalf("accounts %s: %d %v", kind, len(rows), err)
	}
	return rows[0]
}

func TestCustodyVisibility(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	principal := domain.CashActor{Staff: value.NewID(), Principal: true}
	if r := x.custodyAccount(t, principal, "staff"); r.Balance == nil || *r.Balance != 15000 {
		t.Fatalf("principal balance without open handover: %+v", r)
	}
	x.submit(t)
	x.deposit(t, "more", 30000)
	if r := x.custodyAccount(t, x.holder, "staff"); r.ID != x.cash || r.Balance == nil || *r.Balance != 45000 {
		t.Fatalf("holder balance: %+v", r)
	}
	for _, a := range []domain.CashActor{principal, x.counter} {
		if r := x.custodyAccount(t, a, "staff"); r.Balance != nil {
			t.Fatalf("disclosed staff balance during open handover to %+v: %d", a, *r.Balance)
		}
	}
	other := domain.CashActor{Staff: value.NewID(), Collector: true}
	rows, err := x.store.Accounts(x.ctx, other, application.CustodyFilter{ID: x.cash, Limit: 1})
	if err != nil || len(rows) != 0 {
		t.Fatalf("foreign staff %v %v", rows, err)
	}
	if _, _, err = x.store.CreateBank(x.ctx, x.counter, domain.BankCommand{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
}

func TestCustodyBalanceWithheldDuringBlindRecount(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 10))
	principal := domain.CashActor{Staff: value.NewID(), Principal: true}
	secondTreasurer := domain.CashActor{Staff: value.NewID(), Treasurer: true}
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "short-1", Version: h.Version, Amount: 10000})
	if err != nil || h.State != "disputed" {
		t.Fatalf("dispute: %+v %v", h, err)
	}
	for name, a := range map[string]domain.CashActor{
		"principal_before_recount":        principal,
		"first_counter_before_recount":    x.counter,
		"second_treasurer_before_recount": secondTreasurer,
	} {
		if r := x.custodyAccount(t, a, "staff"); r.Balance != nil {
			t.Fatalf("%s saw staff custody balance %d during disputed handover", name, *r.Balance)
		}
	}
	if r := x.custodyAccount(t, x.holder, "staff"); r.Balance == nil || *r.Balance != 15000 {
		t.Fatalf("holder lost own custody balance: %+v", r)
	}
	// Dual-role principal+treasurer who recounts can see balance as principal; treasurers still cannot per BR-002.
	h, _, err = x.store.ChangeHandover(x.ctx, principal, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "recount-p", Version: h.Version, Amount: 12000})
	if err != nil || h.State != "disputed" {
		t.Fatalf("principal recount: %+v %v", h, err)
	}
	if r := x.custodyAccount(t, principal, "staff"); r.Balance == nil || *r.Balance != 15000 {
		t.Fatalf("principal after recount: %+v", r)
	}
	if r := x.custodyAccount(t, x.counter, "staff"); r.Balance != nil {
		t.Fatalf("treasurer who has not recounted saw staff balance: %d", *r.Balance)
	}
	// Another principal who has not recounted still has the balance withheld until the recount window closes.
	otherPrincipal := domain.CashActor{Staff: value.NewID(), Principal: true}
	if r := x.custodyAccount(t, otherPrincipal, "staff"); r.Balance != nil {
		t.Fatalf("other principal before recount saw balance: %d", *r.Balance)
	}
	clock.set(at("2027-01-14", 10))
	if r := x.custodyAccount(t, otherPrincipal, "staff"); r.Balance == nil || *r.Balance != 15000 {
		t.Fatalf("principal after recount window closed: %+v", r)
	}
}

type custodyAudit struct {
	audit.Service
	seen []string
	fail bool
}

func (a *custodyAudit) Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error {
	if tx == nil || e.TargetID == (value.ID{}) || len(e.Changes) == 0 {
		return domain.ErrCashInvalid
	}
	a.seen = append(a.seen, e.Action)
	if a.fail {
		return domain.ErrUnavailable
	}
	return nil
}

func (x cashFixture) bank(t *testing.T) domain.CustodyAccount {
	t.Helper()
	a := domain.CashActor{Staff: value.NewID(), Principal: true}
	c := domain.BankCommand{Key: "bank", Label: "Rekening tabungan siswa", Bank: "Bank Contoh", Last4: "4821"}
	var out domain.CustodyAccount
	for _, want := range []bool{false, true} {
		r, replay, err := x.store.CreateBank(x.ctx, a, c)
		if err != nil || replay != want || r.Status != "active" || r.Kind != "bank" || r.Balance == nil || *r.Balance != 0 || r.Last4 == nil || *r.Last4 != "4821" {
			t.Fatalf("bank: %+v %v", r, err)
		}
		out = r
	}
	return out
}

func TestCustodyTransfersAndAudit(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 14))
	log := &custodyAudit{}
	x.store.Audit = log
	x.closeHandover(t, "bank")
	safe := x.custodyAccount(t, x.counter, "safe")
	bank := x.bank(t)
	if len(log.seen) != 3 || log.seen[2] != "finance.bank_account.create" {
		t.Fatal(log.seen)
	}
	c := domain.TransferCommand{Key: "out", From: safe.ID, To: bank.ID, Reference: "SLIP-0091", Amount: 12000}
	log.fail = true
	if _, _, err := x.store.Transfer(x.ctx, x.counter, c); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	if *x.custodyAccount(t, x.counter, "safe").Balance != 15000 {
		t.Fatal("audit rollback")
	}
	log.fail = false
	for _, want := range []bool{false, true} {
		r, replay, err := x.store.Transfer(x.ctx, x.counter, c)
		if err != nil || replay != want || r.Kind != "safe_to_bank" || r.On != value.Today(clock) {
			t.Fatalf("transfer: %+v %v", r, err)
		}
	}
	if len(log.seen) != 5 || log.seen[4] != "finance.cash_transfer.create" {
		t.Fatal(log.seen)
	}
	if *x.custodyAccount(t, x.counter, "safe").Balance != 3000 || *x.custodyAccount(t, x.counter, "bank").Balance != 12000 {
		t.Fatal("wrong balances")
	}
	c.Key = "over"
	if _, _, err := x.store.Transfer(x.ctx, x.counter, c); !errors.Is(err, domain.ErrCashShort) {
		t.Fatal(err)
	}
	c.From = x.cash
	if _, _, err := x.store.Transfer(x.ctx, x.counter, c); !errors.Is(err, domain.ErrTransferPair) {
		t.Fatal(err)
	}
	c.From, c.To, c.Amount, c.Key = bank.ID, safe.ID, 12001, "bank-overdraft"
	if _, _, err := x.store.Transfer(x.ctx, x.counter, c); !errors.Is(err, domain.ErrCashShort) {
		t.Fatalf("bank overdraft: %v", err)
	}
	if *x.custodyAccount(t, x.counter, "bank").Balance != 12000 || *x.custodyAccount(t, x.counter, "safe").Balance != 3000 {
		t.Fatal("bank overdraft changed balances")
	}
	c.From, c.To, c.Amount, c.Key = bank.ID, safe.ID, 2000, "back"
	if _, _, err := x.store.Transfer(x.ctx, x.counter, c); err != nil {
		t.Fatal(err)
	}
	rows, err := x.store.Transfers(x.ctx, x.counter, application.CashFilter{Limit: 3})
	if err != nil || len(rows) != 2 || rows[0].Kind != "bank_to_safe" {
		t.Fatalf("transfer history: %v %v", rows, err)
	}
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: value.Today(clock), Counts: closeCounts(5000), Counted: 5000})
	if d.Expected != 5000 || len(d.Lines) != 3 {
		t.Fatalf("close: %+v", d)
	}
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(5000), Counted: 5000})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
}

func TestCustodyIsolation(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	x.closeHandover(t, "isolation")
	bank := x.bank(t)
	safe := x.custodyAccount(t, x.counter, "safe")
	cmd := domain.TransferCommand{Key: "transfer", From: safe.ID, To: bank.ID, Amount: 1000, Reference: "SLIP"}
	if _, _, err := x.store.Transfer(x.ctx, x.counter, cmd); err != nil {
		t.Fatal(err)
	}
	// Clear the other unit too, so the refusal below comes from tenant isolation, not the regional gate.
	other := value.NewID()
	clearFixture(t, x.owner, other, x.store.Repo)
	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: other, Write: true})
	if _, _, err := x.store.Transfer(foreign, x.counter, cmd); !errors.Is(err, domain.ErrCashMissing) {
		t.Fatal(err)
	}
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(x.ctx, `SELECT set_config('app.unit_id',$1,true)`, value.NewID().String()); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"bank_account", "cash_transfer", "handover_count"} {
		var n int
		if err = tx.QueryRow(x.ctx, "SELECT count(*) FROM finance."+table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d %v", table, n, err)
		}
		requireDenied(t, x.ctx, tx, "UPDATE finance."+table+" SET id=id")
		requireDenied(t, x.ctx, tx, "DELETE FROM finance."+table)
	}
	scope, _ := tenancy.From(x.ctx)
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.bank_account(unit_id,id,ledger_account_id,label,bank_name,account_number_last4,created_by) VALUES($1,$2,$2,'A','BC','1234',$2)`, scope.Unit, value.NewID())
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.cash_transfer(unit_id,id,kind,from_account_id,to_account_id,amount,reference,business_date,journal_id,created_by)
 VALUES($1,$2,'safe_to_bank',$3,$4,1,'X',current_date,$2,$2)`, scope.Unit, value.NewID(), safe.ID, bank.ID)
}

type custodyAccess struct {
	cashAccess
	off bool
}

func (a custodyAccess) Check(_ context.Context, _ string, write bool) error {
	if a.off {
		return entitlement.ErrModuleNotActive
	}
	if write {
		return entitlement.ErrModuleReadOnly
	}
	return nil
}

func TestCustodyEntitlement(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	x.store.Entitlement = custodyAccess{}
	if _, err := x.store.DayCloses(x.ctx, application.DayCloseFilter{Limit: 1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.store.ChangeDayClose(x.ctx, x.counter, application.DayCloseCommand{Action: "create"}); !errors.Is(err, entitlement.ErrModuleReadOnly) {
		t.Fatal(err)
	}
	x.store.Entitlement = custodyAccess{off: true}
	if _, err := x.store.Accounts(x.ctx, x.counter, application.CustodyFilter{}); !errors.Is(err, entitlement.ErrModuleNotActive) {
		t.Fatal(err)
	}
	if _, err := x.store.Tasks(x.ctx, x.counter, application.TaskFilter{}); !errors.Is(err, entitlement.ErrModuleNotActive) {
		t.Fatal(err)
	}
}

func TestCustodyWriteActions(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 14))
	log := &custodyAudit{}
	x.store.Audit = log
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "cancel", ID: h.ID, Version: h.Version}); err != nil {
		t.Fatal(err)
	}
	h, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "create", Key: "submit-again", Cash: x.cash})
	if err != nil {
		t.Fatal(err)
	}
	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	if rows, err := x.store.Handovers(foreign, x.counter, application.CashFilter{ID: h.ID, Limit: 1}); err != nil || len(rows) != 0 {
		t.Fatalf("foreign handover: %d %v", len(rows), err)
	}
	for _, c := range []domain.HandoverCommand{
		{Action: "count", Amount: 5000},
		{Action: "correct", Amount: 12000, Line: x.line, Note: "Jumlah yang benar"},
		{Action: "resolve", Note: "Kekurangan dicatat"},
	} {
		c.ID, c.Version, c.Key = h.ID, h.Version, c.Action
		actor := x.counter
		if c.Action == "correct" {
			actor = x.holder
		}
		h, _, err = x.store.ChangeHandover(x.ctx, actor, c)
		if err != nil {
			t.Fatalf("%s: %v", c.Action, err)
		}
	}
	if _, _, err = x.store.Settle(x.ctx, x.counter, application.SettlementCommand{ID: *h.DifferenceID, Version: 1, Key: "settle", Amount: 7000}); err != nil {
		t.Fatal(err)
	}
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "day", Date: value.Today(clock), Counts: closeCounts(11000), Counted: 11000})
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", ID: d.ID, Version: d.Version, Key: "again", Counts: closeCounts(12000), Counted: 12000})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", ID: d.ID, Version: d.Version, Key: "lock"})
	want := []string{"finance.handover.create", "finance.handover.cancel", "finance.handover.create", "finance.handover.count", "finance.handover.correct", "finance.handover.resolve", "finance.shortage.settle", "finance.day_close.create", "finance.day_close.recount", "finance.day_close.lock"}
	if !slices.Equal(log.seen, want) {
		t.Fatalf("audit actions: %v", log.seen)
	}
}
