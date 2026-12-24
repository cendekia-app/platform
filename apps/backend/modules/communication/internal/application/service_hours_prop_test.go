package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// AC-007 of spec 0037: whatever the hours, the next opening is open, not in the past and within eight days.
func TestNextOpeningIsOpen(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		h := d.Hours{Zone: time.FixedZone("WIB", 7*3600)}
		h.Days = rapid.SliceOfNDistinct(rapid.Int32Range(1, 7), 1, 7, rapid.ID[int32]).Draw(t, "days")
		h.Open = rapid.IntRange(0, 23*60).Draw(t, "open")
		h.Close = rapid.IntRange(h.Open+1, 24*60-1).Draw(t, "close")
		at := time.Unix(rapid.Int64Range(1_700_000_000, 1_900_000_000).Draw(t, "at"), 0)
		next, err := h.Next(at)
		if err != nil || next.Before(at) || next.Sub(at) > 8*24*time.Hour {
			t.Fatalf("%v after %v, %v", next, at, err)
		}
		if again, err := h.Next(next); err != nil || !again.Equal(next) {
			t.Fatalf("the opening %v is not open: %v, %v", next, again, err)
		}
	})
}
