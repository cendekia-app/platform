package domain

import (
	"strconv"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type (
	// Stall sells to pupils. Outside means that somebody other than the school runs it.
	Stall struct {
		ID                value.ID
		Name              string
		Outside, Archived bool
		Version           int32
		Cashiers          []value.ID
		Menu              []Item
	}
	// Item is on the menu of a stall. Learning means that it does not count for the limit.
	Item struct {
		ID       value.ID
		Name     string
		Price    value.Rupiah
		Learning bool
	}
	// Cart is what a cashier is about to sell.
	Cart struct {
		Student, Stall value.ID
		Picks          []Pick
		Other          value.Rupiah // an amount that is not on the menu
		Total          value.Rupiah // what the cashier's screen showed
		SoldAt         *time.Time   // set when the purchase was kept on the device
	}
	Pick struct {
		Item     value.ID
		Quantity int32
	}
)

const (
	latest = 72 * time.Hour  // BR-009
	skew   = 5 * time.Minute // how far a device's clock may run ahead
)

// Sell turns a cart into a purchase at the prices of the menu.
func (s Stall) Sell(c Cart, now time.Time) (Movement, error) {
	m := Movement{ID: value.NewID(), Kind: Sale, Student: &c.Student, Stall: &s.ID, Day: value.DayOf(now)}
	if c.SoldAt != nil {
		if c.SoldAt.After(now.Add(skew)) {
			return m, &FieldError{Field: "body.soldAt", Message: "Waktu pembelian belum terjadi"}
		}
		if now.Sub(*c.SoldAt) > latest {
			return m, ErrTooOld
		}
		m.Late = true
		if c.SoldAt.Before(now) {
			m.Day = value.DayOf(*c.SoldAt)
		}
	}
	menu := make(map[value.ID]Item, len(s.Menu))
	for _, x := range s.Menu {
		menu[x.ID] = x
	}
	for _, p := range c.Picks {
		x, ok := menu[p.Item]
		if !ok {
			return m, ErrMenuChanged
		}
		m.Lines = append(m.Lines, Line{Item: &x.ID, Name: x.Name, Price: x.Price, Quantity: p.Quantity, Learning: x.Learning})
	}
	if c.Other > 0 {
		m.Lines = append(m.Lines, Line{Price: c.Other, Quantity: 1})
	}
	if len(m.Lines) == 0 {
		return m, &FieldError{Field: "body.items", Message: "Pilih dulu yang dibeli"}
	}
	for _, l := range m.Lines {
		sum := l.Price * value.Rupiah(l.Quantity)
		m.Amount += sum
		if !l.Learning {
			m.Counted += sum
		}
	}
	if m.Amount != c.Total {
		return m, ErrMenuChanged
	}
	if m.Amount > MostPerPupil {
		return m, ErrBalanceShort
	}
	return m, nil
}

// CheckMenu refuses two items a cashier cannot tell apart.
func CheckMenu(items []Item) error {
	seen := make(map[string]bool, len(items))
	for i, x := range items {
		if seen[x.Name] {
			return &FieldError{Field: "body.items[" + strconv.Itoa(i) + "].name", Message: "Nama ini sudah ada di menu"}
		}
		seen[x.Name] = true
	}
	return nil
}
