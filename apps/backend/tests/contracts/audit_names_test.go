package contracts

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	recordedField = regexp.MustCompile(`Field:\s*"([^"]+)",\s*(?:Old|New):`)
	fieldWords    = regexp.MustCompile(`(?s)const fields: Words = \{(.*?)\n\};`)
	namedField    = regexp.MustCompile(`(?m)^\s+"?(\w+)"?: m\.`)
)

// The activity log shows a field it has no name for as its code. Every field a module records by a literal name has one in
// packages/i18n/src/audit.ts; a name built while running is for the live journey of the log (zz-audit) to catch.
func TestAuditedFieldsHaveNames(t *testing.T) {
	source, err := os.ReadFile("../../../../packages/i18n/src/audit.ts")
	if err != nil {
		t.Fatal(err)
	}
	block := fieldWords.FindSubmatch(source)
	if block == nil {
		t.Fatal("audit.ts holds no list of field names")
	}
	matches := namedField.FindAllSubmatch(block[1], -1)
	named := make([]string, 0, len(matches))
	for _, m := range matches {
		named = append(named, string(m[1]))
	}
	found := 0
	err = filepath.WalkDir("../../modules", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		code, err := os.ReadFile(path) //nolint:gosec // a file of this repository
		if err != nil {
			return err
		}
		for _, m := range recordedField.FindAllSubmatch(code, -1) {
			found++
			field := string(m[1])
			if !slices.ContainsFunc(strings.Split(field, "."), func(part string) bool { return slices.Contains(named, part) }) {
				t.Errorf("%s records %q, which has no name in packages/i18n/src/audit.ts", filepath.ToSlash(path), field)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 50 {
		t.Fatalf("found %d recorded fields; the pattern no longer matches how modules write them", found)
	}
}
