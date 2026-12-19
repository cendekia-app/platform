//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func TestEnrolmentLifecycle(t *testing.T) {
	ctx, r, _, owner, _ := setup(t, 0)
	scope, _ := tenancy.From(ctx)
	student := value.NewID()
	clock := value.SystemClock{}
	day := value.Today(clock)
	e, err := event.New(roster.EnrolmentChanged, scope.Unit, clock.Now(), roster.EnrolmentChangedV1{StudentID: student, UnitID: scope.Unit, Change: "enrolled", EffectiveOn: day})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = r.Enrolled(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	a, err := r.AccountOf(ctx, student)
	if err != nil || a.Status != "active" || a.Version != 1 || a.OpenedOn != day {
		t.Fatalf("opened %v %v", a, err)
	}
	if _, err = r.Open(ctx, student, day, "duplicate"); !errors.Is(err, domain.ErrAccountExists) {
		t.Fatalf("duplicate: %v", err)
	}
	other := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	if _, err = r.AccountOf(other, student); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("foreign read: %v", err)
	}
	if err = r.Enrolled(other, e); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("foreign event: %v", err)
	}
	if _, err = owner.Exec(ctx, `INSERT INTO finance.savings_card(id,unit_id,account_id,code,issued_at,issue_key) VALUES($1,$2,$3,'ABCDEFGHIJKLMNOPQRSTUVWXYZ',now(),'issue')`, value.NewID(), scope.Unit, a.ID); err != nil {
		t.Fatal(err)
	}
	c := domain.ChangeStatus{AccountID: a.ID, Actor: value.NewID(), Treasurer: true, Version: 1, On: day, To: "frozen", Reason: "Permintaan wali murid"}
	if a, err = r.ChangeStatus(ctx, c); err != nil || a.Status != "frozen" || a.Version != 2 {
		t.Fatalf("freeze %v %v", a, err)
	}
	if _, err = r.ChangeStatus(ctx, c); !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatalf("stale: %v", err)
	}
	c.Version, c.To = 2, "active"
	if _, err = r.ChangeStatus(ctx, c); !errors.Is(err, domain.ErrAccountForbidden) {
		t.Fatalf("unfreeze: %v", err)
	}
	c.Treasurer, c.Principal = false, true
	if a, err = r.ChangeStatus(ctx, c); err != nil || a.Status != "active" || a.Version != 3 || a.FrozenReason != nil {
		t.Fatalf("unfreeze %v %v", a, err)
	}
	c.Treasurer, c.Principal, c.Version, c.To = true, false, 3, "closed"
	r.Pending = func(context.Context, pgx.Tx, value.ID) (bool, error) { return true, nil }
	if _, err = r.ChangeStatus(ctx, c); !errors.Is(err, domain.ErrPendingDeposit) {
		t.Fatalf("pending: %v", err)
	}
	r.Pending = nil
	if a, err = r.ChangeStatus(ctx, c); err != nil || a.Status != "closed" || a.Version != 4 {
		t.Fatalf("close %v %v", a, err)
	}
	var matched bool
	err = owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM finance.savings_account)=1 AND
 (SELECT count(*) FROM finance.ledger_account WHERE kind='student_savings' AND holder_id=$1 AND status='closed')=1 AND
 (SELECT count(*) FROM finance.inbox)=1 AND
 (SELECT count(*) FROM finance.outbox WHERE name=$2)=1 AND
 (SELECT count(*) FROM finance.outbox WHERE name=$3)=3 AND
 (SELECT count(*) FROM finance.savings_card WHERE status='blocked')=1`, student, domain.SavingsAccountOpened, domain.SavingsAccountStatusChanged).Scan(&matched)
	if err != nil || !matched {
		t.Fatalf("unexpected lifecycle rows: %v", err)
	}
}

func TestAccountUnitIsolation(t *testing.T) {
	ctx, r, _, owner, _ := setup(t, 0)
	scope, _ := tenancy.From(ctx)
	student := value.NewID()
	a, err := r.Open(ctx, student, value.Today(value.SystemClock{}), "open")
	if err != nil {
		t.Fatal(err)
	}
	read := tenancy.With(ctx, tenancy.Scope{Unit: scope.Unit})
	if got, err := r.AccountOf(read, student); err != nil || got.ID != a.ID {
		t.Fatalf("read-only lookup: %v", err)
	}
	multi := tenancy.With(ctx, tenancy.Scope{Foundation: value.NewID(), Units: []value.ID{value.NewID(), scope.Unit}})
	if _, err := r.AccountOf(multi, student); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("multi-unit lookup: %v", err)
	}
	if _, err := r.ChangeStatus(multi, domain.ChangeStatus{AccountID: a.ID}); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("multi-unit lock: %v", err)
	}
	var allowed bool
	err = owner.QueryRow(ctx, `SELECT bool_and(has_column_privilege('cendekia_app', attrelid, attname, 'UPDATE')
		= (attname IN ('status','frozen_reason','closed_on','version')))
		FROM pg_attribute WHERE attrelid='finance.savings_account'::regclass AND attnum>0 AND NOT attisdropped`).Scan(&allowed)
	if err != nil || !allowed {
		t.Errorf("unexpected savings account update grants: %v", err)
	}
}
