//go:build integration

package main

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// A managed database such as Neon gives the owner no superuser rights.
func TestNonSuperuserOwnerMarksTheDatabase(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	owner := "marker_" + strings.ReplaceAll(value.NewID().String(), "-", "")
	database := pgx.Identifier{d.Name}.Sanitize()
	if _, err := d.Owner.Exec(ctx, "CREATE ROLE "+owner+" LOGIN PASSWORD 'synthetic'; ALTER DATABASE "+database+" OWNER TO "+owner); err != nil {
		t.Fatal(err)
	}
	url := strings.Replace(d.OwnerURL, "owner:owner", owner+":synthetic", 1)
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()

	if err := CheckDatabaseMarker(ctx, conn, "staging", url); err == nil {
		t.Fatal("unmarked database accepted")
	}
	if _, err := conn.Exec(ctx, "COMMENT ON DATABASE "+database+" IS 'cendekia.environment=staging'"); err != nil {
		t.Fatal(err)
	}
	if err := CheckDatabaseMarker(ctx, conn, "staging", url); err != nil {
		t.Fatal(err)
	}
	if err := CheckDatabaseMarker(ctx, conn, "development", url); err == nil {
		t.Fatal("database marked staging accepted as development")
	}
}
