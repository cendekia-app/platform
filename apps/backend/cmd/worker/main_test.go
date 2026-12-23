package main

import (
	"log/slog"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

// TestWorkWires proves the dependency graph of the real worker is complete.
func TestWorkWires(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := fx.ValidateApp(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), work(cfg)); err != nil {
		t.Fatal(err)
	}
}
