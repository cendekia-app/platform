package value_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestNewIDIsVersion7AndOrdered(t *testing.T) {
	t.Parallel()
	a, b := value.NewID(), value.NewID()
	if a.Version() != 7 {
		t.Fatalf("want UUIDv7, got v%d", a.Version())
	}
	if a.String() >= b.String() {
		t.Fatalf("ids should be time ordered: %s >= %s", a, b)
	}
}

// FuzzParseID: any accepted text round-trips through the canonical form.
func FuzzParseID(f *testing.F) {
	f.Add(value.NewID().String())
	f.Add("not-a-uuid")
	f.Add("{0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69}")
	f.Fuzz(func(t *testing.T, s string) {
		id, err := value.ParseID(s)
		if err != nil {
			return
		}
		again, err := value.ParseID(id.String())
		if err != nil || again != id {
			t.Fatalf("%q → %s → %v (%v)", s, id, again, err)
		}
	})
}
