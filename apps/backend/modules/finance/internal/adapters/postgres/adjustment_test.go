package postgres

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCorrectionNet(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		old := value.Rupiah(rapid.Int64Range(1, 1_000_000_000).Draw(t, "original"))
		next := value.Rupiah(rapid.Int64Range(0, 1_000_000_000).Draw(t, "replacement"))
		line := correctionLine{Status: "credited", AccountStatus: "active", Amount: old}
		var amount *value.Rupiah
		if next > 0 {
			amount = &next
		}
		target, delta, err := line.adjustment(amount)
		if (err != nil) != (next == old) || err == nil && (old+delta != next || target != next) {
			t.Fatalf("target %d, delta %d, error %v", target, delta, err)
		}
		line.AccountStatus = "frozen"
		if _, _, err = line.adjustment(amount); (err != nil) != (next <= old) {
			t.Fatalf("frozen %v", err)
		}
	})
}
