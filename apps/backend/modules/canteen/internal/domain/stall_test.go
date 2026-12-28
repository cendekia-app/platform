package domain_test

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

func TestSell(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC) // 08.00 in Jakarta
	bread, book, gone := value.NewID(), value.NewID(), value.NewID()
	stall := d.Stall{ID: value.NewID(), Menu: []d.Item{{ID: bread, Name: "Roti", Price: 3000}, {ID: book, Name: "Buku tulis", Price: 5000, Learning: true}}}
	field := new(d.FieldError)
	for name, tc := range map[string]struct {
		cart            d.Cart
		amount, counted value.Rupiah
		late            bool
		day             string
		err             error
	}{
		"menu, learning and other": {cart: d.Cart{Picks: []d.Pick{{Item: bread, Quantity: 2}, {Item: book, Quantity: 1}}, Other: 500, Total: 11_500}, amount: 11_500, counted: 6500, day: "2026-12-26"},
		"price changed":            {cart: d.Cart{Picks: []d.Pick{{Item: bread, Quantity: 1}}, Total: 2500}, err: d.ErrMenuChanged},
		"item gone":                {cart: d.Cart{Picks: []d.Pick{{Item: gone, Quantity: 1}}, Total: 2500}, err: d.ErrMenuChanged},
		"nothing":                  {err: field},
		"yesterday, sent today":    {cart: d.Cart{Other: 1000, Total: 1000, SoldAt: new(now.Add(-9 * time.Hour))}, amount: 1000, counted: 1000, late: true, day: "2026-12-25"},
		"clock runs ahead":         {cart: d.Cart{Other: 1000, Total: 1000, SoldAt: new(now.Add(4 * time.Minute))}, amount: 1000, counted: 1000, late: true, day: "2026-12-26"},
		"in the future":            {cart: d.Cart{Other: 1000, Total: 1000, SoldAt: new(now.Add(6 * time.Minute))}, err: field},
		"three days old":           {cart: d.Cart{Other: 1000, Total: 1000, SoldAt: new(now.Add(-72 * time.Hour))}, amount: 1000, counted: 1000, late: true, day: "2026-12-23"},
		"older":                    {cart: d.Cart{Other: 1000, Total: 1000, SoldAt: new(now.Add(-72*time.Hour - time.Second))}, err: d.ErrTooOld},
		"more than anybody has":    {cart: d.Cart{Other: 10_000_001, Total: 10_000_001}, err: d.ErrBalanceShort},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m, err := stall.Sell(tc.cart, now)
			if tc.err != nil {
				if !errorLike(err, tc.err) {
					t.Fatalf("got %v, want %v", err, tc.err)
				}
				return
			}
			if err != nil || m.Amount != tc.amount || m.Counted != tc.counted || m.Late != tc.late || m.Day.String() != tc.day {
				t.Fatalf("got %+v, %v", m, err)
			}
		})
	}
}
