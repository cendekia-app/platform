package notify

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
)

func TestSchoolOrigin(t *testing.T) {
	cfg := config.Config{CORSOrigins: []string{"https://console.example.invalid", "https://admin.example.invalid", "https://school.example.invalid/"}}
	if got := config.SchoolOrigin(cfg); got != "https://school.example.invalid" {
		t.Fatalf("school origin %q", got)
	}
}
