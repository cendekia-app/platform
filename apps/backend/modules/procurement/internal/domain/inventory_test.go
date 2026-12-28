package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestGoods(t *testing.T) {
	today, err := value.ParseDate("2026-12-25")
	check(t, err, nil)
	id, line := value.NewID(), int32(1)
	g := SchoolGoods{Registration: GoodsRegistration{Year: 2026, Item: "Layar", Code: "L", Condition: "good", Quantity: 1, Room: "Kelas", Source: "Hibah", PurchaseID: &id, Line: &line}}
	check(t, g.Registration.Validate(today), nil)
	p := Purchase{SchoolPurchase: SchoolPurchase{Request: PurchaseRequest{Lines: []PurchaseLine{{Item: "Layar"}}}, Deliveries: []PurchaseDelivery{{Line: 1, Accepted: 1}}}}
	check(t, g.Registration.CheckReceipt(p, 0), nil)
	check(t, g.Registration.CheckReceipt(p, 1), ErrSource)
	place := GoodsLocation{"Lab", id}
	loan := GoodsLoan{id, today}
	retire := GoodsRetirement{"BA", "Rusak"}
	check(t, g.Move(place), nil)
	check(t, g.Lend(loan, today), nil)
	for _, e := range []error{g.Lend(loan, today), g.Move(place), g.Retire(retire, today), g.Count(GoodsCount{}, today)} {
		check(t, e, ErrState)
	}
	check(t, g.Return(GoodsReturn{"repair"}), nil)
	check(t, g.Lend(loan, today), ErrState)
	check(t, g.Count(GoodsCount{Condition: "good"}, today), ErrInvalid)
	check(t, g.Count(GoodsCount{Condition: "good", Reason: "Belum ditemukan"}, today), nil)
	check(t, g.Lend(loan, today), ErrState)
	check(t, g.Count(GoodsCount{Quantity: 1, Condition: "good", Reason: "Ditemukan"}, today), nil)
	check(t, g.Retire(retire, today), nil)
	check(t, g.Lend(loan, today), ErrState)
	check(t, g.Move(place), ErrState)
	check(t, g.Retire(retire, today), ErrState)
}
