package value

import (
	"errors"
	"strconv"
	"strings"
)

// Rupiah is an amount of Indonesian rupiah stored as a whole number. Rupiah has
// no minor unit in practice, so there is never a fractional amount.
type Rupiah int64

// ErrNegativeAmount is returned when an amount that must be positive is not.
var ErrNegativeAmount = errors.New("value: amount must be greater than zero")

// Positive returns ErrNegativeAmount unless r > 0.
func (r Rupiah) Positive() error {
	if r <= 0 {
		return ErrNegativeAmount
	}
	return nil
}

// String formats the amount the Indonesian way, for example "Rp 1.250.000".
func (r Rupiah) String() string {
	sign := ""
	// Negate in uint64: -math.MinInt64 does not fit in int64.
	n := uint64(r) //nolint:gosec // reinterpreted on purpose; the sign is handled below.
	if r < 0 {
		sign = "-"
		n = -n
	}
	digits := strconv.FormatUint(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	return sign + "Rp " + b.String()
}
