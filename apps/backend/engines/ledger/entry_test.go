package ledger_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestValidate(t *testing.T) {
	t.Parallel()
	cash, savings := value.NewID(), value.NewID()
	tests := []struct {
		name string
		j    ledger.Journal
		want error
	}{
		{"balanced", ledger.Journal{Postings: []ledger.Posting{{cash, 5000}, {savings, -5000}}}, nil},
		{"unbalanced", ledger.Journal{Postings: []ledger.Posting{{cash, 5000}, {savings, -4000}}}, ledger.ErrUnbalanced},
		{"single", ledger.Journal{Postings: []ledger.Posting{{cash, 5000}}}, ledger.ErrTooFewPostings},
		{"zero", ledger.Journal{Postings: []ledger.Posting{{cash, 0}, {savings, 0}}}, ledger.ErrZeroPosting},
		{"over max", ledger.Journal{Postings: []ledger.Posting{{cash, ledger.MaxPostingAmount + 1}, {savings, -(ledger.MaxPostingAmount + 1)}}}, ledger.ErrAmountOutOfRange},
		{"duplicate account", ledger.Journal{Postings: []ledger.Posting{{cash, 5000}, {cash, -5000}}}, ledger.ErrDuplicateAccount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := ledger.Validate(tc.j); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
