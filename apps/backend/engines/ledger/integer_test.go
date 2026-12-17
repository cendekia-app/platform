package ledger_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestAmountsAreIntegersEverywhere is AC-025 (BR-002): no floating point or
// arbitrary-precision type appears in the engine's source, its migration or the
// finance API that carries its amounts.
func TestAmountsAreIntegersEverywhere(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var sources []string
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			sources = append(sources, f)
		}
	}
	sources = append(sources,
		filepath.Join("..", "..", "modules", "finance", "migrations", "0007_ledger.sql"),
		filepath.Join("..", "..", "modules", "finance", "openapi.yaml"))
	forbidden := regexp.MustCompile(`(?i)\b(float32|float64|numeric|real|double precision)\b|type:\s*number\b`)
	for _, f := range sources {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := forbidden.FindString(line); m != "" {
				t.Errorf("%s:%d uses %q; amounts are value.Rupiah or bigint only", f, i+1, m)
			}
		}
	}
}
