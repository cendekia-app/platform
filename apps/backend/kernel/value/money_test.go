package value_test

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestRupiahString(t *testing.T) {
	t.Parallel()
	cases := map[value.Rupiah]string{
		0:       "Rp 0",
		500:     "Rp 500",
		1000:    "Rp 1.000",
		1250000: "Rp 1.250.000",
		-25000:  "-Rp 25.000",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("Rupiah(%d).String() = %q, want %q", in, got, want)
		}
	}
}

func TestRupiahPositive(t *testing.T) {
	t.Parallel()
	if err := value.Rupiah(1).Positive(); err != nil {
		t.Fatalf("1 should be positive: %v", err)
	}
	if err := value.Rupiah(0).Positive(); err == nil {
		t.Fatal("0 should not be positive")
	}
}

var rupiahFormat = regexp.MustCompile(`^-?Rp \d{1,3}(\.\d{3})*$`)

// TestRupiahStringRoundTrips: every int64 formats as Rp with dot-grouped
// thousands, and removing the formatting gives the number back.
func TestRupiahStringRoundTrips(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.OneOf(rapid.Int64(), rapid.SampledFrom([]int64{0, math.MinInt64, math.MaxInt64})).Draw(t, "n")
		s := value.Rupiah(n).String()
		if !rupiahFormat.MatchString(s) {
			t.Fatalf("%d formats as %q", n, s)
		}
		back, err := strconv.ParseInt(strings.NewReplacer("Rp ", "", ".", "").Replace(s), 10, 64)
		if err != nil || back != n {
			t.Fatalf("%q parses back as %d (%v), want %d", s, back, err, n)
		}
	})
}
