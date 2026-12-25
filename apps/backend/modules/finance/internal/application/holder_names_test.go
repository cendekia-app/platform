package application_test

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type staffDirectory struct {
	people.Service
	names map[value.ID]string
	asked map[value.ID]int
}

func (d staffDirectory) Staff(_ context.Context, id value.ID, _ value.Date) (people.StaffInfo, error) {
	d.asked[id]++
	name, ok := d.names[id]
	if !ok {
		return people.StaffInfo{}, people.ErrNotFound
	}
	return people.StaffInfo{ID: id, FullName: name}, nil
}

type heldCash struct {
	application.CustodyStore
	application.DifferenceStore
	accounts    []domain.CustodyAccount
	differences []domain.CashDifference
}

func (h heldCash) Accounts(context.Context, domain.CashActor, application.CustodyFilter) ([]domain.CustodyAccount, error) {
	return h.accounts, nil
}

func (h heldCash) Differences(context.Context, domain.CashActor, application.DifferenceFilter) ([]domain.CashDifference, error) {
	return h.differences, nil
}

func TestCashHeldByStaffCarriesTheHolderName(t *testing.T) {
	known, gone := value.NewID(), value.NewID()
	people := staffDirectory{names: map[value.ID]string{known: "Guru Contoh"}, asked: map[value.ID]int{}}
	store := heldCash{
		accounts:    []domain.CustodyAccount{{Kind: "safe"}, {Kind: "staff", Holder: &known}, {Kind: "staff", Holder: &gone}},
		differences: []domain.CashDifference{{Holder: &known}, {Holder: &known}, {}},
	}
	ctx := tenancy.With(tenancy.WithSubject(context.Background(), "staff"), tenancy.Scope{Unit: value.NewID(), Write: true})
	roles := cashRoles{value.NewID(), "treasurer"}

	accounts, err := application.Custody{People: people, Roles: roles, Store: store}.Accounts(ctx, application.CustodyFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", "Guru Contoh", ""} {
		if accounts[i].HolderName != want {
			t.Errorf("account %d: holder name %q, want %q", i, accounts[i].HolderName, want)
		}
	}
	people.asked[known] = 0
	differences, err := application.Differences{People: people, Roles: roles, Store: store}.List(ctx, application.DifferenceFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Guru Contoh", "Guru Contoh", ""} {
		if differences[i].HolderName != want {
			t.Errorf("difference %d: holder name %q, want %q", i, differences[i].HolderName, want)
		}
	}
	if people.asked[known] != 1 {
		t.Errorf("one holder was looked up %d times, want once", people.asked[known])
	}
}
