package application

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

func TestEstimateBound(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.Int32Range(1, 100000).Draw(t, "quantity")
		amount := value.Rupiah(rapid.Int64Range(1, int64(d.MaxTotal)).Draw(t, "price"))
		p, err := d.Submit(d.PurchaseRequest{Budget: "A", Reason: "Lab", Lines: []d.PurchaseLine{{Item: "B", Quantity: n, UnitAmount: amount}}}, &d.PurchaseRules{Reference: "A"}, d.Actor{}, value.Date{})
		want := value.Rupiah(n) * amount
		if want > d.MaxTotal && !errors.Is(err, d.ErrTotal) || want <= d.MaxTotal && (err != nil || p.Total != want) {
			t.Fatalf("estimate %d error %v, want %d or refusal", p.Total, err, want)
		}
	})
}

func TestStockBound(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		g := d.SchoolGoods{Registration: d.GoodsRegistration{Consumable: true}}
		var n int32
		for range 50 {
			amount := rapid.Int32Range(1, 100000).Draw(t, "amount")
			incoming := rapid.Bool().Draw(t, "incoming")
			next := n - amount
			if incoming {
				next = n + amount
			}
			valid := next >= 0 && next <= 100000
			err := g.Adjust(d.GoodsAdjustment{Incoming: incoming, Quantity: amount, Reason: "Kelas"})
			if valid {
				n = next
			}
			if (err == nil) != valid || g.Registration.Quantity != n {
				t.Fatal("balance changed incorrectly")
			}
		}
	})
}
