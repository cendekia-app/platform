package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// Whatever the two units do and in whatever order: the receiver holds an entry exactly while the transfer is received, the sender's
// stands until it is cancelled, and nothing happens after that.
func TestTransferSteps(t *testing.T) {
	c := d.DefaultChart()
	purse := d.Purse{Fund: c.Funds[0].ID}
	for _, a := range c.Accounts {
		if a.Code == "1130" {
			purse.Account = a.ID
		}
	}
	from, to, other := value.NewID(), value.NewID(), value.NewID()
	day := value.DateFromUTC(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))
	rapid.Check(t, func(r *rapid.T) {
		tr := d.Transfer{ID: value.NewID(), From: from, State: d.Sent, SentEntry: value.NewID(), Version: 1,
			TransferText: d.TransferText{To: to, Day: day, Amount: value.Rupiah(rapid.Int64Range(1, 1_000_000).Draw(r, "amount")), Memo: "Iuran"}}
		sent, received := tr.Amount, value.Rupiah(0)
		for range rapid.IntRange(1, 12).Draw(r, "steps") {
			before := tr
			var err error
			switch rapid.SampledFrom([]string{"receive", "refuse", "sender", "receiver", "other"}).Draw(r, "step") {
			case "receive":
				var e d.EntryText
				if e, err = tr.Receive(c, purse, day); err == nil {
					tr.ReceivedEntry = new(value.NewID())
					received += e.Lines[0].Amount
				}
			case "refuse":
				err = tr.Refuse("Belum masuk")
			case "sender":
				var entry *value.ID
				if entry, err = tr.TakeBack(from); err == nil {
					if entry == nil || *entry != tr.SentEntry {
						r.Fatal("the sender cancels another entry")
					}
					sent -= tr.Amount
				}
			case "receiver":
				var entry *value.ID
				if entry, err = tr.TakeBack(to); err == nil && entry != nil {
					received -= tr.Amount
				}
			case "other":
				if _, err = tr.TakeBack(other); err == nil {
					r.Fatal("a third unit changed the transfer")
				}
			}
			if err != nil && tr != before {
				r.Fatalf("a refused step changed %v to %v", before, tr)
			}
			if err == nil && (tr.Version != before.Version+1 || before.State == d.Cancelled) {
				r.Fatalf("%v became %v", before, tr)
			}
			if (received != 0) != (tr.State == d.Received) || (sent != 0) != (tr.State != d.Cancelled) || received < 0 || received > sent {
				r.Fatalf("state %s with %d sent and %d received", tr.State, sent, received)
			}
			if (tr.ReceivedEntry != nil) != (tr.State == d.Received) || tr.State == d.Refused && tr.Reason == "" || tr.State != d.Refused && tr.State != d.Cancelled && tr.Reason != "" {
				r.Fatalf("%v", tr)
			}
		}
	})
}
