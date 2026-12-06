package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const modulePath = "github.com/cendekia-app/platform/apps/backend"

// modulesDir is the folder under the backend root that holds every module.
const modulesDir = "modules"

// rootFiles may sit next to module.go in a module folder: the public contract
// and events, the generated OpenAPI document and a README.
var rootFiles = []string{"module.go", "contract.go", "events.go", "openapi.yaml", "README.md"}

// reserved names clash with the Go standard library or Go keywords.
var reserved = []string{
	"sync", "log", "http", "time", "errors", "context", "io", "os", "sort", "strings",
	"testing", "fmt", "net", "math", "switch", "type", "func", "map", "chan", "select",
	"import", "class", "default",
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// Check returns every rule violation found under the backend root.
func Check(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, modulesDir))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", modulesDir, err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	var problems []string
	for _, name := range names {
		p, err := checkModule(root, name, names)
		if err != nil {
			return nil, err
		}
		problems = append(problems, p...)
	}
	p, err := checkFileNames(root)
	if err != nil {
		return nil, err
	}
	return append(problems, p...), nil
}

func checkModule(root, name string, all []string) ([]string, error) {
	dir := filepath.Join(root, modulesDir, name)
	where := modulesDir + "/" + name
	var problems []string
	add := func(msgs ...string) {
		for _, m := range msgs {
			problems = append(problems, where+": "+m)
		}
	}

	if !nameRe.MatchString(name) {
		add("module name must be one lowercase word")
	}
	if slices.Contains(reserved, name) {
		add(fmt.Sprintf("module name %q clashes with the Go standard library or a keyword", name))
	}
	for _, check := range []func(string) ([]string, error){
		checkShape,
		func(d string) ([]string, error) { return checkMigrations(filepath.Join(d, "migrations")) },
		func(d string) ([]string, error) { return checkImports(d, name) },
		func(d string) ([]string, error) { return checkSQL(d, name, all) },
	} {
		p, err := check(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		add(p...)
	}
	return problems, nil
}

// checkShape enforces the module layout:
//
//	module.go contract.go events.go openapi.yaml migrations/
//	internal/{domain,application,adapters/{http,postgres,messaging}}
func checkShape(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read module: %w", err)
	}
	var problems []string
	hasModule := false
	for _, e := range entries {
		n := e.Name()
		switch {
		case e.IsDir() && (n == "internal" || n == "migrations"):
		case e.IsDir():
			problems = append(problems, fmt.Sprintf("unexpected folder %q (private code goes in internal/)", n))
		case n == "module.go":
			hasModule = true
		case strings.HasSuffix(n, "_test.go") || slices.Contains(rootFiles, n):
		default:
			problems = append(problems, fmt.Sprintf("unexpected file %q in module root (allowed: %s)", n, strings.Join(rootFiles, ", ")))
		}
	}
	if !hasModule {
		problems = append(problems, "missing module.go")
	}
	for _, level := range []struct {
		path    string
		allowed []string
	}{
		{"internal", []string{"domain", "application", "adapters"}},
		{"internal/adapters", []string{"http", "postgres", "messaging"}},
	} {
		p, err := onlyFolders(filepath.Join(dir, level.path), level.path, level.allowed)
		if err != nil {
			return nil, err
		}
		problems = append(problems, p...)
	}
	return problems, nil
}

// onlyFolders reports anything in dir that is not one of the allowed folders.
func onlyFolders(dir, rel string, allowed []string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	var problems []string
	for _, e := range entries {
		if !e.IsDir() || !slices.Contains(allowed, e.Name()) {
			problems = append(problems, fmt.Sprintf("%s/%s: %s holds only %s", rel, e.Name(), rel, strings.Join(allowed, ", ")))
		}
	}
	return problems, nil
}

// checkFileNames rejects a Go file named after its own folder (ledger/ledger.go)
// or, inside a module, after the module (audit/internal/application/audit.go):
// the folders already say both, so a file is named for what it holds.
func checkFileNames(root string) ([]string, error) {
	var problems []string
	for _, top := range []string{"kernel", "engines", modulesDir} {
		dir := filepath.Join(root, top)
		// dir is one of the backend's own top-level folders, under the root given on the command line.
		if _, err := os.Stat(dir); os.IsNotExist(err) { //nolint:gosec // see above
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error { //nolint:gosec // see above
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			base := strings.TrimSuffix(d.Name(), ".go")
			for _, suffix := range []string{"_test", "_prop", "_integration"} {
				base = strings.TrimSuffix(base, suffix)
			}
			rel, _ := filepath.Rel(root, path)
			parts := strings.Split(filepath.ToSlash(rel), "/")
			inModule := parts[0] == modulesDir && len(parts) > 2
			if base == filepath.Base(filepath.Dir(path)) || (inModule && base == parts[1]) {
				problems = append(problems, fmt.Sprintf("%s: name the file for what it holds, not after its folder", filepath.ToSlash(rel)))
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", dir, err)
		}
	}
	return problems, nil
}

func checkMigrations(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var problems []string
	fileRe := regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)
	for _, e := range entries {
		if !fileRe.MatchString(e.Name()) {
			problems = append(problems, fmt.Sprintf("migration %q must be named NNNN_description.sql", e.Name()))
			continue
		}
		ok, err := hasGooseUp(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if !ok {
			problems = append(problems, fmt.Sprintf("migration %q has no -- +goose Up", e.Name()))
		}
	}
	return problems, nil
}

func hasGooseUp(path string) (bool, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from a directory listing of the repo
	if err != nil {
		return false, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "-- +goose Up" {
			return true, nil
		}
	}
	if err := sc.Err(); err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	return false, nil
}
