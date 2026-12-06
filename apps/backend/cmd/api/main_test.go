package main

import (
	"log/slog"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// TestEveryCommandWires proves the dependency graph of each api command is
// complete (no missing or duplicate providers) without running anything.
func TestEveryCommandWires(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	k := app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler))
	for name, cmd := range map[string]fx.Option{"serve": app.Serve, "openapi": app.OpenAPI(t.TempDir())} {
		if err := fx.ValidateApp(k, modules.All, cmd); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
