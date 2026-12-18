package ledger

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCursorRoundTripAndFilter(t *testing.T) {
	t.Parallel()
	on, _ := value.ParseDate("2027-01-12")
	acct := value.NewID()
	filter := filterPrint(acct, value.Date{}, on)
	c := cursor{On: on, RecordedAt: time.Date(2027, 1, 12, 3, 4, 5, 123456000, time.UTC), PostingID: value.NewID(), Filter: filter}

	s := c.encode()
	if len(s) > 200 {
		t.Fatalf("cursor is %d characters, over the 200 the API allows", len(s))
	}
	got, err := decodeCursor(s, filter)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Errorf("round trip = %+v, want %+v", got, c)
	}
	if _, err := decodeCursor(s, filterPrint(acct, on, on)); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("cursor accepted for another day range: %v", err)
	}
	if _, err := decodeCursor(s, filterPrint(value.NewID(), value.Date{}, on)); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("cursor accepted for another account: %v", err)
	}
	for _, bad := range []string{"", "!!", s[:len(s)-2]} {
		if _, err := decodeCursor(bad, filter); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("decodeCursor(%q) = %v, want ErrInvalidCursor", bad, err)
		}
	}
}

func TestPageLimit(t *testing.T) {
	t.Parallel()
	for in, want := range map[int32]int32{0: 50, 1: 1, 200: 200} {
		if got, err := pageLimit(Page{Limit: in}); err != nil || got != want {
			t.Errorf("pageLimit(%d) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []int32{-1, 201} {
		if _, err := pageLimit(Page{Limit: in}); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("pageLimit(%d) accepted", in)
		}
	}
}
