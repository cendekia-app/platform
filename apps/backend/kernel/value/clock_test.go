package value_test

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFixedClock(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 7, 13, 7, 0, 0, 0, time.UTC)
	if got := (value.FixedClock{T: at}).Now(); !got.Equal(at) {
		t.Fatalf("got %v, want %v", got, at)
	}
}
