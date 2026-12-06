package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// checkImports enforces the boundaries a module's Go code must keep: another
// module only through its root package (contract.go, events.go), never an
// outside-system adapter, and the dependency direction inside internal/.
func checkImports(dir, name string) ([]string, error) {
	var problems []string
	self := modulePath + "/" + modulesDir + "/" + name
	fset := token.NewFileSet()
	// dir comes from listing the repository's own module folders.
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error { //nolint:gosec // see above
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		for _, imp := range f.Imports {
			ip, _ := strconv.Unquote(imp.Path.Value)
			msg := crossModuleProblem(self, ip)
			if msg == "" {
				msg = layerProblem(self, rel, ip)
			}
			if msg != "" {
				problems = append(problems, fmt.Sprintf("%s imports %s: %s", rel, ip, msg))
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}
	return problems, nil
}

func crossModuleProblem(self, ip string) string {
	if !strings.HasPrefix(ip, modulePath+"/") || ip == self || strings.HasPrefix(ip, self+"/") {
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(ip, modulePath+"/"), "/")
	switch {
	case parts[0] == "adapters":
		return "modules depend on ports they declare; cmd/ wires outside-system adapters"
	case parts[0] == modulesDir && len(parts) == 1:
		return "a module never imports the catalog"
	case parts[0] == modulesDir && len(parts) > 2:
		return "another module is reached only through its contract.go and events.go"
	}
	return ""
}

// layerProblem enforces the dependency direction inside a module:
//
//	adapters/{http,postgres,messaging}  →  application  →  domain
//
// domain is plain Go; application never touches HTTP or the database; an
// adapter never imports another adapter.
func layerProblem(self, rel, ip string) string {
	own := func(layer string) bool {
		return ip == self+"/internal/"+layer || strings.HasPrefix(ip, self+"/internal/"+layer+"/")
	}
	switch {
	case strings.HasPrefix(rel, "internal/domain/"):
		pure := isStdlib(ip) || ip == modulePath+"/kernel/value" || strings.HasPrefix(ip, modulePath+"/engines/")
		if !pure && !own("domain") {
			return "domain imports only the standard library, kernel/value and engines"
		}
	case strings.HasPrefix(rel, "internal/application/"):
		if own("adapters") {
			return "application declares ports; module.go binds the adapters to them"
		}
		for _, banned := range []string{"github.com/jackc/pgx", "github.com/danielgtaylor/huma", "net/http"} {
			if ip == banned || strings.HasPrefix(ip, banned+"/") {
				return "application never imports HTTP or the database driver"
			}
		}
	case strings.HasPrefix(rel, "internal/adapters/"):
		mine := strings.SplitN(strings.TrimPrefix(rel, "internal/adapters/"), "/", 2)[0]
		if own("adapters") && !own("adapters/"+mine) {
			return "adapters never import each other; they meet in application's ports"
		}
	}
	return ""
}

// isStdlib reports whether ip is a standard library package: its first
// element has no dot.
func isStdlib(ip string) bool {
	first, _, _ := strings.Cut(ip, "/")
	return !strings.Contains(first, ".")
}
