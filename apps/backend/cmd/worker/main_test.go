package main

import (
	"log/slog"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

func TestWorkWires(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := fx.ValidateApp(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.All, app.Work); err != nil {
		t.Fatal(err)
	}
}
