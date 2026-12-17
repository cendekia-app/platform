//go:build integration

package integration

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func mustDay(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// AC-013: a balance on a past day is the sum of the postings dated on or before it.
func TestLedgerBalanceOnPastDays(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	l.book = ledger.NewBook(l.pool, value.FixedClock{T: time.Date(2027, 1, 13, 3, 0, 0, 0, time.UTC)})
	unit := value.NewID()
	cash, student := accounts(t, l, unit)

	for _, p := range []struct {
		on     string
		amount value.Rupiah
	}{{"2027-01-11", 5000}, {"2027-01-12", 3000}, {"2027-01-13", -2000}} {
		j := l.deposit(cash, student, p.amount)
		if p.amount < 0 {
			j = l.withdrawal(cash, student, -p.amount)
		}
		j.On = mustDay(t, p.on)
		if _, err := l.post(t, unit, j); err != nil {
			t.Fatalf("post on %s: %v", p.on, err)
		}
	}

	ctx := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: unit})
	for day, want := range map[string]value.Rupiah{"2027-01-10": 0, "2027-01-11": 5000, "2027-01-12": 8000, "2027-01-13": 6000} {
		got, err := l.book.Balance(ctx, student, mustDay(t, day))
		if err != nil {
			t.Fatalf("Balance(%s): %v", day, err)
		}
		if got != want {
			t.Errorf("Balance(%s) = %d, want %d", day, got, want)
		}
	}
	if got, err := l.book.Balance(ctx, cash, mustDay(t, "2027-01-13")); err != nil || got != 6000 {
		t.Errorf("cash Balance = %d, %v; want 6000", got, err)
	}

	other := tenancy.With(context.Background(), tenancy.Scope{Subject: "test", Unit: value.NewID()})
	if _, err := l.book.Balance(other, student, mustDay(t, "2027-01-13")); !errors.Is(err, ledger.ErrAccountNotFound) {
		t.Errorf("another unit read the balance: %v", err)
	}
}

// AC-014: 130 movements page as 50, 50 and 30 in a fixed order, with no repeat
// or gap, and each balance after matching the running balance.
func TestLedgerMovementsPageWithoutGaps(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)

	days := []value.Date{l.today.AddDays(-2), l.today.AddDays(-1), l.today}
	want := value.Rupiah(0)
	for i := range 130 {
		j := l.deposit(cash, student, value.Rupiah(1000+i))
		j.On = days[i%len(days)] // interleave days so recorded time and posted day disagree
		if _, err := l.post(t, unit, j); err != nil {
			t.Fatal(err)
		}
		want += value.Rupiah(1000 + i)
	}

	var (
		all   []ledger.Movement
		sizes []int
		page  ledger.Page
	)
	for {
		var got ledger.MovementPage
		if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			got, err = l.book.Movements(ctx, tx, student, value.Date{}, value.Date{}, ledger.Page{Limit: 50, Cursor: page.Cursor})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		sizes = append(sizes, len(got.Items))
		all = append(all, got.Items...)
		if got.NextCursor == "" {
			break
		}
		page.Cursor = got.NextCursor
	}
	if len(sizes) != 3 || sizes[0] != 50 || sizes[1] != 50 || sizes[2] != 30 {
		t.Fatalf("page sizes = %v, want [50 50 30]", sizes)
	}

	seen := map[value.ID]bool{}
	running := want
	for i, m := range all {
		if seen[m.PostingID] {
			t.Fatalf("posting %s repeated", m.PostingID)
		}
		seen[m.PostingID] = true
		if m.BalanceAfter != running {
			t.Fatalf("item %d: balance after %d, want %d", i, m.BalanceAfter, running)
		}
		running -= m.Change
		if i == 0 {
			continue
		}
		p := all[i-1]
		ordered := m.On.Before(p.On) ||
			(m.On == p.On && (m.RecordedAt.Before(p.RecordedAt) ||
				(m.RecordedAt.Equal(p.RecordedAt) && m.PostingID.String() < p.PostingID.String())))
		if !ordered {
			t.Fatalf("item %d is not after item %d in posted day, recorded time and ID order", i, i-1)
		}
	}
	if running != 0 {
		t.Errorf("running balance ends at %d, want 0", running)
	}

	// A cursor from one day range is refused for another.
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		first, err := l.book.Movements(ctx, tx, student, value.Date{}, value.Date{}, ledger.Page{Limit: 10})
		if err != nil {
			return err
		}
		_, err = l.book.Movements(ctx, tx, student, l.today, l.today, ledger.Page{Limit: 10, Cursor: first.NextCursor})
		return err
	}); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Errorf("cursor reused with other filters: %v", err)
	}

	// A day range keeps the running balance of earlier days.
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		got, err := l.book.Movements(ctx, tx, student, l.today, l.today, ledger.Page{Limit: 200})
		if err != nil {
			return err
		}
		if len(got.Items) != 43 || got.Items[0].BalanceAfter != want {
			t.Errorf("today's movements: %d items, first balance %d; want 43 and %d", len(got.Items), got.Items[0].BalanceAfter, want)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// FR-011: a cursor the engine did not issue is refused, even with a matching
// filter fingerprint, so a made-up position cannot skip movements.
func TestLedgerMovementsRefuseUnissuedCursor(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	for range 3 {
		if _, err := l.post(t, unit, l.deposit(cash, student, 1_000)); err != nil {
			t.Fatal(err)
		}
	}
	movements := func(c string) (ledger.MovementPage, error) {
		var got ledger.MovementPage
		err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			got, err = l.book.Movements(ctx, tx, student, value.Date{}, value.Date{}, ledger.Page{Limit: 1, Cursor: c})
			return err
		})
		return got, err
	}
	first, err := movements("")
	if err != nil || first.NextCursor == "" {
		t.Fatalf("first page: cursor %q, error %v", first.NextCursor, err)
	}
	if _, err := movements(first.NextCursor); err != nil {
		t.Fatalf("issued cursor refused: %v", err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	raw[19] ^= 0xff // the posting ID starts after the version, day and recorded time
	forged := base64.RawURLEncoding.EncodeToString(raw)
	if _, err := movements(forged); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Errorf("unissued cursor: error = %v, want ErrInvalidCursor", err)
	}
}
