package application_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestTellerRules(t *testing.T) {
	id, account, class := value.NewID(), value.NewID(), value.NewID()
	for _, tc := range []struct {
		role    string
		classes []value.ID
		want    error
	}{
		{"teller", []value.ID{class}, nil}, {"treasurer", []value.ID{class}, nil},
		{"homeroom_teacher", []value.ID{class}, domain.ErrForbidden}, {"teller", nil, domain.ErrNotRegistered},
	} {
		a := application.Access{Role: tc.role, Staff: value.NewID(), Classes: tc.classes}
		if got, err := a.TellerClass(); !errors.Is(err, tc.want) || (err == nil && got != class) {
			t.Fatal(tc.role, got, err)
		}
	}
	for _, tc := range []struct {
		card domain.Card
		want error
	}{
		{domain.Card{ID: id, Account: account, Status: "active"}, nil},
		{domain.Card{ID: id, Account: account, Status: "blocked"}, domain.ErrCardBlocked},
		{domain.Card{ID: id, Account: value.NewID(), Status: "active"}, domain.ErrCardBlocked},
		{domain.Card{ID: value.NewID(), Account: account, Status: "active"}, domain.ErrCardBlocked},
	} {
		if err := tc.card.Check(id, account); !errors.Is(err, tc.want) {
			t.Fatal(tc.card, err)
		}
	}
	f := &fakePending{}
	d := domain.Submission{Teller: true}
	d.Lines = []domain.DepositLine{{AccountID: account, Amount: 1}, {AccountID: value.NewID(), Amount: 1}}
	if _, err := (application.Deposits{Store: f}).Record(t.Context(), d); !errors.Is(err, domain.ErrNotRegistered) || f.calls != 0 {
		t.Fatal(err, f.calls)
	}
}

func TestTellerClasslessRules(t *testing.T) {
	staff := value.NewID()
	classless := application.Access{Role: "teller", Staff: staff, Classless: true}
	if got, err := classless.TellerClass(); err != nil || got != (value.ID{}) {
		t.Fatalf("verified classless teller: %v %v", got, err)
	}
	treasurer := application.Access{Role: "treasurer", Staff: staff, Classless: true}
	if got, err := treasurer.TellerClass(); err != nil || got != (value.ID{}) {
		t.Fatalf("verified classless treasurer: %v %v", got, err)
	}
	for _, a := range []application.Access{
		{Role: "homeroom_teacher", Staff: staff, Classless: true},
		{Role: "teller", Staff: staff, Classes: []value.ID{{}}},
	} {
		if _, err := a.TellerClass(); !errors.Is(err, domain.ErrForbidden) && !errors.Is(err, domain.ErrNotRegistered) {
			t.Fatalf("unexpected %+v: %v", a, err)
		}
	}
}
