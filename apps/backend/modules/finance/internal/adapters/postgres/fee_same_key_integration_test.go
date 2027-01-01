//go:build integration

package postgres_test

import (
	"encoding/json"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestFeePaymentSameKeyRecordsOnce(t *testing.T) {
	t.Parallel()
	const paid = 10_000
	for op, body := range map[string]func(bills []a.FeeInvoice) any{
		"recordFeePayment": func(bills []a.FeeInvoice) any { return cashPayment(bills[0].ID, paid) },
		"recordFeePaymentSession": func(bills []a.FeeInvoice) any {
			in := a.FeePaymentSessionCreate{Channel: "cash", ReceivedOn: "2026-12-10", TotalAmount: 2 * paid}
			for _, bill := range bills {
				in.Pupils = append(in.Pupils, a.FeePaymentSessionPupil{StudentID: bill.StudentID, Amount: paid, Allocations: cashPayment(bill.ID, paid).Allocations})
			}
			return in
		},
	} {
		t.Run(op, func(t *testing.T) {
			t.Parallel()
			f := newFees(t)
			f.repo.Desk = testCounter{}
			f.publish(t)
			_, issue := f.previewRun(t, pupilsOf(2))
			var run a.FeeBillRun
			f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
			bills := []a.FeeInvoice{f.invoice(t, run.InvoiceIDs[0]), f.invoice(t, run.InvoiceIDs[1])}
			pupils := 1
			if op == "recordFeePaymentSession" {
				pupils = 2
			}
			c := f.maker
			c.Key, c.Operation, c.Permission, c.Input = "held", op, "finance.fee_payment.record", body(bills)
			before := f.books(t)

			type answer struct {
				id       value.ID
				replayed bool
				err      error
			}
			const requests = 12
			start, answers := make(chan struct{}), make(chan answer, requests)
			send := func() (out answer) {
				mine := c
				mine.Replayed = &out.replayed
				raw, err := f.repo.ExecuteFee(f.ctx, mine)
				var body struct{ ID value.ID }
				if err == nil {
					err = json.Unmarshal(raw, &body)
				}
				out.id, out.err = body.ID, err
				return out
			}
			for range requests {
				go func() {
					<-start
					answers <- send()
				}()
			}
			close(start)
			first, replays := value.ID{}, 0
			for range requests {
				got := <-answers
				if got.err != nil || got.id == (value.ID{}) || (first != value.ID{} && got.id != first) {
					t.Fatalf("answer %+v, first %v", got, first)
				}
				first = got.id
				if got.replayed {
					replays++
				}
			}
			if later := send(); later.err != nil || !later.replayed || later.id != first {
				t.Errorf("a later repeat answered %+v", later)
			}
			after := f.books(t)
			if replays != requests-1 || after.Receipts != before.Receipts+pupils || after.Journals != before.Journals+pupils || after.Commands != before.Commands+1 {
				t.Errorf("%d replays, %+v after %+v", replays, after, before)
			}
			for i, bill := range bills {
				want := value.Rupiah(0)
				if i < pupils {
					want = paid
				}
				if got := f.invoice(t, bill.ID); got.PaidAmount != want || got.Balance != bill.Balance-want {
					t.Errorf("bill %d: paid %d, open %d", i, got.PaidAmount, got.Balance)
				}
			}
		})
	}
}
