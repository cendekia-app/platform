package db

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Migrate applies the goose migrations in migrations to schema. Each module
// keeps its own version table (<schema>.goose_db_version), so modules migrate
// independently and can later move to their own database. It refuses a connection
// that does not honour the search_path it asks for.
func Migrate(ctx context.Context, url, schema string, migrations fs.FS) error {
	if err := createSchema(ctx, url, schema); err != nil {
		return err
	}
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", schema, err)
	}
	// Unqualified names in migrations land in the module's own schema.
	useSchema(&cfg.Config, schema)
	conn := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(requireSchema(schema)))
	defer func() { _ = conn.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations,
		goose.WithTableName(schema+".goose_db_version"),
	)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", schema, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate %s: up: %w", schema, err)
	}
	return nil
}

// requireSchema fails a new connection whose unqualified names would not land in
// schema. A proxy or connection pooler can drop search_path without an error, and
// the migrations would then create their objects in public.
func requireSchema(schema string) func(context.Context, *pgx.Conn) error {
	return func(ctx context.Context, conn *pgx.Conn) error {
		var current string
		if err := conn.QueryRow(ctx, "SELECT coalesce(current_schema(), '')").Scan(&current); err != nil {
			return fmt.Errorf("read current schema: %w", err)
		}
		if current != schema {
			return fmt.Errorf("the connection ignored search_path=%s (current schema %q): the server or a proxy dropped the options startup parameter", schema, current)
		}
		return nil
	}
}

func createSchema(ctx context.Context, url, schema string) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("migrate %s: connect: %w", schema, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()); err != nil {
		return fmt.Errorf("migrate %s: create schema: %w", schema, err)
	}
	return nil
}
