package domain

import (
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrStreamCount means the safe holds fee or contribution money that the count left out.
var ErrStreamCount = errors.New("stream-count-required")

// StreamClose is the safe's school fees or contributions at one count. They
// share the safe with savings, never an amount.
type StreamClose struct {
	Stream                     string
	Opening, Expected, Counted value.Rupiah
}

// Difference is counted minus expected: negative is a shortage.
func (s StreamClose) Difference() value.Rupiah { return s.Counted - s.Expected }

// StreamCount is what the treasurer counted of one stream.
type StreamCount struct {
	Stream string
	Amount value.Rupiah
}

// MatchStreams puts each count beside its stream. Every stream the safe has
// held needs one, even when the count is zero; money of a stream the ledger
// does not know yet is a surplus.
func MatchStreams(held []StreamClose, counts []StreamCount) ([]StreamClose, error) {
	out := slices.Clone(held)
	seen := map[string]bool{}
	for _, c := range counts {
		if seen[c.Stream] || c.Amount < 0 || c.Amount > MaxCash {
			return nil, ErrCashInvalid
		}
		seen[c.Stream] = true
		at := slices.IndexFunc(out, func(s StreamClose) bool { return s.Stream == c.Stream })
		if at < 0 {
			out = append(out, StreamClose{Stream: c.Stream, Counted: c.Amount})
			continue
		}
		out[at].Counted = c.Amount
	}
	for _, s := range held {
		if !seen[s.Stream] {
			return nil, ErrStreamCount
		}
	}
	return out, nil
}
