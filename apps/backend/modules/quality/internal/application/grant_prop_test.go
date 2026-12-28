package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

// unused answers what the test never asks. The name keeps its method Grants visible.
type unused = Grants

// shelf keeps one grant in memory, with the keys of its records.
type shelf struct {
	unused
	grant d.Grant
	book  d.Book
	keys  map[string]value.ID
}

type shelves struct {
	Store
	one *shelf
}

func (s shelves) Grants(_ context.Context, _ bool, fn func(Grants) error) error { return fn(s.one) }

func (s *shelf) Record(context.Context, Change) error { return nil }
func (s *shelf) Grant(context.Context, value.ID, bool) (d.Grant, error) {
	return s.grant, nil
}

func (s *shelf) Book(context.Context, value.ID) (d.Book, error) { return slices.Clone(s.book), nil }
func (s *shelf) SaveGrant(_ context.Context, g d.Grant) error   { s.grant = g; return nil }
func (s *shelf) SaveItems(_ context.Context, g d.Grant) error   { s.grant = g; return nil }
func (s *shelf) Earlier(_ context.Context, _, _ value.ID, key string) (d.Record, error) {
	if r, ok := s.book.Find(s.keys[key]); ok {
		return r, nil
	}
	return d.Record{}, d.ErrNotFound
}

func (s *shelf) AddRecord(_ context.Context, _ value.ID, r d.Record, key string) error {
	for i := range s.book {
		if r.Reverses != nil && s.book[i].ID == *r.Reverses {
			s.book[i].ReversedBy = &r.ID
		}
	}
	s.book, s.keys[key] = append(s.book, r), r.ID
	return nil
}

type desk struct{ me Person }

func (k desk) Caller(context.Context) (Person, error) { return k.me, nil }

// BR-001: whatever people plan, record, cancel and revise, no item spends more than its plan and no grant more than its money.
func TestSpendingStaysInsidePlanAndMoney(t *testing.T) {
	today, err := value.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	reached := map[string]bool{}
	rapid.Check(t, func(t *rapid.T) {
		box := &shelf{keys: map[string]value.ID{}, grant: d.Grant{ID: value.NewID(), Version: 1, GrantText: d.GrantText{
			Year: 2026, Programme: d.Regular, Granted: 1000, Carried: value.Rupiah(rapid.Int64Range(0, 200).Draw(t, "carried")),
		}}}
		s := Service{School: desk{Person{Account: value.NewID(), Today: today, Kind: d.KindOf("sd")}}, Store: shelves{one: box}}
		p := plans{t: t, s: &s, box: box, today: today, reached: reached}
		for n := range rapid.IntRange(1, 40).Draw(t, "steps") {
			p.step(n)
			p.agree()
		}
	})
	for _, step := range []string{"planned", "approved", "received", "spent", "reversed", "reopened", "over plan", "short"} {
		if !reached[step] {
			t.Errorf("no run reached %q, so the test proves less than it says", step)
		}
	}
}

type plans struct {
	t       *rapid.T
	s       *Service
	box     *shelf
	today   value.Date
	reached map[string]bool
}

func (p plans) step(n int) {
	ctx, id, version := context.Background(), p.box.grant.ID, p.box.grant.Version
	key := fmt.Sprint("key", n)
	amount := value.Rupiah(rapid.Int64Range(1, 600).Draw(p.t, "amount"))
	var err error
	did := ""
	switch rapid.SampledFrom([]string{"plan", "approve", "approve", "receive", "receive", "spend", "spend", "spend", "reverse", "reopen", "money"}).Draw(p.t, "step") {
	case "plan":
		did = "planned"
		_, err = p.s.PlanGrant(ctx, id, version, p.items())
	case "approve":
		did = "approved"
		_, err = p.s.ApproveGrant(ctx, id, version, p.today, "disepakati komite")
	case "receive":
		did = "received"
		_, _, err = p.s.AddRecord(ctx, id, key, d.RecordText{Day: p.today, Amount: amount, Stage: 1})
	case "spend":
		if len(p.box.grant.Items) == 0 {
			return
		}
		did = "spent"
		item := rapid.SampledFrom(p.box.grant.Items).Draw(p.t, "item").ID
		_, _, err = p.s.AddRecord(ctx, id, key, d.RecordText{Day: p.today, Amount: amount, Item: &item, Party: "Toko", Proof: "1"})
	case "reverse":
		if len(p.box.book) == 0 {
			return
		}
		did = "reversed"
		_, _, err = p.s.ReverseRecord(ctx, id, rapid.SampledFrom(p.box.book).Draw(p.t, "record").ID, key, "keliru")
	case "reopen":
		did = "reopened"
		_, err = p.s.ReopenGrant(ctx, id, version)
	case "money":
		did = "changed"
		_, err = p.s.SaveGrant(ctx, id, version, d.GrantText{Granted: 1000, Carried: amount / 3})
	}
	switch {
	case err == nil:
		p.reached[did] = true
	case errors.Is(err, d.ErrOverPlan):
		p.reached["over plan"] = true
	case errors.Is(err, d.ErrShort):
		p.reached["short"] = true
	}
}

// items keeps some of the plan, changes some and adds some.
func (p plans) items() []d.GrantItem {
	var out []d.GrantItem
	for _, i := range p.box.grant.Items {
		if rapid.Bool().Draw(p.t, "keep") {
			i.Quantity = rapid.Int64Range(1, 4).Draw(p.t, "quantity")
			out = append(out, i)
		}
	}
	for range rapid.IntRange(0, 2).Draw(p.t, "new") {
		out = append(out, d.GrantItem{Component: d.Library, Books: true, Name: "Buku", Unit: "buah", First: 1, Last: 1,
			Quantity: rapid.Int64Range(1, 4).Draw(p.t, "quantity"), Price: value.Rupiah(rapid.Int64Range(1, 200).Draw(p.t, "price"))})
	}
	return out
}

func (p plans) agree() {
	g, book := p.box.grant, p.box.book
	if g.Left(book) < 0 {
		p.t.Fatalf("the grant holds %d", g.Left(book))
	}
	var spent value.Rupiah
	for _, i := range g.Items {
		of := book.SpentOn(i.ID)
		spent += of
		if of < 0 || of > i.Total() {
			p.t.Fatalf("an item of %d has %d spent", i.Total(), of)
		}
	}
	if spent != book.Spent() {
		p.t.Fatalf("spending of %d lost its item", book.Spent()-spent)
	}
	if g.Approved && g.Planned() > g.Money() {
		p.t.Fatalf("an approved plan of %d has %d", g.Planned(), g.Money())
	}
}
