//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestRequestDecisions(t *testing.T) {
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
	for _, credited := range []bool{false, true} {
		x := cashSetup(t)
		x.store.Numbers = &seqNumbers{}
		amount := value.Rupiah(9000)
		create := application.CorrectionCommand{Key: "new", Action: "create", Line: x.line, Amount: &amount, Decision: application.Decision{Reason: "Salah jumlah setoran"}, Scope: access.Filter{All: true}}
		r, err := x.store.ChangeCorrection(x.ctx, x.holder, create)
		if err != nil {
			t.Fatal(err)
		}
		assertCashIsolation(t, x, "deposit_correction")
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
