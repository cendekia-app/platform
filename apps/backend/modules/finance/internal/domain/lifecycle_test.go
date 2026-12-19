package domain_test

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestAccountTransitions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		from, to             string
		treasurer, principal bool
		balance              value.Rupiah
		want                 error
	}{
		{"active", "frozen", true, false, 5000, nil},
		{"active", "frozen", false, true, 0, nil},
		{"active", "active", false, true, 0, domain.ErrInvalidStatus},
		{"frozen", "active", true, false, 5000, domain.ErrAccountForbidden},
		{"frozen", "active", false, true, 5000, nil},
		{"frozen", "closed", true, false, 5000, domain.ErrAccountNotEmpty},
		{"frozen", "closed", true, false, 0, nil},
		{"active", "closed", false, true, 0, domain.ErrAccountForbidden},
		{"closed", "closed", false, true, 0, domain.ErrInvalidStatus},
		{"active", "frozen", false, false, 0, domain.ErrAccountForbidden},
	} {
		a := domain.Account{Status: tc.from, Version: 1, Balance: tc.balance}
		c := domain.ChangeStatus{To: tc.to, Version: 1, On: value.Today(value.SystemClock{}), Treasurer: tc.treasurer, Principal: tc.principal, Actor: value.NewID(), Reason: "Permintaan wali murid"}
		if err := a.ValidateChange(c); !errors.Is(err, tc.want) {
			t.Errorf("%s to %s: got %v want %v", tc.from, tc.to, err, tc.want)
		}
	}
}

func TestCloseRequiresZeroBalance(t *testing.T) {
	t.Parallel()
	c := domain.ChangeStatus{To: "closed", Treasurer: true, Actor: value.NewID(), On: value.Today(value.SystemClock{}), Version: 1}
	rapid.Check(t, func(t *rapid.T) {
		balance := value.Rupiah(rapid.Int64Range(0, 1_000_000_000_000).Draw(t, "balance"))
		a := domain.Account{Status: rapid.SampledFrom([]string{"active", "frozen"}).Draw(t, "status"), Version: 1, Balance: balance}
		var want error
		if balance != 0 {
			want = domain.ErrAccountNotEmpty
		}
		if err := a.ValidateChange(c); !errors.Is(err, want) {
			t.Fatalf("close with balance %d: %v, want %v", balance, err, want)
		}
	})
}
