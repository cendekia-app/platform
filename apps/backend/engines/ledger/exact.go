package ledger

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// MaxExact is the largest rupiah balance that survives a JSON round trip in a browser.
const MaxExact value.Rupiah = 1<<53 - 1

// ExactSum rejects unsafe inputs before adding, so even corrupt stored amounts cannot wrap.
func ExactSum(a, b value.Rupiah) (value.Rupiah, error) {
	if a < -MaxExact || a > MaxExact || b < -MaxExact || b > MaxExact || a+b < -MaxExact || a+b > MaxExact {
		return 0, ErrAmountOutOfRange
	}
	return a + b, nil
}
