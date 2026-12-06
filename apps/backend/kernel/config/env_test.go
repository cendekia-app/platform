package config_test

import (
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
		{"test key in production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_test_x", "CORS_ORIGINS": "https://portal.cendekia.app"}, "test key in production"},
		{"live key in staging", map[string]string{"APP_ENV": "staging", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "https://staging.cendekia.app"}, "live (production) key"},
		{"http origin in production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "http://portal.cendekia.app"}, "not https"},
		{"valid staging", map[string]string{"APP_ENV": "staging", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_test_x", "CORS_ORIGINS": "https://staging.cendekia.app"}, ""},
		{"valid production", map[string]string{"APP_ENV": "production", "DATABASE_URL": neon, "CLERK_SECRET_KEY": "sk_live_x", "CORS_ORIGINS": "https://portal.cendekia.app,https://admin.cendekia.app"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"APP_ENV", "DATABASE_URL", "CLERK_SECRET_KEY", "CORS_ORIGINS"} {
				t.Setenv(k, tc.env[k])
			}
			if tc.env["APP_ENV"] == "" {
				t.Setenv("APP_ENV", "local")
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
