package config_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

func TestLoad(t *testing.T) {
	const neon = "postgres://app@ep-x.ap-southeast-1.aws.neon.tech/cendekia?sslmode=require"
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string // substring; empty means Load succeeds
	}{
		{"local needs nothing", map[string]string{}, ""},
		{"unknown environment", map[string]string{"APP_ENV": "prod"}, "unknown APP_ENV"},
		{"deployed without settings", map[string]string{"APP_ENV": "staging"}, "DATABASE_URL is required"},
		{"deployed without clerk", map[string]string{"APP_ENV": "development", "DATABASE_URL": neon, "CORS_ORIGINS": "https://dev.cendekia.app"}, "CLERK_SECRET_KEY is required"},
		{"deployed at localhost", map[string]string{"APP_ENV": "staging", "DATABASE_URL": "postgres://u:p@localhost:5432/db", "CLERK_SECRET_KEY": "sk_test_x", "CORS_ORIGINS": "https://staging.cendekia.app"}, "points at localhost"},
		{"test key in production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_test_x", "CORS_ORIGINS": "https://cendekia.app"}, "test key in production"},
		{"live key in staging", map[string]string{"APP_ENV": "staging", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "https://staging.cendekia.app"}, "live (production) key"},
		{"http origin in production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "http://cendekia.app"}, "not https"},
		{"valid staging", map[string]string{"APP_ENV": "staging", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_test_x", "CORS_ORIGINS": "https://staging.cendekia.app"}, ""},
		{"valid production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "https://cendekia.app,https://console.cendekia.app"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"APP_ENV", "DATABASE_URL", "CLERK_SECRET_KEY", "CORS_ORIGINS"} {
				t.Setenv(k, tc.env[k])
			}
			if tc.env["APP_ENV"] == "" {
				t.Setenv("APP_ENV", "local")
			}
			if tc.env["APP_ENV"] != "" {
				t.Setenv("PEOPLE_DIGEST_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
				t.Setenv("PEOPLE_ENCRYPTION_KEY_V1", base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32))))
			}
			_, err := config.Load()
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("got %v, want an error containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestLocalDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("CORS_ORIGINS", "")
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.DatabaseURL, "localhost") || len(c.CORSOrigins) != 1 {
		t.Fatalf("local defaults not applied: %q %v", c.DatabaseURL, c.CORSOrigins)
	}
}

func TestPeopleKeys(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("DATABASE_URL", "postgres://app@db.example.org/test")
	t.Setenv("CORS_ORIGINS", "https://example.org")
	t.Setenv("CLERK_SECRET_KEY", "sk_test_x")
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	for _, pair := range [][2]string{{"", key}, {key, ""}, {"invalid", key}, {key, "AAAA"}, {key, key}} {
		t.Setenv("PEOPLE_DIGEST_KEY", pair[0])
		t.Setenv("PEOPLE_ENCRYPTION_KEY_V1", pair[1])
		if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "PEOPLE_") || strings.Contains(err.Error(), key) {
			t.Error("expected redacted people key validation failure")
		}
	}
}
