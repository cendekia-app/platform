package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (g GoodsRegistration) Validate(today value.Date) error {
	if blank(g.Source) || blank(g.Room) || blank(g.Item) || int(g.Year) > today.MidnightUTC().Year() {
		return ErrInvalid
	}
	if !g.Consumable && (g.Quantity != 1 || g.Minimum != 0) || g.Consumable && g.Condition != "good" {
		return ErrQuantity
	}
	if (g.PurchaseID == nil) != (g.Line == nil) || g.PurchaseID != nil && g.Quantity == 0 {
		return ErrSource
	}
	return nil
}

// CheckReceipt uses the original registered quantity, even after later issues or disposal.
func (g GoodsRegistration) CheckReceipt(p Purchase, used int64) error {
	if g.Line == nil || *g.Line < 1 || int(*g.Line) > len(p.Request.Lines) {
		return ErrSource
	}
	item := p.Request.Lines[*g.Line-1].Item
	if !strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(g.Item)) || used+int64(g.Quantity) > int64(p.Accepted(*g.Line)) {
		return ErrSource
	}
	return nil
}

func (g *SchoolGoods) Move(place GoodsLocation) error {
	if g.Loan != nil || g.Retirement != nil {
		return ErrState
	}
	if blank(place.Room) {
		return ErrInvalid
	}
	g.Registration.Room = place.Room
	g.Registration.CustodianID = place.CustodianID
	return nil
}

func (g *SchoolGoods) Lend(loan GoodsLoan, today value.Date) error {
	r := g.Registration
	if g.Loan != nil || g.Retirement != nil || r.Consumable || r.Condition != "good" || r.Quantity != 1 {
		return ErrState
	}
	if loan.DueOn.Before(today) {
		return ErrInvalid
	}
	g.Loan = &loan
	g.LentOn = &today
	return nil
}

func (g *SchoolGoods) Return(r GoodsReturn) error {
	if g.Loan == nil {
		return ErrState
	}
	g.Loan = nil
	g.LentOn = nil
	g.Registration.Condition = r.Condition
	return nil
}

func (g *SchoolGoods) Count(c GoodsCount, today value.Date) error {
	if g.Loan != nil || g.Retirement != nil {
		return ErrState
	}
	r := &g.Registration
	if c.Quantity < 0 || c.Quantity > 100000 || !r.Consumable && c.Quantity > 1 || r.Consumable && c.Condition != "good" {
		return ErrQuantity
	}
	if r.Quantity != c.Quantity && blank(c.Reason) {
		return ErrInvalid
	}
	r.Quantity = c.Quantity
	r.Condition = c.Condition
	g.CountedOn = &today
	g.Note = c.Reason
	return nil
}

func (g *SchoolGoods) Adjust(a GoodsAdjustment) error {
	if !g.Registration.Consumable {
		return ErrState
	}
	if blank(a.Reason) {
		return ErrInvalid
	}
	n := g.Registration.Quantity
	if a.Quantity <= 0 || a.Incoming && a.Quantity > 100000-n || !a.Incoming && a.Quantity > n {
		return ErrQuantity
	}
	if a.Incoming {
		n += a.Quantity
	} else {
		n -= a.Quantity
	}
	g.Registration.Quantity = n
	g.Note = a.Reason
	return nil
}

func (g *SchoolGoods) Retire(r GoodsRetirement, today value.Date) error {
	if g.Registration.Consumable || g.Loan != nil || g.Retirement != nil {
		return ErrState
	}
	if blank(r.Reference) || blank(r.Reason) {
		return ErrInvalid
	}
	g.Retirement = &r
	g.RetiredOn = &today
	return nil
}
