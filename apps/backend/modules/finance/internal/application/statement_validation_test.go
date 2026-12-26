package application

import (
	"errors"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestStatementEvidence(t *testing.T) {
	today, _ := value.ParseDate("2026-12-10")
	good := FeeStatementCredit{"4821", "2026-12-10", "X-21", 1}
	for _, bad := range []FeeStatementCredit{
		{"8421", good.ReceivedOn, good.Reference, 1},
		{"4821", "2026-12-11", good.Reference, 1},
		{"4821", "2026-02-30", good.Reference, 1},
		{"4821", good.ReceivedOn, "=123", 1},
		{"4821", good.ReceivedOn, "ABC", 1},
		{"4821", good.ReceivedOn, "TRF 100", 1},
		{"4821", good.ReceivedOn, strings.Repeat("T", 65), 1},
	} {
		in := FeeStatementImport{Lines: []FeeStatementCredit{good, bad}}
		if !errors.Is(in.Validate("4821", today), FeeStatementInvalid) {
			t.Fatal("accepted an invalid second credit")
		}
	}
	rapid.Check(t, func(t *rapid.T) {
		line := good
		line.Amount = value.Rupiah(rapid.Int64Range(-1, 100000001).Draw(t, "amount"))
		n := rapid.IntRange(0, 201).Draw(t, "count")
		in := FeeStatementImport{Lines: make([]FeeStatementCredit, n)}
		for i := range in.Lines {
			in.Lines[i] = line
		}
		if (in.Validate("4821", today) == nil) != (n > 0 && n <= 200 && line.Amount >= 1 && line.Amount <= 100000000) {
			t.Fatal("credit limits")
		}
	})
}
