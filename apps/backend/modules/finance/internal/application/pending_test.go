package application_test

import (
	"context"
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type fakePending struct {
	application.DepositStore
	calls int
}

func (f *fakePending) Submit(_ context.Context, d domain.Submission) (domain.RecordedDeposit, error) {
	f.calls++
	return domain.RecordedDeposit{Class: d.Class}, nil
}

func TestCollectiveValidation(t *testing.T) {
	class, account := value.NewID(), value.NewID()
	for _, tc := range []struct {
		name   string
		amount value.Rupiah
		count  int
		want   error
	}{
		{"zero", 0, 1, value.ErrNegativeAmount}, {"too much", 100000001, 1, domain.ErrAmountTooLarge}, {"too many", 1, 61, domain.ErrTooManyLines}, {"duplicate", 1, 2, domain.ErrDuplicateAccount}, {"maximum", 100000000, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakePending{}
			svc := application.Deposits{Store: f}
			d := domain.Submission{Class: class}
			for range tc.count {
				d.Lines = append(d.Lines, domain.DepositLine{AccountID: account, Amount: tc.amount})
			}
			_, err := svc.Record(t.Context(), d)
			if !errors.Is(err, tc.want) || (f.calls == 1) != (tc.want == nil) {
				t.Fatal(err, f.calls)
			}
		})
	}
	a := application.Access{Staff: value.NewID(), Role: "homeroom_teacher", Classes: []value.ID{class}}
	if _, err := a.Class(value.NewID()); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
	d := domain.Submission{Class: class}
	d.Lines = []domain.DepositLine{{AccountID: account}, {AccountID: value.NewID()}}
	err := application.ValidateLines(d, class, map[value.ID]domain.Candidate{account: {Class: class, Status: "frozen"}})
	if !errors.Is(err, domain.ClassMismatch{Index: 1}) {
		t.Fatal(err)
	}
}

func TestPendingConservation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		cash, clearing := value.NewID(), value.NewID()
		var custody, liability, total value.Rupiah
		for _, amount := range rapid.SliceOfN(rapid.Int64Range(1, 100000000), 1, 60).Draw(t, "lines") {
			l := domain.RecordedLine{ID: value.NewID(), DepositLine: domain.DepositLine{AccountID: value.NewID(), Amount: value.Rupiah(amount)}}
			j := application.PendingJournal(domain.RecordedDeposit{}, l, cash, clearing)
			if ledger.Validate(j) != nil || j.Postings[0].Account != cash || j.Postings[1].Account != clearing {
				t.Fatal(j)
			}
			custody += j.Postings[0].Amount
			liability -= j.Postings[1].Amount
			total += l.Amount
			if custody != total || liability != total {
				t.Fatal(custody, liability, total)
			}
		}
	})
}
