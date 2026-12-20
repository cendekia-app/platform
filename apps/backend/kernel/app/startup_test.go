package app_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestNonlocalStartup(t *testing.T) {
	t.Parallel()
	for _, env := range []string{"", config.Development, config.Staging, config.Production} {
		for _, tc := range []struct{ key, want string }{{"", "CLERK_SECRET_KEY"}, {"   ", "CLERK_SECRET_KEY"}, {"configured", "tenancy.Directory"}} {
			_, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: env, ClerkSecretKey: tc.key}})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s: expected %s, got %v", env, tc.want, err)
			}
		}
	}
	if _, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Local}}); err != nil {
		t.Fatal(err)
	}
}

type startupDirectory struct{}

func (startupDirectory) Bindings(context.Context) (map[value.ID]value.ID, error) {
	return nil, nil
}

func TestHostedStartupWithDirectory(t *testing.T) {
	t.Parallel()
	_, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Config: config.Config{Env: config.Staging, ClerkSecretKey: "configured"}, Directory: startupDirectory{}, Guard: startupGuard{}})
	if err != nil {
		t.Fatal(err)
	}
}

type startupGuard struct{}

func (startupGuard) Check(context.Context, string, bool) error { return nil }
