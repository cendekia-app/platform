package application_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func (school) Letterhead(context.Context, value.ID) (org.Letterhead, error) {
	return org.Letterhead{FoundationName: "Yayasan", Unit: org.UnitInfo{Name: "Sekolah"}, AddressLines: []string{"Jalan Contoh"}}, nil
}

type statement struct{}

func (statement) Statement(_ context.Context, _ value.ID, from, _ value.Date) (value.Rupiah, []ledger.Movement, error) {
	rows := make([]ledger.Movement, 200)
	for i := range rows {
		rows[i] = ledger.Movement{On: from.AddDays(i), Change: 1000, BalanceAfter: 5000 + value.Rupiah(i+1)*1000, Source: ledger.SourceTellerDeposit}
	}
	return 5000, rows, nil
}

func TestPassbook(t *testing.T) {
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	a, student, group := value.NewID(), value.NewID(), value.NewID()
	policy := documentAccess{&readPolicy{filter: access.Filter{ClassGroups: []value.ID{group}}}}
	log := &readLog{}
	reads := &application.AccountReads{Clock: value.SystemClock{}, Access: policy, Audit: log, Store: readAccounts{rows: []application.AccountView{{Account: domain.Account{ID: a, StudentID: student}}}}, Roster: groups{byID: map[value.ID]value.ID{student: group}}, People: names{byID: map[value.ID]string{student: "Contoh"}}}
	d := application.Documents{Reads: reads, Org: school{}, Statements: statement{}}
	from := value.DayOf(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	start := time.Now()
	pdf, err := d.Passbook(ctx, a, from, from.AddDays(364))
	if err != nil || time.Since(start) > 2*time.Second {
		t.Fatalf("render: %v", err)
	}
	for _, text := range []string{"%PDF-1.4", "Yayasan", "Sekolah", "Jalan Contoh", "Contoh", "Saldo awal", "Rp 5.000", "Saldo akhir", "Rp 205.000"} {
		if !bytes.Contains(pdf, []byte(text)) {
			t.Errorf("missing %s", text)
		}
	}
	if bytes.Count(pdf, []byte("(Setoran loket)")) != 200 || log.entry.Operation != "getSavingsPassbook" || log.entry.TargetCount != 1 {
		t.Fatal("missing movements or audit")
	}
	if _, err = d.Passbook(ctx, a, from, from.AddDays(365)); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{-1, 366} {
		if _, err = d.Passbook(ctx, a, from, from.AddDays(n)); !errors.Is(err, domain.ErrPassbookRange) {
			t.Fatal(n, err)
		}
	}
	policy.filter.ClassGroups = []value.ID{value.NewID()}
	if _, err = d.Passbook(ctx, a, from, from); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatal(err)
	}
}
