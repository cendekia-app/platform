package modules

import (
	"log/slog"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

// TestEachModuleBootsAlone proves every module wires with only the kernel and
// the modules its manifest requires. A module that quietly leans on another
// fails here, which keeps each one ready to run as its own service.
func TestEachModuleBootsAlone(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]app.Unit, len(Catalog))
	for _, u := range Catalog {
		if _, dup := byName[u.Manifest.Name]; dup {
			t.Fatalf("module %q is listed twice", u.Manifest.Name)
		}
		byName[u.Manifest.Name] = u
	}
	for _, u := range Catalog {
		t.Run(u.Manifest.Name, func(t *testing.T) {
			t.Parallel()
			opts := []fx.Option{app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), fx.NopLogger}
			for name := range closure(t, byName, u.Manifest.Name, map[string]bool{}) {
				opts = append(opts, byName[name])
			}
			// Serving is built for real (constructors run; pools connect lazily, so
			// no database is needed). Migrating is only validated: it runs at build.
			if err := fx.New(append(opts, app.Serve)...).Err(); err != nil {
				t.Fatalf("serve needs a module its manifest does not require: %v", err)
			}
			if err := fx.ValidateApp(append(opts, app.Migrate)...); err != nil {
				t.Fatalf("migrate needs a module its manifest does not require: %v", err)
			}
		})
	}
}

// closure returns name and every module it requires, transitively.
func closure(t *testing.T, byName map[string]app.Unit, name string, seen map[string]bool) map[string]bool {
	t.Helper()
	if seen[name] {
		return seen
	}
	u, ok := byName[name]
	if !ok {
		t.Fatalf("a manifest requires %q, which is not in the catalog", name)
	}
	seen[name] = true
	for _, r := range u.Manifest.Requires {
		closure(t, byName, r, seen)
	}
	return seen
}

func TestKindsAreKnown(t *testing.T) {
	t.Parallel()
	for _, u := range Catalog {
		switch u.Manifest.Kind {
		case app.Platform, app.Foundation, app.Daily, app.Pack:
		default:
			t.Errorf("%s: unknown kind %q", u.Manifest.Name, u.Manifest.Kind)
		}
	}
}
