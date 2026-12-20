//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func purpose(t *testing.T, x cashFixture) domain.DeductionPurpose {
	t.Helper()
	s := postgres.Debits{CashStore: x.store}
	p, _, err := s.Purpose(x.ctx, x.counter, domain.PurposeChange{Name: "Buku LKS", Action: "propose", Key: "books", Max: new(value.Rupiah(150000))})
	if err != nil || p.Status != "proposed" || p.PendingAction == nil {
		t.Fatal(p, err)
	}
	c := domain.PurposeChange{ID: p.ID, Version: 1, Action: "approve"}
	if _, _, err = s.Purpose(x.ctx, x.counter, c); !errors.Is(err, domain.Refusal("same-person-refused")) {
		t.Fatal(err)
	}
	p, _, err = s.Purpose(x.ctx, x.holder, c)
	if err != nil || p.Status != "active" || p.PendingAction != nil {
		t.Fatal(p, err)
	}
	return p
}

func TestPurposeLifecycle(t *testing.T) {
	x := cashSetup(t)
	p := purpose(t, x)
	s := postgres.Debits{CashStore: x.store}
	if _, _, err := s.Purpose(x.ctx, x.counter, domain.PurposeChange{Name: " buku lks ", Action: "propose", Key: "again"}); !errors.Is(err, domain.Refusal("purpose-name-taken")) {
		t.Fatal(err)
	}
	if _, err := x.owner.Exec(x.ctx, "UPDATE finance.deduction_purpose SET name='Changed'"); err == nil {
		t.Fatal("renamed")
	}
	for _, action := range []string{"deactivate", "approve", "reactivate", "approve"} {
		a := x.counter
		if action == "approve" {
			a = x.holder
		}
		var err error
		p, _, err = s.Purpose(x.ctx, a, domain.PurposeChange{ID: p.ID, Version: p.Version, Action: action})
		if err != nil || p.Name != "Buku LKS" {
			t.Fatal(p, err)
		}
	}
	for i := range 2 {
		row, _, err := s.Purpose(x.ctx, x.counter, domain.PurposeChange{Name: "Atlas", Action: "propose", Key: value.NewID().String()})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			_, _, err = s.Purpose(x.ctx, x.holder, domain.PurposeChange{ID: row.ID, Version: row.Version, Action: "reject", Reason: "Belum disetujui"})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	rows, err := s.Purposes(x.ctx, x.counter, []string{"active"}, 200, "")
	if err != nil || len(rows.Items) != 1 || rows.Items[0].ID != p.ID {
		t.Fatal(rows, err)
	}
	assertCashIsolation(t, x, "deduction_purpose")
	assertCashIsolation(t, x, "purpose_event")
}

func TestPurposeOrder(t *testing.T) {
	x := cashSetup(t)
	s := debitStore(x)
	for _, name := range []string{"Zebra", "Atlas", "Buku", "Peta"} {
		p, _, err := s.Purpose(x.ctx, x.counter, domain.PurposeChange{Name: name, Action: "propose", Key: name})
		if err != nil {
			t.Fatal(err)
		}
		p, _, err = s.Purpose(x.ctx, x.holder, domain.PurposeChange{ID: p.ID, Version: 1, Action: "approve"})
		if err != nil {
			t.Fatal(err)
		}
		if name != "Peta" {
			continue
		}
		if _, _, err = s.Purpose(x.ctx, x.counter, domain.PurposeChange{ID: p.ID, Version: 2, Action: "deactivate"}); err != nil {
			t.Fatal(err)
		}
		if _, _, err = s.Purpose(x.ctx, x.holder, domain.PurposeChange{ID: p.ID, Version: 3, Action: "approve"}); err != nil {
			t.Fatal(err)
		}
		_, _, err = s.Deductions(x.ctx, x.counter, "inactive", domain.CreateDeductionsRequest{AccountIDs: []value.ID{x.account}, PurposeID: p.ID, Amount: 5000})
		if !errors.Is(err, domain.Refusal("purpose-inactive")) {
			t.Fatal(err)
		}
	}
	rows, err := s.Purposes(x.ctx, x.counter, []string{"active"}, 2, "")
	if err != nil || len(rows.Items) != 2 || rows.Items[0].Name != "Atlas" || rows.Items[1].Name != "Buku" || rows.NextCursor == nil {
		t.Fatal(rows, err)
	}
	rest, err := s.Purposes(x.ctx, x.counter, []string{"active"}, 2, *rows.NextCursor)
	if err != nil || len(rest.Items) != 1 || rest.Items[0].Name != "Zebra" || rest.NextCursor != nil {
		t.Fatal(rest, err)
	}
}
