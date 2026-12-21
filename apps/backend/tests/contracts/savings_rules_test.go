package contracts

import (
	"os"
	"regexp"
	"testing"
)

// AC-027 covers the published operations and the vocabulary available to callers.
// Check identifiers only, so explanatory prose can still describe the prohibition.
func TestSavingsVocabulary(t *testing.T) {
	forbidden := regexp.MustCompile("(?i)interest|profit[._ -]?shar|fee|loan|bunga|bagi[._ -]?hasil|biaya[._ -]?admin|pinjaman")
	for path, pattern := range map[string]string{
		"../../modules/finance/openapi.yaml": `(?m)^ *(?:/|operationId:).*\S`,
		"../../modules/finance/module.go":    `"finance\.[a-z0-9_]+"`,
		"../../modules/setting/openapi.yaml": `finance\.[a-z0-9_]+`,
		"../../engines/ledger/contract.go":   `(?:Kind|Source)\s*=\s*"[^"]+"`,
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		names := regexp.MustCompile(pattern).FindAll(data, -1)
		if len(names) == 0 {
			t.Errorf("%s: no identifiers checked", path)
		}
		for _, name := range names {
			if forbidden.Match(name) {
				t.Errorf("%s: prohibited savings identifier %s", path, name)
			}
		}
	}
}
