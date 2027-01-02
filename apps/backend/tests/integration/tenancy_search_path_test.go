//go:build integration

package integration

import (
	"errors"
	"io"
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// functionsIn lists the functions of a schema by name.
func functionsIn(t *testing.T, url, schema string) []string {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(t.Context()) }()
	rows, err := conn.Query(t.Context(), "SELECT proname FROM pg_proc WHERE pronamespace = to_regnamespace($1) ORDER BY 1", schema)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func assertTenancyHoldsEveryFunction(t *testing.T, url string) {
	t.Helper()
	if got := functionsIn(t, url, "public"); len(got) != 0 {
		t.Errorf("functions left in public: %v", got)
	}
	got := functionsIn(t, url, tenancy.Schema)
	for _, want := range []string{
		"current_unit", "readable_units", "current_subject", "console_scope", "current_foundation",
		"family_unit", "family_foundation", "family_child", "family_guardian", "family_class", "family_pupil",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("tenancy.%s is missing; tenancy holds %v", want, got)
		}
	}
}

// Neon's owner role has PostgreSQL's default search_path, "$user", public.
func TestTenancyMigrationsWithDefaultSearchPathStayInTenancy(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	if _, err := d.Owner.Exec(t.Context(), "ALTER DATABASE "+pgx.Identifier{d.Name}.Sanitize()+` SET search_path = "$user", public`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(t.Context(), d.OwnerURL, tenancy.Schema, tenancy.Migrations()); err != nil {
		t.Fatal(err)
	}
	assertTenancyHoldsEveryFunction(t, d.OwnerURL)
}

// A database migrated through a connection that dropped search_path stops at version 10, its functions in public.
func TestTenancyMigrationsMoveFunctionsCreatedInPublic(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	if _, err := d.Owner.Exec(t.Context(), "CREATE SCHEMA tenancy"); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgx.ParseConfig(d.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	conn := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, tenancy.Migrations(),
		goose.WithTableName(tenancy.Schema+".goose_db_version"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 10); err != nil {
		t.Fatal(err)
	}
	if got := functionsIn(t, d.OwnerURL, "public"); !slices.Contains(got, "family_child") {
		t.Fatalf("setup: family_child is not in public: %v", got)
	}

	if err := db.Migrate(t.Context(), d.OwnerURL, tenancy.Schema, tenancy.Migrations()); err != nil {
		t.Fatal(err)
	}
	assertTenancyHoldsEveryFunction(t, d.OwnerURL)
}

// Neon's proxy drops a search_path startup parameter, on direct hosts too, but passes options on.
func TestMigrateAndPoolsKeepSearchPathWhenItsStartupParameterIsDropped(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	url := droppingStartup(t, d.OwnerURL, "search_path")
	if err := db.Migrate(t.Context(), url, tenancy.Schema, tenancy.Migrations()); err != nil {
		t.Fatal(err)
	}
	assertTenancyHoldsEveryFunction(t, d.OwnerURL)

	pool, err := db.OpenPool(t.Context(), url, tenancy.Schema, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var schema string
	if err := pool.QueryRow(t.Context(), "SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	if schema != tenancy.Schema {
		t.Errorf("pool's current schema is %q, want %q", schema, tenancy.Schema)
	}
}

// A URL may already carry options, or a search_path of its own.
func TestMigrateOverridesSearchPathInTheURL(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	u, err := url.Parse(d.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", "public")
	q.Set("options", "-c statement_timeout=60000")
	u.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20") // PostgreSQL URLs do not read + as a space
	if err := db.Migrate(t.Context(), u.String(), tenancy.Schema, tenancy.Migrations()); err != nil {
		t.Fatal(err)
	}
	assertTenancyHoldsEveryFunction(t, d.OwnerURL)
}

func TestMigrateRefusesAConnectionThatDropsSearchPath(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	err := db.Migrate(t.Context(), droppingStartup(t, d.OwnerURL, "search_path", "options"), tenancy.Schema, tenancy.Migrations())
	if err == nil || !strings.Contains(err.Error(), "search_path") {
		t.Fatalf("want a refusal naming search_path, got %v", err)
	}
	if got := functionsIn(t, d.OwnerURL, "public"); len(got) != 0 {
		t.Errorf("functions created in public: %v", got)
	}
}

// droppingStartup returns a URL to a local proxy that drops the named parameters from the startup message, as Neon's
// proxy and some connection poolers do. Everything else passes through unchanged.
func droppingStartup(t *testing.T, target string, names ...string) string {
	t.Helper()
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	server := u.Host
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return // closed by the cleanup
			}
			go func() {
				if err := dropParameters(client, server, names); err != nil && !errors.Is(err, net.ErrClosed) {
					t.Log("proxy:", err)
				}
			}()
		}
	}()
	u.Host = listener.Addr().String()
	q := u.Query()
	q.Set("sslmode", "disable") // the proxy reads the startup message
	u.RawQuery = q.Encode()
	return u.String()
}

func dropParameters(client net.Conn, address string, names []string) error {
	defer func() { _ = client.Close() }()
	startup, err := pgproto3.NewBackend(client, client).ReceiveStartupMessage()
	if err != nil {
		return err
	}
	if m, ok := startup.(*pgproto3.StartupMessage); ok {
		for _, name := range names {
			delete(m.Parameters, name)
		}
	}
	packet, err := startup.Encode(nil)
	if err != nil {
		return err
	}
	var dialer net.Dialer
	server, err := dialer.Dial("tcp", address)
	if err != nil {
		return err
	}
	defer func() { _ = server.Close() }()
	if _, err := server.Write(packet); err != nil {
		return err
	}
	go func() { _, _ = io.Copy(server, client) }()
	_, err = io.Copy(client, server)
	return err
}
