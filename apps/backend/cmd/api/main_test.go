package main

import (
	"bytes"
	"log/slog"
	"strings"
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

func TestBalancerWarning(t *testing.T) {
	for _, tc := range []struct {
		service, ip string
		want        int
	}{
		{"", "", 0}, {"api", "", 1}, {"api", "192.0.2.1", 0},
	} {
		var out bytes.Buffer
		warnBalancer(config.Config{CloudRunService: tc.service, CloudRunBalancerIP: tc.ip}, slog.New(slog.NewTextHandler(&out, nil)))
		if strings.Count(out.String(), "level=WARN") != tc.want || strings.Count(out.String(), "CLOUD_RUN_BALANCER_IP") != tc.want {
			t.Fatalf("service %q, IP %q: %s", tc.service, tc.ip, out.String())
		}
	}
}
