package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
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

func TestIdentifierPurgeGate(t *testing.T) {
	errNotBuilt := errors.New("purge failed")
	for _, flag := range []string{"unset", "false", "true"} {
		t.Run(flag, func(t *testing.T) {
			t.Setenv("PEOPLE_IDENTIFIER_PURGE_ENABLED", flag)
			if flag == "unset" {
				if err := os.Unsetenv("PEOPLE_IDENTIFIER_PURGE_ENABLED"); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			var logs bytes.Buffer
			log := slog.New(slog.NewTextHandler(&logs, nil))
			calls := 0
			err = purgeIdentifiers(t.Context(), cfg, log, func(context.Context, string) error {
				calls++
				return errNotBuilt
			})
			if flag == "true" {
				if calls != 1 || !errors.Is(err, errNotBuilt) || logs.Len() != 0 {
					t.Fatalf("enabled: calls=%d err=%v logs=%s", calls, err, logs.String())
				}
			} else if calls != 0 || err != nil || strings.Count(logs.String(), "identifier purge disabled") != 1 {
				t.Fatalf("disabled: calls=%d err=%v logs=%s", calls, err, logs.String())
			}
		})
	}
}
