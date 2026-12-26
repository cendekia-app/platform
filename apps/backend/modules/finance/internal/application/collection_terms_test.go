package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestCollectionTerms(t *testing.T) {
	at := time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name, channel            string
		amount, balance, applied value.Rupiah
		reason                   string
	}{
		{"partial", "va", 20, 50, 20, "applied"}, {"over", "va", 70, 50, 50, "excess"}, {"desk", "va", 50, 10, 10, "excess"}, {"exact", "qris", 50, 50, 50, "applied"},
		{"wrong", "qris", 30, 50, 0, "amount"}, {"changed", "qris", 50, 40, 0, "changed"}, {"expired", "va", 30, 50, 0, "expired"},
		{"blocked", "va", 50, 50, 0, "unavailable"}, {"again", "va", 20, 50, 0, "duplicate"}, {"paid", "va", 10, 0, 0, "settled"},
	} {
		t.Run(c.name, func(t *testing.T) {
			terms := domain.CollectionTerms{Channel: c.channel, Quoted: 50, Balance: c.balance, Received: c.amount, Expires: at.Add(time.Hour), PaidAt: at, Permitted: c.name != "blocked", Claimed: c.name == "again"}
			if c.name == "expired" {
				terms.PaidAt = terms.Expires
			}
			if got, reason := terms.Apply(); got != c.applied || reason != c.reason {
				t.Fatalf("applied %d (%s)", got, reason)
			}
		})
	}
	rapid.Check(t, func(t *rapid.T) {
		money := func(label string) value.Rupiah { return value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, label)) }
		terms := domain.CollectionTerms{Channel: "va", Quoted: money("quoted"), Balance: money("balance"), Received: money("received"), Expires: at.Add(time.Hour), PaidAt: at, Permitted: true}
		applied, _ := terms.Apply()
		held := terms.Received - applied
		if held < 0 || applied <= 0 || applied > terms.Balance || applied > terms.Quoted || applied+held != terms.Received || held > 0 && applied != min(terms.Balance, terms.Quoted) {
			t.Fatalf("terms %+v, applied %d, held %d", terms, applied, held)
		}
		terms.Channel = "qris"
		if paid, _ := terms.Apply(); paid > 0 && (paid != terms.Received || paid != terms.Balance || paid != terms.Quoted) {
			t.Fatal("partial fixed QR")
		}
	})
}
