package flag

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// A flag a module checks but the catalogue omits can only be switched on by SQL.
func TestDefaultDefinitionsCoverEveryCheckedFlag(t *testing.T) {
	catalogue, err := NewCatalogue(DefaultDefinitions()...)
	if err != nil {
		t.Fatal(err)
	}
	checked := regexp.MustCompile(`(?:\benabled|\.Enabled)\(ctx, "([a-z]+\.[a-z0-9_]+)"`)
	modules := os.DirFS("../../modules")
	seen := map[string]bool{}
	if err := fs.WalkDir(modules, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		source, err := fs.ReadFile(modules, path)
		for _, m := range checked.FindAllSubmatch(source, -1) {
			seen[string(m[1])] = true
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(seen) == 0 {
		t.Fatal("found no flag checks")
	}
	for key := range seen {
		if _, ok := catalogue.Lookup(key); !ok {
			t.Errorf("%s is checked but not declared", key)
		}
	}
}
