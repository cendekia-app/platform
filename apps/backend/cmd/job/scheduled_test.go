package main

import (
	"log/slog"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"

	"go.uber.org/fx"
)

func TestMigrateWires(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := fx.ValidateApp(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.All, app.Migrate); err != nil {
		t.Fatal(err)
	}
}

func TestScheduledUnknownName(t *testing.T) {
	t.Parallel()
	if _, err := scheduled("nope"); err == nil {
		t.Fatal("want error for unknown job")
	}
}

func TestThreeScheduledJobs(t *testing.T) {
	t.Parallel()
	// Cloud Scheduler's free tier is three jobs per billing account.
	if len(jobs) != 3 {
		t.Fatalf("got %d jobs, want 3", len(jobs))
	}
}
