package domain

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	maxItems  = 300
	maxAmount = value.Rupiah(1_000_000_000_000)
)

// GrantText is what a treasurer writes about the grant of a year.
type GrantText struct {
	Year      int32
	Programme Programme
	// State means that the government runs the school. It lowers the limit for honor.
	State bool
	// Granted is the grant of the whole year, Carried what was left of the year before.
	Granted, Carried value.Rupiah
}

// GrantItem is one line of the plan. It counts quantity times price for every month from First through Last.
type GrantItem struct {
	ID          value.ID
	Component   string
	Name        string
	Books       bool
	Quantity    int64
	Unit        string
	Price       value.Rupiah
	First, Last int32
	// Serves is the improvement of a self-evaluation that asked for it.
	Serves *value.ID
}

func (i GrantItem) Total() value.Rupiah {
	return i.Price * value.Rupiah(i.Quantity) * value.Rupiah(i.Last-i.First+1)
}

// Use is what a limit counts the item as.
func (i GrantItem) Use() string {
	if i.Component == Library {
		if i.Books {
			return "books"
		}
		return ""
	}
	return i.Component
}

// Grant is the plan of a year and programme.
type Grant struct {
	ID value.ID
	GrantText
	Items      []GrantItem
	Approved   bool
	MetOn      *value.Date // when the school and its committee agreed on the plan
	Reason     string      // why the plan breaks a limit
	Half, Full *value.Date // when the two reports were sent
	Version    int32
}

// Money is what the grant has for the year.
func (g GrantText) Money() value.Rupiah { return g.Granted + g.Carried }

func (g Grant) Planned() value.Rupiah {
	var all value.Rupiah
	for _, i := range g.Items {
		all += i.Total()
	}
	return all
}

func (g Grant) Item(id value.ID) (GrantItem, bool) {
	at := slices.IndexFunc(g.Items, func(i GrantItem) bool { return i.ID == id })
	if at < 0 {
		return GrantItem{}, false
	}
	return g.Items[at], true
}

// Near tells whether a school still writes about a year: last year, this year or the next.
func Near(year int32, today value.Date) bool {
	from := year - yearOf(today)
	return from >= -1 && from <= 1
}

func (t GrantText) Clean(today value.Date) (GrantText, error) {
	switch {
	case !Near(t.Year, today):
		return t, &FieldError{"body.year", "Pilih tahun lalu, tahun ini, atau tahun depan"}
	case !slices.Contains(Programmes, t.Programme):
		return t, &FieldError{"body.programme", "Pilih jenis bantuan"}
	case t.Granted <= 0 || t.Granted > maxAmount:
		return t, &FieldError{"body.granted", "Isi dana setahun"}
	case t.Carried < 0 || t.Carried > maxAmount:
		return t, &FieldError{"body.carried", "Isi sisa tahun lalu, atau nol"}
	}
	return t, nil
}

// Change replaces the amounts of a draft. Year and programme stay.
func (g *Grant) Change(t GrantText, book Book) error {
	if g.Approved {
		return ErrApproved
	}
	t.Year, t.Programme = g.Year, g.Programme
	if book.Received()+t.Carried < book.Spent() {
		return ErrShort
	}
	g.GrantText = t
	g.Version++
	return nil
}

// Plan replaces the items of a draft. An item with records stays and keeps enough for what was spent.
func (g *Grant) Plan(k Kind, items []GrantItem, book Book) error {
	if g.Approved {
		return ErrApproved
	}
	if len(items) > maxItems {
		return &FieldError{"body.items", fmt.Sprintf("Isi paling banyak %d kebutuhan", maxItems)}
	}
	allowed := k.Components(g.Programme)
	seen := map[value.ID]bool{}
	next := make([]GrantItem, len(items))
	for n, i := range items {
		clean, err := i.clean(fmt.Sprintf("body.items[%d]", n), allowed)
		if err != nil {
			return err
		}
		if _, known := g.Item(i.ID); !known {
			clean.ID = value.NewID()
		}
		if seen[clean.ID] {
			return &FieldError{fmt.Sprintf("body.items[%d].id", n), "Kebutuhan ini tertulis dua kali"}
		}
		seen[clean.ID] = true
		next[n] = clean
	}
	after := *g
	after.Items = next
	for _, i := range g.Items {
		spent := book.SpentOn(i.ID)
		if kept, still := after.Item(i.ID); !still && book.Uses(i.ID) || still && kept.Total() < spent {
			return ErrItemSpent
		}
	}
	after.Version++
	*g = after
	return nil
}

func (i GrantItem) clean(field string, allowed []Component) (GrantItem, error) {
	var err error
	if !slices.ContainsFunc(allowed, func(c Component) bool { return c.Code == i.Component }) {
		return i, &FieldError{field + ".component", "Pilih komponen"}
	}
	if i.Name, err = words(field+".name", i.Name, "Isi kebutuhan"); err != nil {
		return i, err
	}
	if i.Unit, err = words(field+".unit", i.Unit, "Isi satuan"); err != nil {
		return i, err
	}
	switch {
	case i.Quantity < 1 || i.Quantity > 100_000:
		return i, &FieldError{field + ".quantity", "Isi jumlah"}
	case i.Price < 1 || i.Price > 10_000_000_000:
		return i, &FieldError{field + ".price", "Isi harga"}
	case i.First < 1 || i.Last > 12 || i.Last < i.First:
		return i, &FieldError{field + ".lastMonth", "Bulan terakhir tidak boleh sebelum bulan pertama"}
	case i.Total() > maxAmount:
		return i, &FieldError{field + ".price", "Jumlahnya terlalu besar"}
	}
	i.Books = i.Books && i.Component == Library
	return i, nil
}

// Check is one limit against the plan and against what was spent.
type Check struct {
	Limit
	Bound, Planned, Spent value.Rupiah
	Broken                bool // by the plan
}

func (g Grant) Checks(k Kind, book Book) []Check {
	limits := k.Limits(g.Programme, g.State)
	out := make([]Check, len(limits))
	for n, l := range limits {
		c := Check{Limit: l, Bound: l.Bound(g.Granted)}
		for _, i := range g.Items {
			if i.Use() == l.Use {
				c.Planned += i.Total()
				c.Spent += book.SpentOn(i.ID)
			}
		}
		c.Broken = l.Broken(g.Granted, c.Planned)
		out[n] = c
	}
	return out
}

// Approve fixes the plan that the school and its committee agreed on.
func (g *Grant) Approve(k Kind, metOn value.Date, reason string, today value.Date) error {
	reason = strings.TrimSpace(reason)
	switch {
	case g.Approved:
		return ErrApproved
	case len(g.Items) == 0:
		return &FieldError{"items", "Isi rencana dulu"}
	case metOn.IsZero() || metOn.After(today):
		return &FieldError{"body.metOn", "Isi tanggal rapat yang sudah berlangsung"}
	case g.Planned() > g.Money():
		return ErrOverMoney
	}
	broken := slices.ContainsFunc(g.Checks(k, nil), func(c Check) bool { return c.Broken })
	if broken && reason == "" {
		return ErrBreaksLimit
	}
	if !broken {
		reason = ""
	}
	g.Approved, g.MetOn, g.Reason = true, &metOn, reason
	g.Version++
	return nil
}

// Reopen lets the treasurer revise an approved plan. Recording spending waits until it is approved again.
func (g *Grant) Reopen() error {
	if !g.Approved {
		return ErrDraft
	}
	g.Approved = false
	g.Version++
	return nil
}

// Reports are the reports about the year as they stand today. A grant without rules here has none.
func (g Grant) Reports(k Kind, sums Sums, today value.Date) []Report {
	if !k.HasReports(g.Programme) {
		return nil
	}
	full := report(FullYear, g.Year, g.Full, today)
	if g.Programme != Regular {
		return []Report{full}
	}
	half := report(HalfYear, g.Year, g.Half, today)
	// What was left of the year before counts as spent first.
	half.ToSpend = max((sums.First+1)/2-max(sums.Spent-g.Carried, 0), 0)
	return []Report{half, full}
}

// Sent notes when a report went to the government, or takes the note back.
func (g *Grant) Sent(k Kind, stage Stage, on *value.Date, today value.Date) error {
	if !slices.ContainsFunc(g.Reports(k, Sums{}, today), func(r Report) bool { return r.Stage == stage }) {
		return &FieldError{"body.stage", "Bantuan ini tidak punya laporan itu"}
	}
	if on != nil && (on.After(today) || yearOf(*on) < g.Year) {
		return &FieldError{"body.sentOn", "Pilih tanggal laporan benar-benar dikirim"}
	}
	if stage == HalfYear {
		g.Half = on
	} else {
		g.Full = on
	}
	g.Version++
	return nil
}
