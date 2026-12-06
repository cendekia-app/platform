package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// qualifiedRe finds schema-qualified names such as finance.savings_entry.
var qualifiedRe = regexp.MustCompile(`(?i)\b([a-z_][a-z0-9_]*)\s*\.\s*"?[a-z_]`)

// checkSQL rejects SQL in a module that names another module's schema: each
// module owns its tables, so a join or foreign key across schemas would tie
// two modules to one database. The kernel's tenancy functions are shared.
func checkSQL(dir, name string, all []string) ([]string, error) {
	others := map[string]bool{}
	for _, m := range all {
		if m != name {
			others[m] = true
		}
	}
	var problems []string
	// dir comes from listing the repository's own module folders.
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error { //nolint:gosec // see above
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return err
		}
		body, err := os.ReadFile(path) //nolint:gosec // see above
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		rel, _ := filepath.Rel(dir, path)
		for i, line := range strings.Split(string(body), "\n") {
			code, _, _ := strings.Cut(line, "--")
			for _, m := range qualifiedRe.FindAllStringSubmatch(code, -1) {
				if others[strings.ToLower(m[1])] {
					problems = append(problems, fmt.Sprintf("%s:%d names schema %q: modules share data through contracts and events, never SQL", filepath.ToSlash(rel), i+1, m[1]))
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}
	return problems, nil
}
