//go:build integration || e2e

package testpg

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

// Migrate gives the database at ownerURL, made by NewDatabase, the schema
// `api migrate` builds for modules. The migrations run once per package into a
// template database, and each test gets a copy of it. A database a test has
// already touched is migrated in place, so a test of an upgrade still runs the
// real migrations over its rows.
func (s *Server) Migrate(t testing.TB, ownerURL string, modules ...fx.Option) {
	t.Helper()
	ctx := t.Context()
	found, ok := s.databases.Load(ownerURL)
	if !ok {
		t.Fatal("testpg: Migrate needs the OwnerURL of a database from NewDatabase")
	}
	d := found.(*Database)
	untouched, err := d.untouched(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !untouched {
		if err := applyMigrations(ctx, d.OwnerURL, modules); err != nil {
			t.Fatal(err)
		}
		return
	}
	template, err := s.template(modules)
	if err != nil {
		t.Fatal(err)
	}
	name := pgx.Identifier{d.Name}.Sanitize()
	// DROP and CREATE DATABASE cannot run in one implicit transaction.
	for _, q := range []string{"DROP DATABASE " + name, "CREATE DATABASE " + name + " TEMPLATE " + pgx.Identifier{template}.Sanitize()} {
		if _, err := s.admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
}

// untouched reports whether nothing has used d yet: no connection from its
// owner pool, no schema and no database setting or comment that a copy would lose.
func (d *Database) untouched(ctx context.Context) (bool, error) {
	if d.Owner.Stat().NewConnsCount() > 0 {
		return false, nil
	}
	conn, err := pgx.Connect(ctx, d.OwnerURL)
	if err != nil {
		return false, fmt.Errorf("testpg: inspect %s: %w", d.Name, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var ok bool
	err = conn.QueryRow(ctx, `SELECT NOT EXISTS (SELECT FROM pg_namespace WHERE nspname NOT LIKE 'pg\_%' AND nspname NOT IN ('information_schema','public'))
 AND NOT EXISTS (SELECT FROM pg_class WHERE relnamespace='public'::regnamespace)
 AND NOT EXISTS (SELECT FROM pg_db_role_setting s JOIN pg_database b ON b.oid=s.setdatabase WHERE b.datname=current_database())
 AND NOT EXISTS (SELECT FROM pg_database WHERE datname=current_database() AND shobj_description(oid,'pg_database') IS NOT NULL)
 AND NOT EXISTS (SELECT FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid())`).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("testpg: inspect %s: %w", d.Name, err)
	}
	return ok, nil
}

// template returns the database holding the migrated schema of modules,
// building it the first time that set of migrations is asked for.
func (s *Server) template(modules []fx.Option) (string, error) {
	key, err := migrationsKey(modules)
	if err != nil {
		return "", err
	}
	build, _ := s.templates.LoadOrStore(key, sync.OnceValues(func() (string, error) {
		// The template outlives the test that builds it, so it has its own context.
		ctx := context.Background()
		name := "template_" + key
		if _, err := s.admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
			return "", fmt.Errorf("testpg: create template: %w", err)
		}
		return name, applyMigrations(ctx, s.url("owner", "owner", name), modules)
	}))
	return build.(func() (string, error))()
}

// migrationsKey digests every migration of modules, so two module sets share a
// template exactly when they build the same schema.
func migrationsKey(modules []fx.Option) (string, error) {
	var all []app.Migration
	collect := fx.Invoke(func(in app.MigrationsIn) { all = slices.Clone(in.All) })
	if err := newApp(context.Background(), "", modules, collect).Err(); err != nil {
		return "", fmt.Errorf("testpg: collect migrations: %w", err)
	}
	slices.SortFunc(all, func(a, b app.Migration) int { return cmp.Compare(a.Schema, b.Schema) })
	h := sha256.New()
	for _, m := range all {
		files, err := fs.Glob(m.FS, "*.sql")
		if err != nil {
			return "", fmt.Errorf("testpg: list %s migrations: %w", m.Schema, err)
		}
		for _, name := range files {
			body, err := fs.ReadFile(m.FS, name)
			if err != nil {
				return "", fmt.Errorf("testpg: read %s migrations: %w", m.Schema, err)
			}
			_, _ = fmt.Fprintf(h, "%s/%s %d\n%s", m.Schema, name, len(body), body) // a hash never fails to write
		}
	}
	return hex.EncodeToString(h.Sum(nil)[:16]), nil
}

func applyMigrations(ctx context.Context, url string, modules []fx.Option) error {
	if err := newApp(ctx, url, modules, app.Migrate).Err(); err != nil {
		return fmt.Errorf("testpg: migrate: %w", err)
	}
	return nil
}

// newApp builds modules as `api migrate` does, without starting anything.
func newApp(ctx context.Context, url string, modules []fx.Option, last fx.Option) *fx.App {
	cfg := config.Config{Env: config.Local, Version: "test", DatabaseURL: url, DBMaxConns: 1}
	return fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), fx.Options(modules...), last)
}
