//go:build integration

package integration

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// TestMigrateAsManagedOwner runs every module's migrations as a role shaped like Neon's project owner: it can create
// roles and databases and bypass row-level security, but it is not a superuser and starts with no other roles. The
// shared test server migrates as a superuser, which hides grants a managed database refuses (ALTER FUNCTION ... OWNER
// TO needs SET on the new owner and CREATE on its schema). It uses its own server so no role exists beforehand.
func TestMigrateAsManagedOwner(t *testing.T) {
	ctx := t.Context()
	pg, err := postgres.Run(ctx, testpg.Image,
		postgres.WithDatabase("postgres"), postgres.WithUsername("admin"), postgres.WithPassword("admin"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(60*time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(pg) })
	adminURL, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(context.WithoutCancel(ctx)) }()
	for _, q := range []string{
		"CREATE ROLE managed_owner LOGIN PASSWORD 'managed_owner' CREATEROLE CREATEDB BYPASSRLS",
		"CREATE DATABASE cendekia OWNER managed_owner",
	} {
		if _, err := admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	host, err := pg.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := pg.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	url := "postgres://managed_owner:managed_owner@" + host + ":" + port.Port() + "/cendekia?sslmode=disable"

	cfg := config.Config{Env: config.Local, Version: "test", DatabaseURL: url, DBMaxConns: 1}
	if err := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), modules.All, app.Migrate).Err(); err != nil {
		t.Fatalf("migrate as a non-superuser owner: %v", err)
	}
}
