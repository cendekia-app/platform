package domain

import (
	"math/bits"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Who a part of the profit is for.
const (
	BySavings   = "savings"
	ByPurchases = "purchases"
	ToFund      = "fund"
)

type (
	// Part is one line of the division the members' meeting decided, in tenths of a percent.
	Part struct {
		Kind, Name string
		Permille   int32
		Amount     value.Rupiah
	}
	// Base is what a member's share goes by: savings on 31 December, and purchases of the year (BR-005).
	Base struct {
		Member             value.ID
		Savings, Purchases value.Rupiah
	}
	// Share is what one member gets.
	Share struct {
		Member                     value.ID
		FromSavings, FromPurchases value.Rupiah
	}
	// Division is the profit of a year with who gets it.
	Division struct {
		Version    int32
		Year       int32
		Amount     value.Rupiah
		Parts      []Part
		Shares     []Share
		PreparedBy value.ID
		PreparedAt time.Time
		MeetingOn  *value.Date
		ApprovedBy *value.ID
		ApprovedAt *time.Time
	}
)

func (s Share) Total() value.Rupiah { return s.FromSavings + s.FromPurchases }

// CheckParts refuses parts that do not add up to 100 percent, or name something twice.
func CheckParts(parts []Part) error {
	var sum int32
	seen := map[string]bool{}
	for _, p := range parts {
		sum += p.Permille
		key := p.Kind
		if p.Kind == ToFund {
			key += p.Name
		}
		if seen[key] {
			return &FieldError{Field: "body.parts", Message: "Bagian yang sama tertulis dua kali"}
		}
		seen[key] = true
	}
	if sum != 1000 {
		return &FieldError{Field: "body.parts", Message: "Jumlah semua bagian harus 100 persen"}
	}
	return nil
}

// Divide gives out the whole amount. It answers ErrNobody when a part for members has nobody to go to (FR-018).
func Divide(amount value.Rupiah, parts []Part, bases []Base) ([]Part, []Share, error) {
	weights := make([]value.Rupiah, len(parts))
	for i, p := range parts {
		weights[i] = value.Rupiah(p.Permille)
	}
	out := slices.Clone(parts)
	sums, err := Split(amount, weights)
	if err != nil {
		return nil, nil, err
	}
	shares := make([]Share, len(bases))
	for i, b := range bases {
		shares[i].Member = b.Member
	}
	for i, sum := range sums {
		out[i].Amount = sum
		if out[i].Kind == ToFund || sum == 0 {
			continue
		}
		each := make([]value.Rupiah, len(bases))
		for j, b := range bases {
			each[j] = b.Savings
			if out[i].Kind == ByPurchases {
				each[j] = b.Purchases
			}
		}
		given, err := Split(sum, each)
		if err != nil {
			return nil, nil, err
		}
		for j, x := range given {
			if out[i].Kind == ByPurchases {
				shares[j].FromPurchases = x
			} else {
				shares[j].FromSavings = x
			}
		}
	}
	return out, slices.DeleteFunc(shares, func(s Share) bool { return s.Total() == 0 }), nil
}

// Split gives out a total by weight, to the last rupiah. What rounding leaves goes to the largest remainders, and to the first of
// them when they are alike (BR-006). It answers ErrNobody when nothing has weight.
func Split(total value.Rupiah, weights []value.Rupiah) ([]value.Rupiah, error) {
	var sum uint64
	for _, w := range weights {
		sum += uint64(max(w, 0)) //nolint:gosec // not negative
	}
	if sum == 0 {
		return nil, ErrNobody
	}
	out, rest := make([]value.Rupiah, len(weights)), make([]uint64, len(weights))
	left := total
	order := make([]int, len(weights))
	for i, w := range weights {
		order[i] = i
		high, low := bits.Mul64(uint64(total), uint64(max(w, 0))) //nolint:gosec // not negative
		q, r := bits.Div64(high, low, sum)
		out[i], rest[i] = value.Rupiah(q), r //nolint:gosec // at most total
		left -= out[i]
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case rest[a] > rest[b]:
			return -1
		case rest[a] < rest[b]:
			return 1
		}
		return 0
	})
	for _, i := range order[:left] {
		out[i]++
	}
	return out, nil
}

// proportion is sum*part/whole, rounded down. part is at most whole or sum is small, so the result fits.
func proportion(sum value.Rupiah, part, whole int64) value.Rupiah {
	high, low := bits.Mul64(uint64(sum), uint64(part)) //nolint:gosec // neither is negative
	q, _ := bits.Div64(high, low, uint64(whole))       //nolint:gosec // whole is positive
	return value.Rupiah(q)                             //nolint:gosec // a price, far below the limit
}
