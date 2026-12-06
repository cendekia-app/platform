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
		e    ledger.Entry
		want error
	}{
		{"balanced", ledger.Entry{Postings: []ledger.Posting{{cash, 5000}, {savings, -5000}}}, nil},
		{"unbalanced", ledger.Entry{Postings: []ledger.Posting{{cash, 5000}, {savings, -4000}}}, ledger.ErrUnbalanced},
		{"single", ledger.Entry{Postings: []ledger.Posting{{cash, 5000}}}, ledger.ErrTooFewPostings},
		{"zero", ledger.Entry{Postings: []ledger.Posting{{cash, 0}, {savings, 0}}}, ledger.ErrZeroPosting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := ledger.Validate(tc.e); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
