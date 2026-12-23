package main

import (
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

func TestArchiveGuards(t *testing.T) {
	for _, env := range []string{config.Local, config.Development, config.Staging} {
		if _, err := newArchive(config.Config{Env: env}, nil); err == nil {
			t.Fatal(env)
		}
	}
	for _, raw := range []string{"postgres://job@ep-123-pooler.neon.tech/db", "postgres://job@direct/db?host=other", "postgres://job@direct/db?dbname=other"} {
		if _, err := pgCommand(t.Context(), raw, "pg_dump"); err == nil {
			t.Fatal(raw)
		}
	}
	cmd, err := pgCommand(t.Context(), "postgres://job:synthetic@direct/db", "pg_dump")
	if err != nil || strings.Contains(strings.Join(cmd.Args, " "), "synthetic") || !strings.Contains(strings.Join(cmd.Env, " "), "PGPASSWORD=synthetic") {
		t.Fatal("database password must travel by environment")
	}
	m := manifest{Kind: "daily", Started: time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)}
	if m.prefix() != "daily/2027-01-01" {
		t.Fatal(m.prefix())
	}
}
