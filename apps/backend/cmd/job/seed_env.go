package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

const (
	envMarkerKey       = "cendekia.environment"
	markingRunbookPath = "docs/runbooks/mark-environment-database.md"
)

// ValidateAppEnv reads APP_ENV without config defaults and allows only local,
// development, or staging (FR-013, FR-015).
func ValidateAppEnv(lookup func(string) (string, bool)) (string, error) {
	env, ok := lookup("APP_ENV")
	if !ok || env == "" {
		return "", errors.New("seed refused: check APP_ENV failed (APP_ENV is unset or empty); fix: set APP_ENV to local, development, or staging")
	}
	switch env {
	case config.Local, config.Development, config.Staging:
		return env, nil
	case config.Production:
		return "", errors.New("seed refused: check APP_ENV failed (APP_ENV=production is never seeded); fix: set APP_ENV to local, development, or staging and point DATABASE_URL at that environment's database")
	default:
		return "", fmt.Errorf("seed refused: check APP_ENV failed (unsupported APP_ENV=%q); fix: set APP_ENV to local, development, or staging", env)
	}
}

// ResolveDatabaseURL returns the target single-host database URL for appEnv,
// falling back to the local Compose URL only when appEnv is local.
func ResolveDatabaseURL(appEnv string, lookup func(string) (string, bool)) (string, error) {
	rawURL, ok := lookup("DATABASE_URL")
	if !ok || rawURL == "" {
		if appEnv != config.Local {
			return "", fmt.Errorf("seed refused: check DATABASE_URL failed (DATABASE_URL is required when APP_ENV=%s); fix: set DATABASE_URL to the %s database connection string", appEnv, appEnv)
		}
		rawURL = config.LocalDatabaseURL
	}
	if err := validateSingleHostURL(rawURL); err != nil {
		return "", err
	}
	return rawURL, nil
}

func validateSingleHostURL(rawURL string) error {
	cfg, err := pgx.ParseConfig(rawURL)
	if err != nil {
		return fmt.Errorf("seed refused: check DATABASE_URL failed (invalid DATABASE_URL): %w", err)
	}
	for _, fb := range cfg.Fallbacks {
		if fb.Host != cfg.Host || fb.Port != cfg.Port {
			return errors.New("seed refused: check DATABASE_URL failed (multi-host DATABASE_URL is not permitted); fix: point DATABASE_URL at a single target host")
		}
	}
	return nil
}

// IsComposeDatabaseURL reports whether rawURL targets the local Compose db service.
func IsComposeDatabaseURL(rawURL string) bool {
	cfg, err := pgx.ParseConfig(rawURL)
	if err != nil {
		return false
	}
	switch cfg.Host {
	case "localhost", "127.0.0.1", "::1", "db":
	default:
		return false
	}
	return cfg.Port == 5432 && cfg.Database == "cendekia" && cfg.User == "cendekia"
}

// ParseEnvMarker extracts cendekia.environment from a pg_db_role_setting
// setconfig array.
func ParseEnvMarker(setconfig []string) (string, bool) {
	prefix := envMarkerKey + "="
	for _, entry := range setconfig {
		if val, ok := strings.CutPrefix(entry, prefix); ok {
			return val, true
		}
	}
	return "", false
}

const markerQuery = `
SELECT current_database(),
       COALESCE(
           (SELECT s.setconfig
            FROM pg_db_role_setting s
            JOIN pg_database d ON d.oid = s.setdatabase
            WHERE d.datname = current_database() AND s.setrole = 0),
           '{}'::text[]
       )`

// CheckDatabaseMarker verifies that the database-level cendekia.environment
// catalog setting matches appEnv before any write occurs (FR-014, FR-015).
func CheckDatabaseMarker(ctx context.Context, conn *pgx.Conn, appEnv, databaseURL string) error {
	var (
		dbName    string
		setconfig []string
	)
	if err := conn.QueryRow(ctx, markerQuery).Scan(&dbName, &setconfig); err != nil {
		return fmt.Errorf("seed refused: check database environment marker failed: %w", err)
	}
	marker, found := ParseEnvMarker(setconfig)
	return verifyDatabaseMarker(appEnv, dbName, databaseURL, marker, found)
}

func verifyDatabaseMarker(appEnv, dbName, databaseURL, marker string, found bool) error {
	if found && marker != "" {
		if marker == appEnv {
			return nil
		}
		return fmt.Errorf(
			"seed refused: check database environment marker failed (database %q is marked %q, APP_ENV is %q); fix: point DATABASE_URL and APP_ENV at the intended database",
			dbName, marker, appEnv,
		)
	}
	if appEnv == config.Local {
		if IsComposeDatabaseURL(databaseURL) {
			return fmt.Errorf(
				"seed refused: check database environment marker failed (database %q has no %s marker); fix: confirm DATABASE_URL points at the intended database, then run pnpm db:mark",
				dbName, envMarkerKey,
			)
		}
		return fmt.Errorf(
			"seed refused: check database environment marker failed (database %q has no %s marker); fix: confirm DATABASE_URL points at the intended database, then have the database owner run: ALTER DATABASE %s SET %s = 'local'",
			dbName, envMarkerKey, pgx.Identifier{dbName}.Sanitize(), envMarkerKey,
		)
	}
	return fmt.Errorf(
		"seed refused: check database environment marker failed (database %q has no %s marker for APP_ENV=%s); fix: confirm DATABASE_URL points at the intended database, then follow %s",
		dbName, envMarkerKey, appEnv, markingRunbookPath,
	)
}
