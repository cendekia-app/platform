//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

func TestRequestDecisions(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	capAmount := value.Rupiah(5000)
	c := application.PurposeCommand{Action: "create", Key: "purpose", Name: " Buku ", MaxAmount: &capAmount}
	p, err := x.store.ChangePurpose(x.ctx, x.holder, c)
	if err != nil || p.Name != "Buku" || p.Status != "proposed" {
		t.Fatalf("propose %+v %v", p, err)
	}
	c.Name = "bUKU"
	c.Key = "another"
	if _, err = x.store.ChangePurpose(x.ctx, x.holder, c); !errors.Is(err, application.ErrPurposeTaken) {
		t.Fatal(err)
	}
	approve := application.PurposeCommand{ID: p.ID, Action: "approve", Version: p.Version}
	if _, err = x.store.ChangePurpose(x.ctx, x.holder, approve); !errors.Is(err, application.ErrMaker) {
		t.Fatal(err)
	}
	p, err = x.store.ChangePurpose(x.ctx, x.counter, approve)
	if err != nil || p.Status != "active" {
		t.Fatalf("approve %+v %v", p, err)
	}
	if _, err = x.store.ChangePurpose(x.ctx, x.counter, approve); !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatal(err)
	}
	batch := application.BatchCommand{Key: "batch", PurposeID: p.ID, Amount: 5001, AccountIDs: []value.ID{x.account}}
	if _, err = x.store.CreateBatch(x.ctx, x.counter, batch); !errors.Is(err, application.ErrPurposeLimit) {
		t.Fatal(err)
	}
	batch.Amount = 5000
	b, err := x.store.CreateBatch(x.ctx, x.counter, batch)
	if err != nil || b.Total != 5000 || len(b.Deductions) != 1 {
		t.Fatalf("batch %+v %v", b, err)
	}
	for _, name := range []string{"deduction_purpose", "purpose_event", "debit_batch", "debit_request"} {
		assertCashIsolation(t, x, name)
	}
	cancel := application.Decision{ID: b.Deductions[0].ID, Version: 1, Reason: "Permintaan dibatalkan"}
	results := make(chan error, 2)
	for range 2 {
		go func() { _, e := x.store.CancelDebit(x.ctx, x.counter, cancel); results <- e }()
	}
	one, two := <-results, <-results
	if one != nil {
		one, two = two, one
	}
	if one != nil || !errors.Is(two, domain.ErrStaleVersion) {
		t.Fatalf("cancel race %v %v", one, two)
	}
	batch.Key = "invalid"
	batch.AccountIDs = append(batch.AccountIDs, value.NewID())
	if _, err = x.store.CreateBatch(x.ctx, x.counter, batch); !errors.Is(err, application.ErrNoAccounts) {
		t.Fatal(err)
	}
	x.store.Roster = requestRoster{b.Deductions[0].StudentID, value.NewID()}
	batch.Key = "class"
	batch.AccountIDs = nil
	batch.ClassGroupID = &x.class
	b, err = x.store.CreateBatch(x.ctx, x.counter, batch)
	if err != nil || len(b.Skipped) != 1 || b.Total != 5000 || len(b.Deductions) != 1 {
		t.Fatalf("class %+v %v", b, err)
	}
	d := b.Deductions[0]
	x.store.Repo.Audit = cashAudit{}
	if err = x.store.Repo.ExpireDeductions(x.ctx, d.ExpiresAt); err != nil {
		t.Fatal(err)
	}
	rows, err := x.store.Deductions(x.ctx, application.RequestQuery{ID: d.ID, Limit: 1, Scope: access.Filter{All: true}})
	if err != nil || len(rows) != 1 || rows[0].Status != "expired" {
		t.Fatalf("expire %+v %v", rows, err)
	}
	deactivate := application.PurposeCommand{ID: p.ID, Version: p.Version, Action: "deactivate"}
	pending, err := x.store.ChangePurpose(x.ctx, x.holder, deactivate)
	if err != nil {
		t.Fatal(err)
	}
	approve.Version = pending.Version
	if _, err = x.store.ChangePurpose(x.ctx, x.counter, approve); err != nil {
		t.Fatal(err)
	}
	list, err := x.store.Purposes(x.ctx, application.RequestQuery{Status: []string{"deactivated"}, Limit: 1})
	if err != nil || len(list) != 1 || list[0].Name != "Buku" {
		t.Fatalf("historical purpose %+v %v", list, err)
	}
	batch.Key = "inactive"
	if _, err = x.store.CreateBatch(x.ctx, x.counter, batch); !errors.Is(err, application.ErrInactivePurpose) {
		t.Fatal(err)
	}
}

func TestRequestCorrection(t *testing.T) {
	t.Parallel()
	for _, credited := range []bool{false, true} {
		x := cashSetup(t)
		x.store.Numbers = &seqNumbers{}
		x.store.Settings = &depositCap{limit: 100_000_000}
		amount := value.Rupiah(9000)
		create := application.CorrectionCommand{Key: "new", Action: "create", Line: x.line, Amount: &amount, Decision: application.Decision{Reason: "Salah jumlah setoran"}, Scope: access.Filter{All: true}}
		r, err := x.store.ChangeCorrection(x.ctx, x.holder, create)
		if err != nil {
			t.Fatal(err)
		}
		assertCashIsolation(t, x, "deposit_correction")
		if rows := outboxPayloads[domain.DepositCorrectionRequestedV1](t, x, domain.DepositCorrectionRequested); len(rows) != 1 || rows[0].RequestedBy != x.holder.Staff || rows[0].CorrectionID != r.ID {
			t.Fatal("missing correction request event")
		}
		approve := application.CorrectionCommand{Key: "approve", Action: "approve", Decision: application.Decision{ID: r.ID, Version: 1}, Scope: access.Filter{All: true}}
		if _, err = x.store.ChangeCorrection(x.ctx, x.holder, approve); !errors.Is(err, application.ErrMaker) {
			t.Fatal(err)
		}
		if credited {
			h := x.submit(t)
			if _, err = x.store.ChangeCorrection(x.ctx, x.counter, approve); !errors.Is(err, application.ErrLineBusy) {
				t.Fatal(err)
			}
			closing := make(chan error, 1)
			go func() {
				_, _, closeErr := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "close", Version: 1, Amount: 15000})
				closing <- closeErr
			}()
			if _, raceErr := x.store.ChangeCorrection(x.ctx, x.counter, approve); raceErr != nil && !errors.Is(raceErr, application.ErrLineBusy) {
				t.Fatal(raceErr)
			}
			if err = <-closing; err != nil {
				t.Fatal(err)
			}

		}
		r, err = x.store.ChangeCorrection(x.ctx, x.counter, approve)
		if err != nil || r.Status != "approved" || r.ReceiptID == nil {
			t.Fatalf("%+v %v", r, err)
		}
		slips, err := x.store.Repo.Receipts(x.ctx, application.ReceiptFilter{All: true, ID: r.ReceiptID})
		if err != nil || len(slips) != 1 || slips[0].Amount != -6000 || slips[0].Corrects == "" {
			t.Fatalf("receipt: %+v %v", slips, err)
		}
		again, err := x.store.ChangeCorrection(x.ctx, x.counter, approve)
		if err != nil || again.ID != r.ID {
			t.Fatal(err)
		}
		if rows := outboxPayloads[domain.DepositCorrectionDecidedV1](t, x, domain.DepositCorrectionDecided); len(rows) != 1 || rows[0].RequestedBy != x.holder.Staff || rows[0].DecidedBy != x.counter.Staff {
			t.Fatal("missing correction decision event")
		}
		create.Key = "repeat"
		if _, err = x.store.ChangeCorrection(x.ctx, x.holder, create); !errors.Is(err, application.ErrReversed) {
			t.Fatal(err)
		}
		if !credited && (r.ReplacementLineID == nil || r.ReversalJournalID == nil || x.pendingOf(t) != amount) {
			t.Fatal(r)
		}
		if credited {
			var safe, savings value.Rupiah
			err = x.owner.QueryRow(x.ctx, `SELECT (SELECT balance FROM finance.ledger_account WHERE holder_kind='safe'),(SELECT balance FROM finance.ledger_account WHERE kind='student_savings')`).Scan(&safe, &savings)
			if err != nil || safe != amount || savings != amount {
				t.Fatalf("%v %v %v", safe, savings, err)
			}
		}
		// The history keeps the line. After a count it says what the line is worth now; before one, the replacement does.
		page, err := x.store.Repo.DepositPage(x.ctx, application.DepositFilter{Scope: access.Filter{All: true}, Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range page {
			for _, l := range d.Lines {
				if l.ID != x.line {
					if l.Corrected != nil {
						t.Fatalf("an uncorrected line has a corrected amount: %+v", l)
					}
					continue
				}
				found = true
				if l.Amount != 15000 || credited != (l.Corrected != nil && *l.Corrected == amount) || credited != (l.Status == "corrected") {
					t.Fatalf("history line: %+v", l)
				}
			}
		}
		if !found {
			t.Fatal("the corrected line left the history")
		}
	}
}

// outboxPayloads decodes every event called name, oldest first.
func outboxPayloads[T any](t *testing.T, x cashFixture, name string) []T {
	t.Helper()
	rows, err := x.owner.Query(x.ctx, `SELECT payload FROM finance.outbox WHERE name=$1 ORDER BY id`, name)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[T])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

type auditLog struct {
	audit.Service
	entries []audit.Entry
	actors  []tenancy.Actor
}

func (l *auditLog) Record(ctx context.Context, _ pgx.Tx, e audit.Entry) error {
	who, _ := tenancy.ActorFrom(ctx)
	l.entries, l.actors = append(l.entries, e), append(l.actors, who)
	return nil
}

// TestRequestEvents covers the outbox rows of AC-007 and AC-018 and the expiry job on the worker's own login.
func TestRequestEvents(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	scope, _ := tenancy.From(x.ctx)
	p, err := x.store.ChangePurpose(x.ctx, x.holder, application.PurposeCommand{Action: "create", Key: "purpose", Name: "Buku"})
	if err != nil {
		t.Fatal(err)
	}
	p, err = x.store.ChangePurpose(x.ctx, x.counter, application.PurposeCommand{ID: p.ID, Action: "approve", Version: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	proposed := outboxPayloads[domain.PurposeProposedV1](t, x, domain.PurposeProposed)
	if want := (domain.PurposeProposedV1{SchemaVersion: 1, UnitID: scope.Unit, PurposeID: p.ID, RequestedBy: x.holder.Staff, PendingAction: "activate"}); len(proposed) != 1 || proposed[0] != want {
		t.Fatalf("purpose_proposed: %+v", proposed)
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
	requested := outboxPayloads[domain.DeductionRequestedV1](t, x, domain.DeductionRequested)
	want := domain.DeductionRequestedV1{SchemaVersion: 1, UnitID: scope.Unit, RequestedBy: x.counter.Staff, BatchID: b.ID, PurposeID: p.ID, Amount: 5000, Count: 1, DeductionIDs: []value.ID{d.ID}, StudentIDs: []value.ID{d.StudentID}}
	if len(requested) != 1 || !reflect.DeepEqual(requested[0], want) {
		t.Fatalf("deduction_requested: %+v", requested)
	}

	if _, err = x.owner.Exec(x.ctx, `UPDATE finance.debit_request SET requested_at=now()-interval '15 days',expires_at=now()-interval '1 day'`); err != nil {
		t.Fatal(err)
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
	for range 2 { // the second sweep finds nothing left to do
		if err = worker.SweepDeductions(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	expired := outboxPayloads[domain.DebitDecidedV1](t, x, domain.DeductionExpired)
	gone := domain.DebitDecidedV1{SchemaVersion: 1, UnitID: scope.Unit, RequestedBy: x.counter.Staff, RequestID: d.ID, Kind: "deduction", AccountID: x.account, StudentID: d.StudentID, PurposeID: &p.ID, Amount: 5000, Status: "expired"}
	if len(expired) != 1 || !reflect.DeepEqual(expired[0], gone) {
		t.Fatalf("deduction_expired: %+v", expired)
	}
	if len(log.entries) != 1 || log.entries[0].Action != "finance.deduction.expire" || log.entries[0].TargetID != d.ID || log.actors[0] != (tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject}) {
		t.Fatalf("audit: %+v by %+v", log.entries, log.actors)
	}
}

type requestRoster []value.ID

func (r requestRoster) StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return r, nil
}
func (requestRoster) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return value.ID{}, nil
}

func TestRequestCorrectionDismissed(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	before := x.pendingOf(t)
	for _, action := range []string{"reject", "cancel"} {
		create := application.CorrectionCommand{Action: "create", Key: "new-" + action, Line: x.line, Decision: application.Decision{Reason: "Salah nominal setoran"}, Scope: access.Filter{All: true}}
		r, err := x.store.ChangeCorrection(x.ctx, x.holder, create)
		if err != nil {
			t.Fatal(err)
		}
		create.Key = "duplicate-" + action
		if _, err = x.store.ChangeCorrection(x.ctx, x.holder, create); !errors.Is(err, application.ErrCorrectionExists) {
			t.Fatal(err)
		}
		actor := x.counter
		if action == "cancel" {
			actor = x.holder
		}
		c := application.CorrectionCommand{Action: action, Decision: application.Decision{ID: r.ID, Version: r.Version, Reason: "Sudah sesuai bukti"}, Scope: create.Scope}
		r, err = x.store.ChangeCorrection(x.ctx, actor, c)
		if err != nil || x.pendingOf(t) != before {
			t.Fatalf("%+v %v", r, err)
		}
		c.Action = "approve"
		c.Version = r.Version
		c.Key = "again-" + action
		if _, err = x.store.ChangeCorrection(x.ctx, x.counter, c); !errors.Is(err, application.ErrRequestClosed) {
			t.Fatal(err)
		}
	}
}

type depositCap struct {
	setting.Service
	limit value.Rupiah
}

func (s *depositCap) Policy(_ context.Context, key string, _ value.Date, out any) error {
	if key == "finance.deposit_line_max_amount" {
		*out.(*setting.AmountLimit) = setting.AmountLimit{Amount: s.limit}
	}
	return nil
}

func TestRequestCorrectionDepositLimit(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	x.store.Numbers = &seqNumbers{}
	limit := &depositCap{limit: 20_000}
	x.store.Settings = limit
	command := func(key string, amount value.Rupiah) application.CorrectionCommand {
		return application.CorrectionCommand{Key: key, Action: "create", Line: x.line, Amount: &amount, Decision: application.Decision{Reason: "Salah jumlah setoran"}, Scope: access.Filter{All: true}}
	}
	if _, err := x.store.ChangeCorrection(x.ctx, x.holder, command("over", 20_001)); !errors.Is(err, application.ErrDepositLimit) {
		t.Fatalf("request over the limit: %v", err)
	}
	r, err := x.store.ChangeCorrection(x.ctx, x.holder, command("at", 20_000))
	if err != nil {
		t.Fatalf("request at the limit: %v", err)
	}
	approve := application.CorrectionCommand{Key: "approve", Action: "approve", Decision: application.Decision{ID: r.ID, Version: 1}, Scope: access.Filter{All: true}}
	limit.limit = 19_999
	if _, err := x.store.ChangeCorrection(x.ctx, x.counter, approve); !errors.Is(err, application.ErrDepositLimit) {
		t.Fatalf("approval after the limit was lowered: %v", err)
	}
	limit.limit = 20_000
	if r, err = x.store.ChangeCorrection(x.ctx, x.counter, approve); err != nil || r.Status != "approved" {
		t.Fatalf("approval at the limit: %v %v", r.Status, err)
	}
}

func TestPendingReplacementLimit(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	x.store.Numbers = &seqNumbers{}
	cap := &depositCap{limit: 8000}
	x.store.Settings = cap
	amount := value.Rupiah(9000)
	c := application.CorrectionCommand{Action: "create", Key: "replacement", Line: x.line, Amount: &amount, Decision: application.Decision{Reason: "Salah jumlah setoran"}, Scope: access.Filter{All: true}}
	if _, err := x.store.ChangeCorrection(x.ctx, x.holder, c); !errors.Is(err, application.ErrDepositLimit) {
		t.Fatalf("replacement above cap: %v", err)
	}
	cap.limit = 10000
	r, err := x.store.ChangeCorrection(x.ctx, x.holder, c)
	if err != nil {
		t.Fatal(err)
	}
	cap.limit = 8000
	approve := application.CorrectionCommand{Action: "approve", Key: "approve", Decision: application.Decision{ID: r.ID, Version: 1}, Scope: c.Scope}
	if _, err = x.store.ChangeCorrection(x.ctx, x.counter, approve); !errors.Is(err, application.ErrDepositLimit) {
		t.Errorf("replacement approved after cap fell: %v", err)
	}
}
